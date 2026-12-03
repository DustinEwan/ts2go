// Package sidecar implements a Go client for the long-lived Node benchmark
// sidecar. The two processes exchange newline-independent JSON frames over a
// private Unix socket: a 4-byte big-endian length followed by the JSON body.
package sidecar

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	maxFrameSize    = 128 * 1024 * 1024
	acceptTimeout   = 30 * time.Second
	shutdownTimeout = time.Second
	exitTimeout     = 2 * time.Second
)

var errClosed = errors.New("sidecar: closed")

// Result is the outcome of one benchmark entry executed by the Node sidecar.
type Result struct {
	Stdout   string
	Stderr   string
	ImportMs float64
	ExitCode int
}

type registerInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type requestInfo struct {
	Method string `json:"method"`
	Entry  string `json:"entry,omitempty"`
}

type responseInfo struct {
	Stdout   string  `json:"stdout"`
	Stderr   string  `json:"stderr"`
	ImportMs float64 `json:"importMs"`
	ExitCode int     `json:"exitCode"`
	Error    string  `json:"error"`
}

type envelope struct {
	Type     string        `json:"type"`
	ID       uint64        `json:"id,omitempty"`
	Register *registerInfo `json:"register,omitempty"`
	Request  *requestInfo  `json:"request,omitempty"`
	Response *responseInfo `json:"response,omitempty"`
}

// stderrBuffer is a bytes.Buffer safe to read while Node is still writing to it.
type stderrBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *stderrBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *stderrBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// Sidecar owns a Node child process and its single Unix socket connection.
// A zero-value Sidecar is not usable; use Start.
type Sidecar struct {
	conn      net.Conn
	cmd       *exec.Cmd
	done      chan struct{}
	socketDir string
	stderr    *stderrBuffer

	nextID  uint64
	readMu  sync.Mutex // serializes in-flight Run calls on the shared connection
	writeMu sync.Mutex // serializes writes (including Close's shutdown frame)
	stateMu sync.Mutex
	closed  bool

	closeOnce sync.Once
	closeErr  error
}

// Start spawns the Node sidecar in runtimeDir, waits for it to connect to a
// private Unix socket and registers, and acknowledges the registration.
func Start(runtimeDir, cacheDir string) (*Sidecar, error) {
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return nil, fmt.Errorf("sidecar: create cache dir %q: %w", cacheDir, err)
	}
	cmd := exec.Command(nodeCommand(), filepath.Join(runtimeDir, "bootstrap.mjs"))
	cmd.Env = append(os.Environ(),
		"BENCH_CACHE_DIR="+cacheDir,
		"NODE_OPTIONS=--no-warnings",
	)
	return startCommand(cmd, "node")
}

// StartBinary spawns a prebuilt executable (for example a persistent Go
// runner) with the same private socket handshake as Start.
func StartBinary(binary string, extraEnv ...string) (*Sidecar, error) {
	cmd := exec.Command(binary)
	cmd.Env = append(os.Environ(), extraEnv...)
	return startCommand(cmd, filepath.Base(binary))
}

func startCommand(cmd *exec.Cmd, label string) (*Sidecar, error) {
	dir, err := os.MkdirTemp("", "ts2go-sidecar-") // MkdirTemp uses 0700.
	if err != nil {
		return nil, fmt.Errorf("sidecar: create socket dir: %w", err)
	}
	socket := filepath.Join(dir, "bench.sock")
	ln, err := net.Listen("unix", socket)
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, fmt.Errorf("sidecar: listen on %q: %w", socket, err)
	}
	defer ln.Close()

	cmd.Env = append(cmd.Env, "BENCH_SOCKET="+socket)
	cmd.WaitDelay = 5 * time.Second
	stderr := &stderrBuffer{}
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		_ = os.RemoveAll(dir)
		return nil, startError(stderr, "start %s: %v", label, err)
	}

	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()

	var conn net.Conn
	cleanup := func() {
		_ = ln.Close()
		if conn != nil {
			_ = conn.Close()
		}
		terminateProcess(cmd, done, exitTimeout)
		_ = os.RemoveAll(dir)
	}

	if ul, ok := ln.(*net.UnixListener); ok {
		if err := ul.SetDeadline(time.Now().Add(acceptTimeout)); err != nil {
			cleanup()
			return nil, startError(stderr, "set accept deadline: %v", err)
		}
	}
	conn, err = ln.Accept()
	if err != nil {
		cleanup()
		return nil, startError(stderr, "accept %s connection: %v", label, err)
	}
	_ = ln.Close()

	// Bound the handshake too, then leave the connection without a deadline.
	if err := conn.SetDeadline(time.Now().Add(acceptTimeout)); err != nil {
		cleanup()
		return nil, startError(stderr, "set handshake deadline: %v", err)
	}
	frame, err := readFrame(conn)
	if err != nil {
		cleanup()
		return nil, startError(stderr, "read register envelope: %v", err)
	}
	var msg envelope
	if err := json.Unmarshal(frame, &msg); err != nil {
		cleanup()
		return nil, startError(stderr, "decode register envelope: %v", err)
	}
	if msg.Type != "register" {
		cleanup()
		return nil, startError(stderr, "handshake: expected register envelope, got %q", msg.Type)
	}
	if err := writeFrame(conn, envelope{Type: "ready"}); err != nil {
		cleanup()
		return nil, startError(stderr, "send ready envelope: %v", err)
	}
	if err := conn.SetDeadline(time.Time{}); err != nil {
		cleanup()
		return nil, startError(stderr, "clear handshake deadline: %v", err)
	}

	return &Sidecar{
		conn:      conn,
		cmd:       cmd,
		done:      done,
		socketDir: dir,
		stderr:    stderr,
	}, nil
}

// Run executes one benchmark entry and waits for its matching response.
func (s *Sidecar) Run(ctx context.Context, entry string) (Result, error) {
	if s == nil || s.conn == nil {
		return Result{}, errors.New("sidecar: not started")
	}
	if ctx == nil {
		return Result{}, errors.New("sidecar: nil context")
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	// One call at a time owns the response stream; IDs still guard against
	// late or unrelated frames (for example the reply to Close's shutdown).
	s.readMu.Lock()
	defer s.readMu.Unlock()
	if s.isClosed() {
		return Result{}, errClosed
	}

	id := atomic.AddUint64(&s.nextID, 1)
	req := envelope{
		Type:    "request",
		ID:      id,
		Request: &requestInfo{Method: "run", Entry: entry},
	}
	s.writeMu.Lock()
	err := setDeadline(s.conn, ctx)
	if err == nil {
		err = writeFrame(s.conn, req)
	}
	s.writeMu.Unlock()
	if err != nil {
		return Result{}, s.nodeError(fmt.Errorf("sidecar: send run request: %w", err))
	}

	for {
		s.writeMu.Lock()
		err := setDeadline(s.conn, ctx)
		s.writeMu.Unlock()
		if err != nil {
			return Result{}, s.nodeError(fmt.Errorf("sidecar: set response deadline: %w", err))
		}
		frame, err := readFrame(s.conn)
		if err != nil {
			// A socket deadline is derived from the context deadline, so a
			// timeout here means the context expired even if ctx.Err has not
			// been observed yet.
			if deadline, ok := ctx.Deadline(); ok && !time.Now().Before(deadline) {
				return Result{}, s.nodeError(context.DeadlineExceeded)
			}
			if ctxErr := ctx.Err(); ctxErr != nil {
				return Result{}, s.nodeError(ctxErr)
			}
			if s.isClosed() {
				return Result{}, s.nodeError(fmt.Errorf("sidecar: read response: %w", errClosed))
			}
			return Result{}, s.nodeError(fmt.Errorf("sidecar: read response: %w", err))
		}
		var msg envelope
		if err := json.Unmarshal(frame, &msg); err != nil {
			return Result{}, s.nodeError(fmt.Errorf("sidecar: decode response: %w", err))
		}
		if msg.Type != "response" || msg.ID != id || msg.Response == nil {
			continue // unrelated envelope
		}
		resp := msg.Response
		result := Result{
			Stdout:   resp.Stdout,
			Stderr:   resp.Stderr,
			ImportMs: resp.ImportMs,
			ExitCode: resp.ExitCode,
		}
		if resp.Error != "" {
			return result, s.nodeError(fmt.Errorf("sidecar: run %q failed: %s", entry, resp.Error))
		}
		return result, nil
	}
}

// Close shuts the Node process down, closes the socket and removes the private
// socket directory. It is safe to call Close more than once and concurrently.
func (s *Sidecar) Close() error {
	if s == nil {
		return nil
	}
	s.closeOnce.Do(func() {
		s.stateMu.Lock()
		s.closed = true
		s.stateMu.Unlock()

		if s.conn != nil {
			s.writeMu.Lock()
			_ = s.conn.SetDeadline(time.Now().Add(shutdownTimeout))
			id := atomic.AddUint64(&s.nextID, 1)
			_ = writeFrame(s.conn, envelope{
				Type:    "request",
				ID:      id,
				Request: &requestInfo{Method: "shutdown"},
			})
			s.writeMu.Unlock()
			_ = s.conn.Close()
		}
		if s.cmd != nil && s.done != nil {
			terminateProcess(s.cmd, s.done, exitTimeout)
		}
		if s.socketDir != "" {
			if err := os.RemoveAll(s.socketDir); err != nil {
				s.closeErr = s.nodeError(fmt.Errorf("sidecar: remove socket dir %q: %w", s.socketDir, err))
			}
		}
	})
	return s.closeErr
}

func (s *Sidecar) isClosed() bool {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	return s.closed
}

func (s *Sidecar) nodeError(err error) error {
	if err == nil || s == nil || s.stderr == nil {
		return err
	}
	return withNodeStderr(s.stderr, err)
}

func setDeadline(conn net.Conn, ctx context.Context) error {
	if deadline, ok := ctx.Deadline(); ok {
		return conn.SetDeadline(deadline)
	}
	return conn.SetDeadline(time.Time{})
}

func terminateProcess(cmd *exec.Cmd, done <-chan struct{}, timeout time.Duration) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-done:
		return
	case <-timer.C:
	}
	if cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
	timer.Reset(timeout)
	select {
	case <-done:
	case <-timer.C:
	}
}

// nodeCommand mirrors internal/testutil/node.Command without importing the
// testing-oriented helper package into the benchmark binary.
func nodeCommand() string {
	if path := os.Getenv("TS2GO_NODE"); path != "" {
		return path
	}
	return "node"
}

func startError(stderr *stderrBuffer, format string, args ...any) error {
	return withNodeStderr(stderr, fmt.Errorf("sidecar: "+format, args...))
}

func withNodeStderr(stderr *stderrBuffer, err error) error {
	if err == nil || stderr == nil {
		return err
	}
	if out := strings.TrimSpace(stderr.String()); out != "" {
		return fmt.Errorf("%w (process stderr: %s)", err, out)
	}
	return err
}

func writeFrame(w io.Writer, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("encode frame: %w", err)
	}
	if len(data) > maxFrameSize {
		return fmt.Errorf("frame too large: %d bytes (max %d)", len(data), maxFrameSize)
	}
	var header [4]byte
	binary.BigEndian.PutUint32(header[:], uint32(len(data)))
	if err := writeAll(w, header[:]); err != nil {
		return fmt.Errorf("write frame header: %w", err)
	}
	if err := writeAll(w, data); err != nil {
		return fmt.Errorf("write frame body: %w", err)
	}
	return nil
}

func writeAll(w io.Writer, p []byte) error {
	for len(p) > 0 {
		n, err := w.Write(p)
		if err != nil {
			return err
		}
		if n <= 0 {
			return io.ErrShortWrite
		}
		p = p[n:]
	}
	return nil
}

func readFrame(r io.Reader) ([]byte, error) {
	var header [4]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return nil, err
	}
	size := binary.BigEndian.Uint32(header[:])
	if size > maxFrameSize {
		return nil, fmt.Errorf("frame too large: %d bytes (max %d)", size, maxFrameSize)
	}
	data := make([]byte, size)
	if _, err := io.ReadFull(r, data); err != nil {
		return nil, err
	}
	return data, nil
}
