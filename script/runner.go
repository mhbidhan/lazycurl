package script

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

//go:embed runner.js
var runnerJS []byte

// Runner executes request scripts.
type Runner interface {
	Run(ctx context.Context, source string, input Input) (Result, error)
}

// NodeRunner executes scripts with a local Node.js runtime.
type NodeRunner struct {
	NodePath string
	Timeout  time.Duration
}

// NewNodeRunner returns a Node-backed script runner.
func NewNodeRunner() *NodeRunner {
	return &NodeRunner{NodePath: "node", Timeout: 5 * time.Second}
}

// Run executes source with the given input. It writes the user script and the
// embedded runner to private temp files and removes them on every path.
func (r *NodeRunner) Run(ctx context.Context, source string, input Input) (Result, error) {
	if r == nil {
		r = NewNodeRunner()
	}
	nodePath := strings.TrimSpace(r.NodePath)
	if nodePath == "" {
		nodePath = "node"
	}
	timeout := r.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}

	runnerFile, err := os.CreateTemp("", "lazycurl-script-runner-*.js")
	if err != nil {
		return Result{}, err
	}
	runnerPath := runnerFile.Name()
	defer os.Remove(runnerPath)
	if err := runnerFile.Chmod(0o600); err != nil {
		runnerFile.Close()
		return Result{}, err
	}
	if _, err := runnerFile.Write(runnerJS); err != nil {
		runnerFile.Close()
		return Result{}, err
	}
	if err := runnerFile.Close(); err != nil {
		return Result{}, err
	}

	scriptFile, err := os.CreateTemp("", "lazycurl-script-*.js")
	if err != nil {
		return Result{}, err
	}
	scriptPath := scriptFile.Name()
	defer os.Remove(scriptPath)
	if err := scriptFile.Chmod(0o600); err != nil {
		scriptFile.Close()
		return Result{}, err
	}
	if _, err := scriptFile.WriteString(source); err != nil {
		scriptFile.Close()
		return Result{}, err
	}
	if err := scriptFile.Close(); err != nil {
		return Result{}, err
	}

	payload, err := json.Marshal(input)
	if err != nil {
		return Result{}, err
	}

	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, nodePath, runnerPath, scriptPath)
	cmd.Stdin = bytes.NewReader(payload)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	if err != nil {
		if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
			return Result{}, fmt.Errorf("script timeout after %s", timeout)
		}
		if errors.Is(runCtx.Err(), context.Canceled) {
			return Result{}, context.Canceled
		}
		if errors.Is(err, exec.ErrNotFound) || strings.Contains(err.Error(), "executable file not found") {
			return Result{}, errors.New("node executable not found")
		}
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return Result{}, errors.New(msg)
	}

	var result Result
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return Result{}, fmt.Errorf("invalid script result: %w: %s", err, msg)
		}
		return Result{}, fmt.Errorf("invalid script result: %w", err)
	}
	if result.Env == nil {
		result.Env = map[string]string{}
	}
	if result.Logs == nil {
		result.Logs = []string{}
	}
	return result, nil
}
