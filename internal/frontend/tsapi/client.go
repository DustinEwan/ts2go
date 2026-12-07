// Package tsapi invokes the pinned TypeScript compiler API bridge.
package tsapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	frontendast "github.com/DustinEwan/ts2go/internal/frontend/ast"
	"github.com/DustinEwan/ts2go/internal/source"
)

type Client struct {
	BridgePath string
	Node       string
}

func New() (*Client, error) {
	root, err := repoRoot()
	if err != nil {
		return nil, err
	}
	if override := os.Getenv("TS2GO_TSAPI"); override != "" {
		root = override
	}
	bridge := filepath.Join(root, "tools", "tsapi", "bridge.js")
	if _, err := os.Stat(bridge); err != nil {
		return nil, fmt.Errorf("TypeScript bridge not found at %s: %w (run npm install in tools/tsapi)", bridge, err)
	}
	if _, err := os.Stat(filepath.Join(root, "tools", "tsapi", "node_modules", "typescript")); err != nil {
		return nil, fmt.Errorf("TypeScript dependency missing at %s: %w (run: cd tools/tsapi && npm install --offline)", root, err)
	}
	node := os.Getenv("TS2GO_NODE")
	if node == "" {
		node = "node"
	}
	if _, err := exec.LookPath(node); err != nil {
		return nil, fmt.Errorf("node executable %q not found: %w", node, err)
	}
	return &Client{BridgePath: bridge, Node: node}, nil
}

// Fingerprint hashes the bridge source. A changed bridge produces a new
// cache key even when the schema number is unchanged.
func Fingerprint() string {
	root, err := repoRoot()
	if err != nil {
		return "unavailable"
	}
	data, err := os.ReadFile(filepath.Join(root, "tools", "tsapi", "bridge.js"))
	if err != nil {
		return "unavailable"
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func repoRoot() (string, error) {
	if root := os.Getenv("TS2GO_ROOT"); root != "" {
		return root, nil
	}
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("cannot locate source root")
	}
	dir := filepath.Dir(file)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found above %s", file)
		}
		dir = parent
	}
}

type request struct {
	Files           []source.Input `json:"files"`
	CompilerOptions map[string]any `json:"compilerOptions,omitempty"`
}

func (c *Client) Snapshot(ctx context.Context, inputs []source.Input, compilerOptions map[string]any) (*frontendast.Snapshot, error) {
	data, err := json.Marshal(request{Files: inputs, CompilerOptions: compilerOptions})
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, c.Node, c.BridgePath)
	cmd.Stdin = bytes.NewReader(data)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("tsapi bridge failed: %w: %s", err, stderr.String())
	}
	var snapshot frontendast.Snapshot
	if err := json.Unmarshal(stdout.Bytes(), &snapshot); err != nil {
		return nil, fmt.Errorf("decode tsapi response: %w", err)
	}
	if snapshot.SchemaVersion != frontendast.SchemaVersion {
		return nil, fmt.Errorf("unsupported snapshot schema %d, want %d", snapshot.SchemaVersion, frontendast.SchemaVersion)
	}
	for i := range snapshot.Files {
		snapshot.Files[i] = frontendast.AnnotateFile(snapshot.Files[i])
	}
	return &snapshot, nil
}
