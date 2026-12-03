// Persistent Go runner for hot benchmarks. Mirrors bench/nodebench/runner.mjs:
// one process, one private socket, framed register/ready/request/response
// envelopes, and one request per benchmark invocation.
package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"time"
)

const __benchMaxFrame = 128 * 1024 * 1024

type __benchEnvelope struct {
	Type     string           `json:"type"`
	ID       uint64           `json:"id,omitempty"`
	Register *__benchRegister `json:"register,omitempty"`
	Request  *__benchRequest  `json:"request,omitempty"`
	Response *__benchResponse `json:"response,omitempty"`
}

type __benchRegister struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type __benchRequest struct {
	Method string `json:"method"`
	Entry  string `json:"entry,omitempty"`
}

type __benchResponse struct {
	Stdout   string  `json:"stdout"`
	Stderr   string  `json:"stderr"`
	ImportMs float64 `json:"importMs"`
	ExitCode int     `json:"exitCode"`
	Error    string  `json:"error,omitempty"`
}

func __benchWrite(conn net.Conn, value any) error {
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if len(body) > __benchMaxFrame {
		return fmt.Errorf("frame too large: %d bytes", len(body))
	}
	header := make([]byte, 4)
	binary.BigEndian.PutUint32(header, uint32(len(body)))
	_, err = conn.Write(append(header, body...))
	return err
}

func __benchRead(conn net.Conn) ([]byte, error) {
	header := make([]byte, 4)
	if _, err := io.ReadFull(conn, header); err != nil {
		return nil, err
	}
	size := binary.BigEndian.Uint32(header)
	if size > __benchMaxFrame {
		return nil, fmt.Errorf("frame too large: %d bytes", size)
	}
	body := make([]byte, size)
	if _, err := io.ReadFull(conn, body); err != nil {
		return nil, err
	}
	return body, nil
}

// __benchRun invokes the generated program with stdout/stderr captured on
// pipes. Generated code reads os.Stdout/os.Stderr at call time, so swapping
// the package variables is enough to isolate each request's output.
func __benchRun() __benchResponse {
	outR, outW, err := os.Pipe()
	if err != nil {
		return __benchResponse{Error: err.Error(), ExitCode: 1}
	}
	errR, errW, err := os.Pipe()
	if err != nil {
		_ = outR.Close()
		_ = outW.Close()
		return __benchResponse{Error: err.Error(), ExitCode: 1}
	}
	savedOut, savedErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = outW, errW
	outCh := make(chan string, 1)
	errCh := make(chan string, 1)
	go func() {
		data, _ := io.ReadAll(outR)
		outCh <- string(data)
	}()
	go func() {
		data, _ := io.ReadAll(errR)
		errCh <- string(data)
	}()

	started := time.Now()
	code := __ts2go_bench_runGenerated()
	elapsed := time.Since(started)

	_ = outW.Close()
	_ = errW.Close()
	os.Stdout, os.Stderr = savedOut, savedErr
	stdout, stderr := <-outCh, <-errCh
	_ = outR.Close()
	_ = errR.Close()

	return __benchResponse{
		Stdout:   stdout,
		Stderr:   stderr,
		ImportMs: float64(elapsed.Microseconds()) / 1000,
		ExitCode: code,
	}
}

func main() {
	socket := os.Getenv("BENCH_SOCKET")
	if socket == "" {
		fmt.Fprintln(os.Stderr, "gohot: BENCH_SOCKET is required")
		os.Exit(1)
	}
	conn, err := net.Dial("unix", socket)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gohot: dial:", err)
		os.Exit(1)
	}
	defer conn.Close()

	if err := __benchWrite(conn, __benchEnvelope{
		Type:     "register",
		Register: &__benchRegister{Name: "ts2go-gohot", Version: "1"},
	}); err != nil {
		fmt.Fprintln(os.Stderr, "gohot: register:", err)
		os.Exit(1)
	}
	frame, err := __benchRead(conn)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gohot: read ready:", err)
		os.Exit(1)
	}
	var ready __benchEnvelope
	if err := json.Unmarshal(frame, &ready); err != nil || ready.Type != "ready" {
		fmt.Fprintln(os.Stderr, "gohot: expected ready envelope")
		os.Exit(1)
	}

	for {
		frame, err := __benchRead(conn)
		if err != nil {
			if err != io.EOF {
				fmt.Fprintln(os.Stderr, "gohot: read request:", err)
			}
			return
		}
		var request __benchEnvelope
		if err := json.Unmarshal(frame, &request); err != nil {
			continue
		}
		if request.Type != "request" || request.Request == nil {
			continue
		}
		if request.Request.Method == "shutdown" {
			_ = __benchWrite(conn, __benchEnvelope{Type: "response", ID: request.ID, Response: &__benchResponse{}})
			return
		}
		if request.Request.Method != "run" {
			_ = __benchWrite(conn, __benchEnvelope{Type: "response", ID: request.ID, Response: &__benchResponse{Error: "unknown method", ExitCode: 1}})
			continue
		}
		response := __benchRun()
		if err := __benchWrite(conn, __benchEnvelope{Type: "response", ID: request.ID, Response: &response}); err != nil {
			fmt.Fprintln(os.Stderr, "gohot: write response:", err)
			return
		}
	}
}
