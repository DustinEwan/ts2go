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
	"strings"
	"testing"
	"time"
)

func TestWriteReadFrameRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	want := envelope{
		Type:    "request",
		ID:      42,
		Request: &requestInfo{Method: "run", Entry: "bench/cases/a.ts"},
	}
	if err := writeFrame(&buf, want); err != nil {
		t.Fatalf("writeFrame: %v", err)
	}
	wire := buf.Bytes()
	if len(wire) < 4 {
		t.Fatalf("wire has no length prefix: %q", wire)
	}
	if got := binary.BigEndian.Uint32(wire[:4]); int(got) != len(wire)-4 {
		t.Fatalf("prefix = %d, body length = %d", got, len(wire)-4)
	}
	frame, err := readFrame(&buf)
	if err != nil {
		t.Fatalf("readFrame: %v", err)
	}
	var got envelope
	if err := json.Unmarshal(frame, &got); err != nil {
		t.Fatalf("unmarshal frame: %v", err)
	}
	if got.Type != want.Type || got.ID != want.ID || got.Request == nil ||
		*got.Request != *want.Request {
		t.Fatalf("decoded %+v, want %+v", got, want)
	}
}

func TestReadFrameMultipleFramesAndTruncation(t *testing.T) {
	var buf bytes.Buffer
	for _, v := range []envelope{{Type: "ready"}, {Type: "response", ID: 9, Response: &responseInfo{Stdout: "hi"}}} {
		if err := writeFrame(&buf, v); err != nil {
			t.Fatalf("writeFrame: %v", err)
		}
	}
	first, err := readFrame(&buf)
	if err != nil {
		t.Fatalf("first readFrame: %v", err)
	}
	if string(first) != `{"type":"ready"}` {
		t.Fatalf("first frame = %s", first)
	}
	if _, err := readFrame(&buf); err != nil {
		t.Fatalf("second readFrame: %v", err)
	}
	if _, err := readFrame(&buf); !errors.Is(err, io.EOF) {
		t.Fatalf("readFrame at EOF: got %v, want io.EOF", err)
	}
}

func TestReadFrameLimits(t *testing.T) {
	var header [4]byte

	binary.BigEndian.PutUint32(header[:], maxFrameSize+1)
	if _, err := readFrame(bytes.NewReader(header[:])); err == nil {
		t.Fatal("oversized frame was accepted")
	}

	binary.BigEndian.PutUint32(header[:], 5)
	truncated := append(append([]byte{}, header[:]...), []byte("ab")...)
	if _, err := readFrame(bytes.NewReader(truncated)); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("truncated frame: got %v, want io.ErrUnexpectedEOF", err)
	}
}

func TestEnvelopeWireShapes(t *testing.T) {
	tests := []struct {
		name string
		msg  envelope
		want string
	}{
		{
			name: "register",
			msg: envelope{Type: "register", Register: &registerInfo{
				Name: "ts2go-nodebench", Version: "1",
			}},
			want: `{"type":"register","register":{"name":"ts2go-nodebench","version":"1"}}`,
		},
		{
			name: "ready",
			msg:  envelope{Type: "ready"},
			want: `{"type":"ready"}`,
		},
		{
			name: "run request",
			msg: envelope{Type: "request", ID: 1, Request: &requestInfo{
				Method: "run", Entry: "a.ts",
			}},
			want: `{"type":"request","id":1,"request":{"method":"run","entry":"a.ts"}}`,
		},
		{
			name: "shutdown request",
			msg: envelope{Type: "request", ID: 2, Request: &requestInfo{
				Method: "shutdown",
			}},
			want: `{"type":"request","id":2,"request":{"method":"shutdown"}}`,
		},
		{
			name: "response",
			msg: envelope{Type: "response", ID: 1, Response: &responseInfo{
				Stdout: "out", Stderr: "err", ImportMs: 1.5, ExitCode: 2,
			}},
			want: `{"type":"response","id":1,"response":{"stdout":"out","stderr":"err","importMs":1.5,"exitCode":2,"error":""}}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.msg)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if string(got) != tt.want {
				t.Fatalf("got %s, want %s", got, tt.want)
			}
		})
	}
}

type shortWriter struct {
	bytes.Buffer
}

func (w *shortWriter) Write(p []byte) (int, error) {
	if len(p) > 1 {
		p = p[:1]
	}
	return w.Buffer.Write(p)
}

func TestWriteFrameHandlesShortWrites(t *testing.T) {
	var w shortWriter
	if err := writeFrame(&w, envelope{Type: "ready"}); err != nil {
		t.Fatalf("writeFrame: %v", err)
	}
	frame, err := readFrame(&w)
	if err != nil {
		t.Fatalf("readFrame: %v", err)
	}
	if string(frame) != `{"type":"ready"}` {
		t.Fatalf("frame = %s", frame)
	}
}

func TestNodeCommand(t *testing.T) {
	t.Setenv("TS2GO_NODE", "")
	if got := nodeCommand(); got != "node" {
		t.Fatalf("nodeCommand() = %q, want \"node\"", got)
	}
	t.Setenv("TS2GO_NODE", "/opt/node/bin/node")
	if got := nodeCommand(); got != "/opt/node/bin/node" {
		t.Fatalf("nodeCommand() = %q, want override", got)
	}
}

func TestRunIgnoresUnrelatedEnvelopesAndReportsResponseError(t *testing.T) {
	client, server := net.Pipe()
	defer server.Close()
	defer client.Close()
	s := &Sidecar{conn: client, stderr: &stderrBuffer{}}

	serverErr := make(chan error, 1)
	go func() {
		frame, err := readFrame(server)
		if err != nil {
			serverErr <- err
			return
		}
		var req envelope
		if err := json.Unmarshal(frame, &req); err != nil {
			serverErr <- err
			return
		}
		if req.ID == 0 || req.Request == nil || req.Request.Method != "run" || req.Request.Entry != "a.ts" {
			serverErr <- fmt.Errorf("unexpected request: %+v", req)
			return
		}
		if err := writeFrame(server, envelope{Type: "notice"}); err != nil {
			serverErr <- err
			return
		}
		serverErr <- writeFrame(server, envelope{
			Type: "response",
			ID:   req.ID,
			Response: &responseInfo{
				Stdout: "out", Stderr: "err", ImportMs: 2.5, ExitCode: 3, Error: "boom",
			},
		})
	}()

	got, err := s.Run(context.Background(), "a.ts")
	if err := <-serverErr; err != nil {
		t.Fatalf("server: %v", err)
	}
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("Run error = %v, want error containing \"boom\"", err)
	}
	if got != (Result{Stdout: "out", Stderr: "err", ImportMs: 2.5, ExitCode: 3}) {
		t.Fatalf("Run result = %+v", got)
	}
}

func TestRunRespectsContextDeadline(t *testing.T) {
	client, server := net.Pipe()
	defer server.Close()
	defer client.Close()
	s := &Sidecar{conn: client, stderr: &stderrBuffer{}}

	go func() {
		_, _ = readFrame(server) // consume the request, but never reply
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := s.Run(ctx, "a.ts"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Run error = %v, want context.DeadlineExceeded", err)
	}
}

func TestCloseSendsShutdownAndIsIdempotent(t *testing.T) {
	client, server := net.Pipe()
	defer server.Close()
	s := &Sidecar{conn: client, stderr: &stderrBuffer{}}

	serverErr := make(chan error, 1)
	go func() {
		frame, err := readFrame(server)
		if err != nil {
			serverErr <- err
			return
		}
		var req envelope
		if err := json.Unmarshal(frame, &req); err != nil {
			serverErr <- err
			return
		}
		if req.ID == 0 || req.Request == nil || req.Request.Method != "shutdown" {
			serverErr <- fmt.Errorf("unexpected shutdown request: %+v", req)
			return
		}
		serverErr <- nil
	}()

	for i := 0; i < 2; i++ {
		if err := s.Close(); err != nil {
			t.Fatalf("Close #%d: %v", i+1, err)
		}
	}
	if err := <-serverErr; err != nil {
		t.Fatalf("server: %v", err)
	}
	if !s.isClosed() {
		t.Fatal("sidecar not marked closed")
	}
}
