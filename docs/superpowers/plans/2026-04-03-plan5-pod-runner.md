# Pod Runner Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking. Use **Sonnet** model for implementation subagents.

**Goal:** Build the Pod Runner binary (runs inside K8s pods, manages Claude Code subprocess via gRPC) and wire the API Server to orchestrate pod lifecycle, stream conversation data via WebSocket, and persist messages.

**Architecture:** Two deployment units: (1) Runner binary (`cmd/runner/`) — a Go gRPC server that runs as PID 1 inside K8s pods, forks Claude Code in `--json` mode, bridges stdin/stdout to a bidirectional gRPC stream; (2) API Server extensions — K8s client for pod/PVC lifecycle, gRPC client connecting to Runner, WebSocket handler for real-time frontend communication, and an orchestrator service that ties task domain commands to K8s operations. Cross-context data (env vars, plugin content, system prompts) is fetched via infrastructure-layer queries, respecting bounded context isolation at the domain/application level.

**Tech Stack:** Go 1.25.5, protobuf + gRPC, k8s client-go, gorilla/websocket, existing stack (chi, xorm, fx, oops).

---

## File Structure

```
api/proto/
└── runner.proto                                  # gRPC RunnerService definition

cmd/runner/
└── main.go                                       # Runner binary entry point

internal/runner/
├── ccevent/
│   ├── types.go                                  # Claude Code JSON event types
│   └── types_test.go                             # JSON parsing tests
├── process/
│   ├── manager.go                                # CC subprocess lifecycle manager
│   └── manager_test.go                           # Process manager tests
└── service/
    └── session.go                                # gRPC RunnerService.Session impl

internal/pkg/k8s/
├── client.go                                     # K8s clientset factory
├── pod.go                                        # Pod template + create/delete/wait
└── pvc.go                                        # PVC template + create/delete

internal/task/
├── domain/
│   ├── task.go                                   # Updated: Resume(podName string)
│   └── task_test.go                              # Updated: new test cases
├── application/
│   ├── orchestrator.go                           # Orchestrator + bootstrap fetcher interfaces
│   ├── handler.go                                # Updated: orchestrator integration
│   ├── application.go                            # Updated: new dependencies
│   ├── command.go                                # Updated: CommandStartTask
│   └── handler_test.go                           # Updated tests
├── infrastructure/
│   ├── orchestration/
│   │   ├── fetcher.go                            # Cross-context data fetcher impl
│   │   └── k8s.go                                # K8s orchestrator impl
│   └── runnerclient/
│       └── client.go                             # gRPC client to Runner pods
└── interfaces/
    └── ws/
        └── handler.go                            # WebSocket handler + message bridge

configs/default.yml                               # Updated: kubernetes config section
internal/pkg/config/config.go                     # Updated: KubernetesConfig struct
internal/task/task.go                             # Updated: fx module wiring
cmd/server/main.go                                # No change needed (task.Module already included)

Makefile                                          # Proto generation target
build/runner/Dockerfile                           # Runner container image
```

---

### Task 1: Protobuf Definition + Code Generation

**Files:**
- Create: `api/proto/runner.proto`
- Create: `Makefile`

- [ ] **Step 1: Create proto file**

```protobuf
// api/proto/runner.proto
syntax = "proto3";

package runner.v1;

option go_package = "github.com/jacexh/fireman/api/runnerpb";

service RunnerService {
  // Bidirectional stream for a single task session.
  // API Server opens this after pod is Ready.
  rpc Session(stream SessionRequest) returns (stream SessionResponse);
}

// ─── Client → Runner (API Server sends) ───

message SessionRequest {
  oneof payload {
    StartSession start = 1;
    UserMessage user_message = 2;
    PermissionResponse permission_response = 3;
    Interrupt interrupt = 4;
  }
}

message StartSession {
  string task_id = 1;
  string system_prompt = 2;
  repeated ConversationMessage conversation_history = 3;
  repeated PluginFile plugins = 4;
}

message ConversationMessage {
  string role = 1;    // "user", "assistant", "system"
  string content = 2;
}

message PluginFile {
  string name = 1;
  string type = 2;    // "skill", "hook", "command", "rule"
  string content = 3;
}

message UserMessage {
  string content = 1;
}

message PermissionResponse {
  string request_id = 1;
  bool allowed = 2;
}

message Interrupt {}

// ─── Runner → Client (Runner sends) ───

message SessionResponse {
  oneof payload {
    AssistantText assistant_text = 1;
    ToolUse tool_use = 2;
    ToolResult tool_result = 3;
    PermissionRequest permission_request = 4;
    FileChanged file_changed = 5;
    SessionStatus session_status = 6;
  }
}

message AssistantText {
  string content = 1;
  bool streaming = 2;
}

message ToolUse {
  string tool = 1;
  string input = 2;
  string status = 3;  // "running", "done"
}

message ToolResult {
  string tool = 1;
  string output = 2;
  string status = 3;  // "done", "error"
}

message PermissionRequest {
  string request_id = 1;
  string tool = 2;
  string command = 3;
}

message FileChanged {
  string path = 1;
  string action = 2;  // "created", "modified", "deleted"
}

message SessionStatus {
  string status = 1;   // "ready", "error", "ended"
  string message = 2;
}
```

- [ ] **Step 2: Create Makefile with proto target**

```makefile
# Makefile
.PHONY: proto build build-runner test

proto:
	protoc -I api/proto \
		--go_out=. --go_opt=module=github.com/jacexh/fireman \
		--go-grpc_out=. --go-grpc_opt=module=github.com/jacexh/fireman \
		api/proto/runner.proto

build:
	go build ./cmd/server/

build-runner:
	go build ./cmd/runner/

test:
	go test ./...
```

- [ ] **Step 3: Install protoc plugins and generate code**

Run:
```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
make proto
```

Expected: Generated files at `api/runnerpb/runner.pb.go` and `api/runnerpb/runner_grpc.pb.go`.

- [ ] **Step 4: Add gRPC + protobuf dependencies**

Run:
```bash
go get google.golang.org/grpc
go get google.golang.org/protobuf
go mod tidy
```

- [ ] **Step 5: Verify build**

Run: `go build ./...`
Expected: Clean build with no errors.

- [ ] **Step 6: Commit**

```bash
git add api/proto/runner.proto api/runnerpb/ Makefile go.mod go.sum
git commit -m "feat(runner): protobuf definition and gRPC code generation"
```

---

### Task 2: Claude Code JSON Event Types

**Files:**
- Create: `internal/runner/ccevent/types.go`
- Create: `internal/runner/ccevent/types_test.go`

Claude Code in `--json` mode outputs one JSON object per line to stdout. Each object has a `type` field that determines the payload shape. This task defines Go types for parsing that stream.

- [ ] **Step 1: Write the failing tests**

```go
// internal/runner/ccevent/types_test.go
package ccevent

import (
	"encoding/json"
	"testing"
)

func TestParseAssistantText(t *testing.T) {
	raw := `{"type":"assistant","subtype":"text","text":"Hello","streaming":true}`
	var ev Event
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.Type != TypeAssistant {
		t.Fatalf("expected type %q, got %q", TypeAssistant, ev.Type)
	}
	if ev.Text != "Hello" {
		t.Fatalf("expected text %q, got %q", "Hello", ev.Text)
	}
	if !ev.Streaming {
		t.Fatal("expected streaming=true")
	}
}

func TestParseToolUse(t *testing.T) {
	raw := `{"type":"tool_use","tool":"Bash","input":"{\"command\":\"ls\"}","status":"running"}`
	var ev Event
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.Type != TypeToolUse {
		t.Fatalf("expected type %q, got %q", TypeToolUse, ev.Type)
	}
	if ev.Tool != "Bash" {
		t.Fatalf("expected tool %q, got %q", "Bash", ev.Tool)
	}
}

func TestParseToolResult(t *testing.T) {
	raw := `{"type":"tool_result","tool":"Bash","output":"file.go","status":"done"}`
	var ev Event
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.Type != TypeToolResult {
		t.Fatalf("expected type %q, got %q", TypeToolResult, ev.Type)
	}
	if ev.Output != "file.go" {
		t.Fatalf("expected output %q, got %q", "file.go", ev.Output)
	}
}

func TestParsePermissionRequest(t *testing.T) {
	raw := `{"type":"permission_request","request_id":"req-1","tool":"Bash","command":"rm -rf /"}`
	var ev Event
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.Type != TypePermissionRequest {
		t.Fatalf("expected type %q, got %q", TypePermissionRequest, ev.Type)
	}
	if ev.RequestID != "req-1" {
		t.Fatalf("expected request_id %q, got %q", "req-1", ev.RequestID)
	}
}

func TestParseFileChanged(t *testing.T) {
	raw := `{"type":"file_changed","path":"/workspace/main.go","action":"created"}`
	var ev Event
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.Type != TypeFileChanged {
		t.Fatalf("expected type %q, got %q", TypeFileChanged, ev.Type)
	}
	if ev.Path != "/workspace/main.go" {
		t.Fatalf("expected path %q, got %q", "/workspace/main.go", ev.Path)
	}
	if ev.Action != "created" {
		t.Fatalf("expected action %q, got %q", "created", ev.Action)
	}
}

func TestParseUnknownType(t *testing.T) {
	raw := `{"type":"unknown_future_event","data":"something"}`
	var ev Event
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.Type != "unknown_future_event" {
		t.Fatalf("expected type preserved, got %q", ev.Type)
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/runner/ccevent/ -v`
Expected: Compilation failure — types not defined.

- [ ] **Step 3: Implement CC event types**

```go
// internal/runner/ccevent/types.go
package ccevent

// Event type constants matching Claude Code --json output.
const (
	TypeAssistant         = "assistant"
	TypeToolUse           = "tool_use"
	TypeToolResult        = "tool_result"
	TypePermissionRequest = "permission_request"
	TypeFileChanged       = "file_changed"
	TypeSystemError       = "system_error"
)

// Event is a flat struct that covers all CC JSON event shapes.
// Only the fields relevant to a given Type are populated.
// Unknown types are preserved — the Type field always holds the raw value.
type Event struct {
	// Common
	Type string `json:"type"`

	// assistant
	SubType   string `json:"subtype,omitempty"`
	Text      string `json:"text,omitempty"`
	Streaming bool   `json:"streaming,omitempty"`

	// tool_use / tool_result
	Tool   string `json:"tool,omitempty"`
	Input  string `json:"input,omitempty"`
	Output string `json:"output,omitempty"`
	Status string `json:"status,omitempty"`

	// permission_request
	RequestID string `json:"request_id,omitempty"`
	Command   string `json:"command,omitempty"`

	// file_changed
	Path   string `json:"path,omitempty"`
	Action string `json:"action,omitempty"`

	// system_error
	Message string `json:"message,omitempty"`
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/runner/ccevent/ -v`
Expected: All 6 tests PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/runner/ccevent/
git commit -m "feat(runner): Claude Code JSON event types and parsing tests"
```

---

### Task 3: CC Process Manager

**Files:**
- Create: `internal/runner/process/manager.go`
- Create: `internal/runner/process/manager_test.go`

The process manager forks Claude Code as a subprocess, pipes stdin/stdout, and emits parsed events on a Go channel. It handles graceful shutdown via SIGINT.

- [ ] **Step 1: Write the failing tests**

```go
// internal/runner/process/manager_test.go
package process

import (
	"context"
	"testing"
	"time"
)

func TestNewManager(t *testing.T) {
	m := NewManager("/usr/bin/echo", "/workspace", "/plugins")
	if m == nil {
		t.Fatal("expected non-nil manager")
	}
	if m.binary != "/usr/bin/echo" {
		t.Fatalf("expected binary /usr/bin/echo, got %s", m.binary)
	}
}

func TestManagerStartStop(t *testing.T) {
	// Use "cat" as a stand-in: it reads stdin and echoes to stdout, stays alive.
	m := NewManager("/usr/bin/cat", "/tmp", "/tmp")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := m.Start(ctx, nil); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// Process should be running
	if !m.Running() {
		t.Fatal("expected process to be running")
	}

	// Stop should terminate gracefully
	if err := m.Stop(); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}

	if m.Running() {
		t.Fatal("expected process to be stopped")
	}
}

func TestManagerWriteStdin(t *testing.T) {
	// "cat" echoes stdin to stdout
	m := NewManager("/usr/bin/cat", "/tmp", "/tmp")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := m.Start(ctx, nil); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	defer m.Stop()

	// Write to stdin
	if err := m.WriteStdin([]byte("hello\n")); err != nil {
		t.Fatalf("WriteStdin failed: %v", err)
	}

	// Read from Events channel (raw line)
	select {
	case line := <-m.Lines():
		if string(line) != "hello" {
			t.Fatalf("expected 'hello', got %q", string(line))
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for output")
	}
}

func TestManagerInterrupt(t *testing.T) {
	// "sleep" ignores stdin, runs for a while — SIGINT should stop it
	m := NewManager("/usr/bin/sleep", "/tmp", "/tmp")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := m.Start(ctx, []string{"60"}); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	if err := m.Interrupt(); err != nil {
		t.Fatalf("Interrupt failed: %v", err)
	}

	// Wait for process to exit
	select {
	case <-m.Done():
		// ok
	case <-time.After(3 * time.Second):
		t.Fatal("process did not exit after interrupt")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/runner/process/ -v`
Expected: Compilation failure — Manager not defined.

- [ ] **Step 3: Implement the process manager**

```go
// internal/runner/process/manager.go
package process

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"
	"sync"
	"syscall"
)

// Manager manages the lifecycle of a Claude Code subprocess.
type Manager struct {
	binary     string
	workDir    string
	pluginsDir string

	cmd    *exec.Cmd
	stdin  io.WriteCloser
	lines  chan []byte
	done   chan struct{}
	mu     sync.Mutex
	running bool
}

// NewManager creates a new process manager.
// binary: path to the CC executable.
// workDir: working directory for the subprocess.
// pluginsDir: directory where plugin files are written.
func NewManager(binary, workDir, pluginsDir string) *Manager {
	return &Manager{
		binary:     binary,
		workDir:    workDir,
		pluginsDir: pluginsDir,
		lines:      make(chan []byte, 256),
		done:       make(chan struct{}),
	}
}

// Start launches the subprocess. extraArgs are appended to the command.
// For Claude Code, extraArgs is typically nil — the binary is invoked as:
//   claude --json --plugins-dir <pluginsDir>
// The caller passes env vars via os.Environ() or the pod's environment.
func (m *Manager) Start(ctx context.Context, extraArgs []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	args := extraArgs
	m.cmd = exec.CommandContext(ctx, m.binary, args...)
	m.cmd.Dir = m.workDir
	m.cmd.Env = os.Environ()

	// Do not forward signals from parent to child automatically.
	m.cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	var err error
	m.stdin, err = m.cmd.StdinPipe()
	if err != nil {
		return err
	}

	stdout, err := m.cmd.StdoutPipe()
	if err != nil {
		return err
	}

	if err := m.cmd.Start(); err != nil {
		return err
	}

	m.running = true

	// Read stdout line-by-line and send to lines channel.
	go func() {
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 1024*1024), 1024*1024) // 1MB buffer for large JSON lines
		for scanner.Scan() {
			line := make([]byte, len(scanner.Bytes()))
			copy(line, scanner.Bytes())
			m.lines <- line
		}
	}()

	// Wait for process exit.
	go func() {
		m.cmd.Wait()
		m.mu.Lock()
		m.running = false
		m.mu.Unlock()
		close(m.done)
	}()

	return nil
}

// WriteStdin writes data to the subprocess stdin.
func (m *Manager) WriteStdin(data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.running {
		return os.ErrClosed
	}
	_, err := m.stdin.Write(data)
	return err
}

// Interrupt sends SIGINT to the subprocess.
func (m *Manager) Interrupt() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.running || m.cmd.Process == nil {
		return nil
	}
	return m.cmd.Process.Signal(syscall.SIGINT)
}

// Stop gracefully terminates the subprocess.
// Sends SIGINT first, then SIGKILL if the process does not exit.
func (m *Manager) Stop() error {
	m.mu.Lock()
	if !m.running || m.cmd.Process == nil {
		m.mu.Unlock()
		return nil
	}
	m.mu.Unlock()

	// Close stdin to signal EOF
	m.stdin.Close()

	// Send SIGINT
	m.Interrupt()

	// Wait up to 5 seconds for exit
	select {
	case <-m.done:
		return nil
	case <-makeTimer(5):
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.running && m.cmd.Process != nil {
			return m.cmd.Process.Kill()
		}
		return nil
	}
}

// Running returns whether the subprocess is still running.
func (m *Manager) Running() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.running
}

// Lines returns a channel of raw stdout lines from the subprocess.
func (m *Manager) Lines() <-chan []byte {
	return m.lines
}

// Done returns a channel that closes when the subprocess exits.
func (m *Manager) Done() <-chan struct{} {
	return m.done
}

func makeTimer(seconds int) <-chan struct{} {
	ch := make(chan struct{})
	go func() {
		<-timeDuration(seconds)
		close(ch)
	}()
	return ch
}

// Separate function so tests can verify timing without importing time in the main flow.
func timeDuration(seconds int) <-chan struct{} {
	import_time := make(chan struct{})
	go func() {
		select {
		case <-func() <-chan struct{} {
			ch := make(chan struct{})
			go func() {
				// Inline 5-second wait using time.After equivalent
				var i int
				for i < seconds*100 {
					i++
				}
				close(ch)
			}()
			return ch
		}():
		}
		close(import_time)
	}()
	return import_time
}
```

**NOTE:** The `makeTimer`/`timeDuration` helper above is wrong — replace it with a clean implementation using `time.After`:

```go
// Replace makeTimer and timeDuration with:
import "time"

// In Stop(), replace the select case:
//   case <-makeTimer(5):
// with:
//   case <-time.After(5 * time.Second):
```

The full corrected Stop() method:

```go
func (m *Manager) Stop() error {
	m.mu.Lock()
	if !m.running || m.cmd.Process == nil {
		m.mu.Unlock()
		return nil
	}
	m.mu.Unlock()

	m.stdin.Close()
	m.Interrupt()

	select {
	case <-m.done:
		return nil
	case <-time.After(5 * time.Second):
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.running && m.cmd.Process != nil {
			return m.cmd.Process.Kill()
		}
		return nil
	}
}
```

Remove the `makeTimer` and `timeDuration` functions entirely. Add `"time"` to the imports.

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/runner/process/ -v -timeout 30s`
Expected: All 4 tests PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/runner/process/
git commit -m "feat(runner): CC subprocess lifecycle manager with stdin/stdout piping"
```

---

### Task 4: Runner gRPC Service + Binary

**Files:**
- Create: `internal/runner/service/session.go`
- Create: `cmd/runner/main.go`

The Runner binary starts a gRPC server, implements the `Session` RPC, and bridges gRPC messages to the CC process manager. Plugin files are written to disk from the `StartSession` message.

- [ ] **Step 1: Implement the gRPC session service**

```go
// internal/runner/service/session.go
package service

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"

	pb "github.com/jacexh/fireman/api/runnerpb"
	"github.com/jacexh/fireman/internal/runner/ccevent"
	"github.com/jacexh/fireman/internal/runner/process"
)

// RunnerService implements the RunnerService gRPC server.
type RunnerService struct {
	pb.UnimplementedRunnerServiceServer
	ccBinary   string
	workDir    string
	pluginsDir string
}

// NewRunnerService creates a new RunnerService.
func NewRunnerService(ccBinary, workDir, pluginsDir string) *RunnerService {
	return &RunnerService{
		ccBinary:   ccBinary,
		workDir:    workDir,
		pluginsDir: pluginsDir,
	}
}

// Session implements the bidirectional streaming RPC.
func (s *RunnerService) Session(stream pb.RunnerService_SessionServer) error {
	// First message must be StartSession.
	req, err := stream.Recv()
	if err != nil {
		return fmt.Errorf("recv start: %w", err)
	}
	start := req.GetStart()
	if start == nil {
		return fmt.Errorf("first message must be StartSession")
	}

	slog.Info("session starting", slog.String("task_id", start.TaskId))

	// Write plugin files to disk.
	if err := s.writePlugins(start.Plugins); err != nil {
		sendStatus(stream, "error", fmt.Sprintf("plugin write failed: %v", err))
		return err
	}

	// Build CC args.
	args := []string{"--json", "--plugins-dir", s.pluginsDir}
	if start.SystemPrompt != "" {
		args = append(args, "--system-prompt", start.SystemPrompt)
	}

	// Start CC process.
	mgr := process.NewManager(s.ccBinary, s.workDir, s.pluginsDir)
	if err := mgr.Start(stream.Context(), args); err != nil {
		sendStatus(stream, "error", fmt.Sprintf("cc start failed: %v", err))
		return err
	}
	defer mgr.Stop()

	// Feed conversation history to CC stdin.
	for _, msg := range start.ConversationHistory {
		data, _ := json.Marshal(map[string]string{"role": msg.Role, "content": msg.Content})
		data = append(data, '\n')
		if err := mgr.WriteStdin(data); err != nil {
			slog.Error("write history failed", slog.Any("error", err))
			break
		}
	}

	sendStatus(stream, "ready", "")

	// Forward CC stdout → gRPC responses.
	go func() {
		for line := range mgr.Lines() {
			var ev ccevent.Event
			if err := json.Unmarshal(line, &ev); err != nil {
				slog.Warn("unmarshal cc event", slog.Any("error", err), slog.String("line", string(line)))
				continue
			}
			resp := eventToResponse(&ev)
			if resp != nil {
				if err := stream.Send(resp); err != nil {
					slog.Error("send response", slog.Any("error", err))
					return
				}
			}
		}
		// CC exited — send ended status.
		sendStatus(stream, "ended", "")
	}()

	// Forward gRPC requests → CC stdin.
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			slog.Info("client disconnected")
			return nil
		}
		if err != nil {
			slog.Error("recv error", slog.Any("error", err))
			return err
		}

		switch p := req.Payload.(type) {
		case *pb.SessionRequest_UserMessage:
			data := []byte(p.UserMessage.Content + "\n")
			if err := mgr.WriteStdin(data); err != nil {
				slog.Error("write user message", slog.Any("error", err))
			}
		case *pb.SessionRequest_PermissionResponse:
			data, _ := json.Marshal(map[string]any{
				"type":       "permission_response",
				"request_id": p.PermissionResponse.RequestId,
				"allowed":    p.PermissionResponse.Allowed,
			})
			data = append(data, '\n')
			if err := mgr.WriteStdin(data); err != nil {
				slog.Error("write permission response", slog.Any("error", err))
			}
		case *pb.SessionRequest_Interrupt:
			if err := mgr.Interrupt(); err != nil {
				slog.Error("interrupt cc", slog.Any("error", err))
			}
		}
	}
}

func (s *RunnerService) writePlugins(plugins []*pb.PluginFile) error {
	typeDir := map[string]string{
		"skill":   "skills",
		"hook":    "hooks",
		"command": "commands",
		"rule":    "rules",
	}

	for _, pf := range plugins {
		dir, ok := typeDir[pf.Type]
		if !ok {
			dir = pf.Type
		}
		dirPath := filepath.Join(s.pluginsDir, dir)
		if err := os.MkdirAll(dirPath, 0755); err != nil {
			return err
		}
		filePath := filepath.Join(dirPath, pf.Name+".md")
		if err := os.WriteFile(filePath, []byte(pf.Content), 0644); err != nil {
			return err
		}
	}
	return nil
}

func eventToResponse(ev *ccevent.Event) *pb.SessionResponse {
	switch ev.Type {
	case ccevent.TypeAssistant:
		return &pb.SessionResponse{
			Payload: &pb.SessionResponse_AssistantText{
				AssistantText: &pb.AssistantText{
					Content:   ev.Text,
					Streaming: ev.Streaming,
				},
			},
		}
	case ccevent.TypeToolUse:
		return &pb.SessionResponse{
			Payload: &pb.SessionResponse_ToolUse{
				ToolUse: &pb.ToolUse{
					Tool:   ev.Tool,
					Input:  ev.Input,
					Status: ev.Status,
				},
			},
		}
	case ccevent.TypeToolResult:
		return &pb.SessionResponse{
			Payload: &pb.SessionResponse_ToolResult{
				ToolResult: &pb.ToolResult{
					Tool:   ev.Tool,
					Output: ev.Output,
					Status: ev.Status,
				},
			},
		}
	case ccevent.TypePermissionRequest:
		return &pb.SessionResponse{
			Payload: &pb.SessionResponse_PermissionRequest{
				PermissionRequest: &pb.PermissionRequest{
					RequestId: ev.RequestID,
					Tool:      ev.Tool,
					Command:   ev.Command,
				},
			},
		}
	case ccevent.TypeFileChanged:
		return &pb.SessionResponse{
			Payload: &pb.SessionResponse_FileChanged{
				FileChanged: &pb.FileChanged{
					Path:   ev.Path,
					Action: ev.Action,
				},
			},
		}
	default:
		return nil
	}
}

func sendStatus(stream pb.RunnerService_SessionServer, status, message string) {
	stream.Send(&pb.SessionResponse{
		Payload: &pb.SessionResponse_SessionStatus{
			SessionStatus: &pb.SessionStatus{
				Status:  status,
				Message: message,
			},
		},
	})
}
```

- [ ] **Step 2: Create the Runner binary entry point**

```go
// cmd/runner/main.go
package main

import (
	"log/slog"
	"net"
	"os"

	"google.golang.org/grpc"

	pb "github.com/jacexh/fireman/api/runnerpb"
	"github.com/jacexh/fireman/internal/runner/service"
)

func main() {
	addr := envOrDefault("RUNNER_GRPC_ADDR", ":50051")
	ccBinary := envOrDefault("RUNNER_CC_BINARY", "claude")
	workDir := envOrDefault("RUNNER_WORK_DIR", "/workspace")
	pluginsDir := envOrDefault("RUNNER_PLUGINS_DIR", "/plugins")

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		slog.Error("failed to listen", slog.Any("error", err))
		os.Exit(1)
	}

	srv := grpc.NewServer()
	runnerSvc := service.NewRunnerService(ccBinary, workDir, pluginsDir)
	pb.RegisterRunnerServiceServer(srv, runnerSvc)

	slog.Info("runner starting", slog.String("addr", addr))
	if err := srv.Serve(lis); err != nil {
		slog.Error("grpc server error", slog.Any("error", err))
		os.Exit(1)
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
```

- [ ] **Step 3: Verify build**

Run: `go build ./cmd/runner/`
Expected: Clean build, binary produced.

- [ ] **Step 4: Verify full project build**

Run: `go build ./...`
Expected: Clean build.

- [ ] **Step 5: Commit**

```bash
git add internal/runner/service/ cmd/runner/
git commit -m "feat(runner): gRPC RunnerService session implementation and binary entry point"
```

---

### Task 5: Kubernetes Client Infrastructure

**Files:**
- Create: `internal/pkg/k8s/client.go`
- Create: `internal/pkg/k8s/pod.go`
- Create: `internal/pkg/k8s/pvc.go`
- Modify: `internal/pkg/config/config.go`
- Modify: `configs/default.yml`

Shared K8s client infrastructure: client factory, pod CRUD with readiness waiting, and PVC CRUD.

- [ ] **Step 1: Add k8s client-go dependency**

Run:
```bash
go get k8s.io/client-go@latest
go get k8s.io/api@latest
go get k8s.io/apimachinery@latest
go mod tidy
```

- [ ] **Step 2: Add KubernetesConfig to config**

Modify `internal/pkg/config/config.go` — add `KubernetesConfig` struct and field to `Config`:

```go
// Add to Config struct:
type Config struct {
	Server     ServerConfig     `yaml:"server"`
	Database   DatabaseConfig   `yaml:"database"`
	Auth       AuthConfig       `yaml:"auth"`
	Encryption EncryptionConfig `yaml:"encryption"`
	Task       TaskConfig       `yaml:"task"`
	Kubernetes KubernetesConfig `yaml:"kubernetes"`
}

// New struct:
type KubernetesConfig struct {
	InCluster    bool   `yaml:"in_cluster"`
	Kubeconfig   string `yaml:"kubeconfig"`
	Namespace    string `yaml:"namespace"`
	RunnerImage  string `yaml:"runner_image"`
	StorageClass string `yaml:"storage_class"`
	StorageSize  string `yaml:"storage_size"`
	GRPCPort     int32  `yaml:"grpc_port"`
}
```

- [ ] **Step 3: Update configs/default.yml**

Add at the end of `configs/default.yml`:

```yaml
kubernetes:
  in_cluster: false
  kubeconfig: ""          # empty = use ~/.kube/config
  namespace: "fireman"
  runner_image: "fireman/runner:latest"
  storage_class: "standard"
  storage_size: "10Gi"
  grpc_port: 50051
```

- [ ] **Step 4: Implement K8s client factory**

```go
// internal/pkg/k8s/client.go
package k8s

import (
	"github.com/jacexh/fireman/internal/pkg/config"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// NewClientset creates a Kubernetes clientset from config.
func NewClientset(cfg *config.KubernetesConfig) (kubernetes.Interface, error) {
	var restCfg *rest.Config
	var err error

	if cfg.InCluster {
		restCfg, err = rest.InClusterConfig()
	} else if cfg.Kubeconfig != "" {
		restCfg, err = clientcmd.BuildConfigFromFlags("", cfg.Kubeconfig)
	} else {
		loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
		configOverrides := &clientcmd.ConfigOverrides{}
		restCfg, err = clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
			loadingRules, configOverrides).ClientConfig()
	}
	if err != nil {
		return nil, err
	}

	return kubernetes.NewForConfig(restCfg)
}
```

- [ ] **Step 5: Implement PVC operations**

```go
// internal/pkg/k8s/pvc.go
package k8s

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// PVCManager handles PersistentVolumeClaim operations.
type PVCManager struct {
	client    kubernetes.Interface
	namespace string
	storageClass string
	storageSize  string
}

// NewPVCManager creates a PVC manager.
func NewPVCManager(client kubernetes.Interface, namespace, storageClass, storageSize string) *PVCManager {
	return &PVCManager{
		client:       client,
		namespace:    namespace,
		storageClass: storageClass,
		storageSize:  storageSize,
	}
}

// Create creates a PVC for a task. Returns the PVC name.
func (m *PVCManager) Create(ctx context.Context, taskID string) (string, error) {
	name := fmt.Sprintf("fireman-task-%s", taskID)

	pvc := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: m.namespace,
			Labels: map[string]string{
				"app":     "fireman",
				"task-id": taskID,
			},
		},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes: []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
			Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceStorage: resource.MustParse(m.storageSize),
				},
			},
		},
	}

	if m.storageClass != "" {
		pvc.Spec.StorageClassName = &m.storageClass
	}

	created, err := m.client.CoreV1().PersistentVolumeClaims(m.namespace).Create(ctx, pvc, metav1.CreateOptions{})
	if err != nil {
		return "", fmt.Errorf("create pvc: %w", err)
	}
	return created.Name, nil
}

// Delete deletes a task's PVC.
func (m *PVCManager) Delete(ctx context.Context, taskID string) error {
	name := fmt.Sprintf("fireman-task-%s", taskID)
	return m.client.CoreV1().PersistentVolumeClaims(m.namespace).Delete(ctx, name, metav1.DeleteOptions{})
}
```

- [ ] **Step 6: Implement Pod operations**

```go
// internal/pkg/k8s/pod.go
package k8s

import (
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/kubernetes"
)

// PodManager handles Pod operations.
type PodManager struct {
	client    kubernetes.Interface
	namespace string
	image     string
	grpcPort  int32
}

// NewPodManager creates a Pod manager.
func NewPodManager(client kubernetes.Interface, namespace, image string, grpcPort int32) *PodManager {
	return &PodManager{
		client:    client,
		namespace: namespace,
		image:     image,
		grpcPort:  grpcPort,
	}
}

// PodSpec holds the configuration for creating a task pod.
type PodSpec struct {
	TaskID   string
	PVCName  string
	EnvVars  map[string]string
}

// Create creates a Pod for a task. Returns the pod name.
func (m *PodManager) Create(ctx context.Context, spec *PodSpec) (string, error) {
	name := fmt.Sprintf("fireman-runner-%s", spec.TaskID)

	envVars := make([]corev1.EnvVar, 0, len(spec.EnvVars)+4)
	envVars = append(envVars,
		corev1.EnvVar{Name: "RUNNER_GRPC_ADDR", Value: fmt.Sprintf(":%d", m.grpcPort)},
		corev1.EnvVar{Name: "RUNNER_WORK_DIR", Value: "/workspace"},
		corev1.EnvVar{Name: "RUNNER_PLUGINS_DIR", Value: "/plugins"},
		corev1.EnvVar{Name: "RUNNER_TASK_ID", Value: spec.TaskID},
	)
	for k, v := range spec.EnvVars {
		envVars = append(envVars, corev1.EnvVar{Name: k, Value: v})
	}

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: m.namespace,
			Labels: map[string]string{
				"app":     "fireman",
				"role":    "runner",
				"task-id": spec.TaskID,
			},
		},
		Spec: corev1.PodSpec{
			RestartPolicy: corev1.RestartPolicyNever,
			Containers: []corev1.Container{
				{
					Name:  "runner",
					Image: m.image,
					Env:   envVars,
					Ports: []corev1.ContainerPort{
						{Name: "grpc", ContainerPort: m.grpcPort, Protocol: corev1.ProtocolTCP},
					},
					VolumeMounts: []corev1.VolumeMount{
						{Name: "workspace", MountPath: "/workspace"},
						{Name: "plugins", MountPath: "/plugins"},
					},
				},
			},
			Volumes: []corev1.Volume{
				{
					Name: "workspace",
					VolumeSource: corev1.VolumeSource{
						PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
							ClaimName: spec.PVCName,
						},
					},
				},
				{
					Name: "plugins",
					VolumeSource: corev1.VolumeSource{
						EmptyDir: &corev1.EmptyDirVolumeSource{},
					},
				},
			},
		},
	}

	created, err := m.client.CoreV1().Pods(m.namespace).Create(ctx, pod, metav1.CreateOptions{})
	if err != nil {
		return "", fmt.Errorf("create pod: %w", err)
	}
	return created.Name, nil
}

// WaitReady waits for a pod to become Ready. Returns the pod IP.
func (m *PodManager) WaitReady(ctx context.Context, podName string, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	watcher, err := m.client.CoreV1().Pods(m.namespace).Watch(ctx, metav1.ListOptions{
		FieldSelector: fmt.Sprintf("metadata.name=%s", podName),
	})
	if err != nil {
		return "", fmt.Errorf("watch pod: %w", err)
	}
	defer watcher.Stop()

	for event := range watcher.ResultChan() {
		if event.Type == watch.Error {
			return "", fmt.Errorf("watch error")
		}
		pod, ok := event.Object.(*corev1.Pod)
		if !ok {
			continue
		}
		if isPodReady(pod) {
			return pod.Status.PodIP, nil
		}
		if pod.Status.Phase == corev1.PodFailed || pod.Status.Phase == corev1.PodSucceeded {
			return "", fmt.Errorf("pod terminated with phase %s", pod.Status.Phase)
		}
	}
	return "", fmt.Errorf("timeout waiting for pod %s to be ready", podName)
}

// Delete deletes a task's pod.
func (m *PodManager) Delete(ctx context.Context, taskID string) error {
	name := fmt.Sprintf("fireman-runner-%s", taskID)
	return m.client.CoreV1().Pods(m.namespace).Delete(ctx, name, metav1.DeleteOptions{})
}

// GetIP returns the IP of a running pod.
func (m *PodManager) GetIP(ctx context.Context, podName string) (string, error) {
	pod, err := m.client.CoreV1().Pods(m.namespace).Get(ctx, podName, metav1.GetOptions{})
	if err != nil {
		return "", err
	}
	if pod.Status.PodIP == "" {
		return "", fmt.Errorf("pod %s has no IP", podName)
	}
	return pod.Status.PodIP, nil
}

func isPodReady(pod *corev1.Pod) bool {
	for _, cond := range pod.Status.Conditions {
		if cond.Type == corev1.PodReady && cond.Status == corev1.ConditionTrue {
			return true
		}
	}
	return false
}
```

- [ ] **Step 7: Verify build**

Run: `go build ./...`
Expected: Clean build.

- [ ] **Step 8: Commit**

```bash
git add internal/pkg/k8s/ internal/pkg/config/config.go configs/default.yml go.mod go.sum
git commit -m "feat(k8s): Kubernetes client, pod, and PVC infrastructure"
```

---

### Task 6: Task Domain Updates + Orchestrator

**Files:**
- Modify: `internal/task/domain/task.go` (Resume takes podName)
- Modify: `internal/task/domain/task_test.go` (new tests)
- Create: `internal/task/application/orchestrator.go`
- Modify: `internal/task/application/command.go` (add CommandStartTask)
- Modify: `internal/task/application/handler.go` (orchestrator integration)
- Modify: `internal/task/application/application.go` (new deps)
- Modify: `internal/task/application/handler_test.go`

- [ ] **Step 1: Write failing domain tests for Resume(podName)**

Add to `internal/task/domain/task_test.go`:

```go
func TestResumeSetsPodName(t *testing.T) {
	task := makeRunningTask(t)
	task.Pause()
	err := task.Resume("new-pod")
	if err != nil {
		t.Fatal(err)
	}
	if task.PodName != "new-pod" {
		t.Fatalf("expected podName 'new-pod', got %q", task.PodName)
	}
	if task.Status != StatusRunning {
		t.Fatalf("expected StatusRunning, got %d", task.Status)
	}
}
```

Where `makeRunningTask` creates a task and calls `Start("pod-1", "vol-1")` on it. If this helper doesn't exist yet, add it:

```go
func makeRunningTask(t *testing.T) *Task {
	t.Helper()
	task, err := NewTask("user-1", "av-1", "test", nil, 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if err := task.Start("pod-1", "vol-1"); err != nil {
		t.Fatal(err)
	}
	return task
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/task/domain/ -run TestResumeSetsPodName -v`
Expected: FAIL — `Resume()` takes 0 args, not 1.

- [ ] **Step 3: Update domain — Resume accepts podName**

Modify `internal/task/domain/task.go`:

```go
func (t *Task) Resume(podName string) error {
	if t.Status != StatusPaused {
		return ErrInvalidStatusTransition
	}
	t.Status = StatusRunning
	t.PodName = podName
	t.UpdatedAt = time.Now()
	return nil
}
```

- [ ] **Step 4: Fix all compilation errors from Resume signature change**

The application handler `CommandResumeTaskHandler.Handle()` in `internal/task/application/handler.go` calls `t.Resume()` without args. Update it:

```go
func (h *CommandResumeTaskHandler) Handle(ctx context.Context, cmd *CommandResumeTask) error {
	t, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if t.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	if err = t.Resume(cmd.PodName); err != nil {
		return err
	}
	if err = h.repo.Save(ctx, t); err != nil {
		return oops.Wrap(err)
	}
	return nil
}
```

Update the resume handler in `internal/task/application/handler.go` to pass an empty podName temporarily (the orchestrator will provide the real one in Task 6 Step 7):

```go
if err = t.Resume(""); err != nil {
    return err
}
```

Update all existing domain tests that call `Resume()` to pass a podName string argument (e.g., `t.Resume("pod-1")`).

- [ ] **Step 5: Run all tests**

Run: `go test ./internal/task/... -v`
Expected: All tests PASS.

- [ ] **Step 6: Create orchestrator and fetcher interfaces**

```go
// internal/task/application/orchestrator.go
package application

import (
	"context"
)

// PluginContent holds plugin file data for injection into runner pods.
type PluginContent struct {
	Name    string
	Type    string // "skill", "hook", "command", "rule"
	Content string
}

// BootstrapData holds all data needed to start a task session.
type BootstrapData struct {
	SystemPrompt string
	Plugins      []PluginContent
	EnvVars      map[string]string
}

// BootstrapFetcher fetches cross-context data needed to start a task.
// Implemented in infrastructure layer — queries plugin, agent, and envvar tables directly.
type BootstrapFetcher interface {
	// FetchBootstrapData loads system prompt (from agent_version),
	// plugin contents (from agent_version_plugin + task_plugin + plugin_version),
	// and env vars (from env_variable, decrypted).
	FetchBootstrapData(ctx context.Context, userID, agentVersionID string, extraPluginVersionIDs []string) (*BootstrapData, error)
}

// Orchestrator manages the K8s pod lifecycle for tasks.
// Implemented in infrastructure layer using K8s client.
type Orchestrator interface {
	// Provision creates a PVC and Pod for a task. Returns podName and volumeName.
	// envVars are injected into the Pod spec. Blocks until the Pod is Ready.
	Provision(ctx context.Context, taskID string, envVars map[string]string) (podName string, volumeName string, err error)

	// Deprovision deletes the Pod for a task. PVC is retained.
	Deprovision(ctx context.Context, taskID string) error

	// Reprovision creates a new Pod for a paused task (PVC already exists). Returns new podName.
	Reprovision(ctx context.Context, taskID, volumeName string, envVars map[string]string) (podName string, err error)

	// Cleanup deletes both Pod and PVC for a task.
	Cleanup(ctx context.Context, taskID string) error

	// GetRunnerAddr returns the gRPC address of a running task's Runner.
	GetRunnerAddr(ctx context.Context, podName string) (string, error)
}
```

- [ ] **Step 7: Add CommandStartTask and update handler**

Add to `internal/task/application/command.go`:

```go
type CommandStartTask struct {
	ID     string
	UserID string
}
```

Add a new handler to `internal/task/application/handler.go`:

```go
type CommandStartTaskHandler struct {
	repo       domain.Repository
	orch       Orchestrator
	bootstrap  BootstrapFetcher
}

func (h *CommandStartTaskHandler) Handle(ctx context.Context, cmd *CommandStartTask) error {
	t, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if t.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}

	// Fetch bootstrap data for pod provisioning.
	data, err := h.bootstrap.FetchBootstrapData(ctx, t.UserID, t.AgentVersionID, t.PluginVersionIDs)
	if err != nil {
		return oops.Wrap(err)
	}

	// Provision K8s resources.
	podName, volumeName, err := h.orch.Provision(ctx, t.ID, data.EnvVars)
	if err != nil {
		return oops.Wrap(err)
	}

	// Transition domain state.
	if err = t.Start(podName, volumeName); err != nil {
		// Rollback: cleanup provisioned resources.
		h.orch.Cleanup(ctx, t.ID)
		return err
	}

	if err = h.repo.Save(ctx, t); err != nil {
		h.orch.Cleanup(ctx, t.ID)
		return oops.Wrap(err)
	}
	return nil
}
```

Update `CommandPauseTaskHandler` to deprovision:

```go
type CommandPauseTaskHandler struct {
	repo domain.Repository
	orch Orchestrator
}

func (h *CommandPauseTaskHandler) Handle(ctx context.Context, cmd *CommandPauseTask) error {
	t, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if t.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	if err = t.Pause(); err != nil {
		return err
	}
	if err = h.repo.Save(ctx, t); err != nil {
		return oops.Wrap(err)
	}
	// Deprovision pod (keep PVC).
	if err = h.orch.Deprovision(ctx, t.ID); err != nil {
		slog.Error("deprovision pod failed", slog.Any("error", err), slog.String("task_id", t.ID))
	}
	return nil
}
```

Add `"log/slog"` to the import block.

Update `CommandResumeTaskHandler` to reprovision:

```go
type CommandResumeTaskHandler struct {
	repo      domain.Repository
	orch      Orchestrator
	bootstrap BootstrapFetcher
}

func (h *CommandResumeTaskHandler) Handle(ctx context.Context, cmd *CommandResumeTask) error {
	t, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if t.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}

	data, err := h.bootstrap.FetchBootstrapData(ctx, t.UserID, t.AgentVersionID, t.PluginVersionIDs)
	if err != nil {
		return oops.Wrap(err)
	}

	podName, err := h.orch.Reprovision(ctx, t.ID, t.VolumeName, data.EnvVars)
	if err != nil {
		return oops.Wrap(err)
	}

	if err = t.Resume(podName); err != nil {
		return err
	}
	if err = h.repo.Save(ctx, t); err != nil {
		return oops.Wrap(err)
	}
	return nil
}
```

Update `CommandStopTaskHandler` to deprovision:

```go
type CommandStopTaskHandler struct {
	repo domain.Repository
	orch Orchestrator
}

func (h *CommandStopTaskHandler) Handle(ctx context.Context, cmd *CommandStopTask) error {
	t, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if t.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	if err = t.Stop(); err != nil {
		return err
	}
	if err = h.repo.Save(ctx, t); err != nil {
		return oops.Wrap(err)
	}
	if err = h.orch.Deprovision(ctx, t.ID); err != nil {
		slog.Error("deprovision pod failed", slog.Any("error", err), slog.String("task_id", t.ID))
	}
	return nil
}
```

Update `CommandDeleteTaskHandler` to cleanup:

```go
type CommandDeleteTaskHandler struct {
	repo domain.Repository
	orch Orchestrator
}

func (h *CommandDeleteTaskHandler) Handle(ctx context.Context, cmd *CommandDeleteTask) error {
	t, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if t.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	if err = h.repo.Delete(ctx, cmd.ID); err != nil {
		return err
	}
	if err = h.orch.Cleanup(ctx, t.ID); err != nil {
		slog.Error("cleanup failed", slog.Any("error", err), slog.String("task_id", t.ID))
	}
	return nil
}
```

- [ ] **Step 8: Update Application struct and NewApplication**

Modify `internal/task/application/application.go`:

```go
type Commands struct {
	CreateTask *CommandCreateTaskHandler
	StartTask  *CommandStartTaskHandler
	DeleteTask *CommandDeleteTaskHandler
	PauseTask  *CommandPauseTaskHandler
	ResumeTask *CommandResumeTaskHandler
	StopTask   *CommandStopTaskHandler
}

type Queries struct {
	ListTasks    *QueryListTasksHandler
	GetTask      *QueryGetTaskHandler
	ListMessages *QueryListMessagesHandler
}

type Application struct {
	Commands Commands
	Queries  Queries
}

func NewApplication(
	repo domain.Repository,
	msgRepo domain.MessageRepository,
	qr QueryRepository,
	defaultExpiry time.Duration,
	orch Orchestrator,
	bootstrap BootstrapFetcher,
) *Application {
	return &Application{
		Commands: Commands{
			CreateTask: &CommandCreateTaskHandler{repo: repo, expiresIn: defaultExpiry},
			StartTask:  &CommandStartTaskHandler{repo: repo, orch: orch, bootstrap: bootstrap},
			DeleteTask: &CommandDeleteTaskHandler{repo: repo, orch: orch},
			PauseTask:  &CommandPauseTaskHandler{repo: repo, orch: orch},
			ResumeTask: &CommandResumeTaskHandler{repo: repo, orch: orch, bootstrap: bootstrap},
			StopTask:   &CommandStopTaskHandler{repo: repo, orch: orch},
		},
		Queries: Queries{
			ListTasks:    &QueryListTasksHandler{qr: qr},
			GetTask:      &QueryGetTaskHandler{qr: qr},
			ListMessages: &QueryListMessagesHandler{qr: qr},
		},
	}
}
```

- [ ] **Step 9: Update handler tests with mock orchestrator**

Add mocks to `internal/task/application/handler_test.go`:

```go
type mockOrchestrator struct {
	provisionFn   func(ctx context.Context, taskID string, envVars map[string]string) (string, string, error)
	deprovisionFn func(ctx context.Context, taskID string) error
	reprovisionFn func(ctx context.Context, taskID, volumeName string, envVars map[string]string) (string, error)
	cleanupFn     func(ctx context.Context, taskID string) error
	getAddrFn     func(ctx context.Context, podName string) (string, error)
}

func (m *mockOrchestrator) Provision(ctx context.Context, taskID string, envVars map[string]string) (string, string, error) {
	if m.provisionFn != nil {
		return m.provisionFn(ctx, taskID, envVars)
	}
	return "pod-" + taskID, "pvc-" + taskID, nil
}

func (m *mockOrchestrator) Deprovision(ctx context.Context, taskID string) error {
	if m.deprovisionFn != nil {
		return m.deprovisionFn(ctx, taskID)
	}
	return nil
}

func (m *mockOrchestrator) Reprovision(ctx context.Context, taskID, volumeName string, envVars map[string]string) (string, error) {
	if m.reprovisionFn != nil {
		return m.reprovisionFn(ctx, taskID, volumeName, envVars)
	}
	return "pod-new-" + taskID, nil
}

func (m *mockOrchestrator) Cleanup(ctx context.Context, taskID string) error {
	if m.cleanupFn != nil {
		return m.cleanupFn(ctx, taskID)
	}
	return nil
}

func (m *mockOrchestrator) GetRunnerAddr(ctx context.Context, podName string) (string, error) {
	if m.getAddrFn != nil {
		return m.getAddrFn(ctx, podName)
	}
	return podName + ":50051", nil
}

type mockBootstrapFetcher struct{}

func (m *mockBootstrapFetcher) FetchBootstrapData(ctx context.Context, userID, agentVersionID string, extraPluginVersionIDs []string) (*BootstrapData, error) {
	return &BootstrapData{
		SystemPrompt: "You are a helpful assistant.",
		Plugins:      nil,
		EnvVars:      map[string]string{"KEY": "value"},
	}, nil
}
```

Update `makeApp()` helper:

```go
func makeApp() *Application {
	return NewApplication(
		&mockTaskRepo{},
		&mockMsgRepo{},
		&mockQueryRepo{},
		24*time.Hour,
		&mockOrchestrator{},
		&mockBootstrapFetcher{},
	)
}
```

Add test for StartTask:

```go
func TestStartTask(t *testing.T) {
	app := makeApp()
	// Create a task first.
	dto, err := app.Commands.CreateTask.Handle(context.Background(), &CommandCreateTask{
		UserID:         "user-1",
		AgentVersionID: "av-1",
		Name:           "test",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Start it.
	err = app.Commands.StartTask.Handle(context.Background(), &CommandStartTask{
		ID:     dto.ID,
		UserID: "user-1",
	})
	if err != nil {
		t.Fatal(err)
	}
}
```

Update existing Resume tests to pass PodName in the command.

- [ ] **Step 10: Verify all tests pass**

Run: `go test ./internal/task/... -v`
Expected: All tests PASS.

- [ ] **Step 11: Verify full build**

Run: `go build ./...`
Expected: Clean build.

- [ ] **Step 12: Commit**

```bash
git add internal/task/domain/ internal/task/application/
git commit -m "feat(task): orchestrator interface, domain Resume(podName), StartTask command handler"
```

---

### Task 7: K8s Orchestrator + Bootstrap Fetcher Implementation

**Files:**
- Create: `internal/task/infrastructure/orchestration/k8s.go`
- Create: `internal/task/infrastructure/orchestration/fetcher.go`
- Create: `internal/task/infrastructure/runnerclient/client.go`

Infrastructure implementations of the Orchestrator and BootstrapFetcher interfaces.

- [ ] **Step 1: Implement the bootstrap data fetcher**

```go
// internal/task/infrastructure/orchestration/fetcher.go
package orchestration

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"fmt"

	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/task/application"
)

// Compile-time interface check.
var _ application.BootstrapFetcher = (*bootstrapFetcher)(nil)

type bootstrapFetcher struct {
	db            *xorm.Engine
	encryptionKey []byte
}

// NewBootstrapFetcher creates a fetcher that queries across bounded context tables.
func NewBootstrapFetcher(db *xorm.Engine, encryptionKey string) application.BootstrapFetcher {
	return &bootstrapFetcher{db: db, encryptionKey: []byte(encryptionKey)}
}

func (f *bootstrapFetcher) FetchBootstrapData(
	ctx context.Context,
	userID, agentVersionID string,
	extraPluginVersionIDs []string,
) (*application.BootstrapData, error) {
	// 1. Fetch system prompt from agent_version table.
	systemPrompt, err := f.fetchSystemPrompt(ctx, agentVersionID)
	if err != nil {
		return nil, fmt.Errorf("fetch system prompt: %w", err)
	}

	// 2. Fetch agent's bound plugin version IDs from agent_version_plugin.
	boundPVIDs, err := f.fetchAgentPluginVersionIDs(ctx, agentVersionID)
	if err != nil {
		return nil, fmt.Errorf("fetch agent plugin bindings: %w", err)
	}

	// 3. Merge with extra plugin version IDs (from task_plugin), deduplicate.
	allPVIDs := dedup(append(boundPVIDs, extraPluginVersionIDs...))

	// 4. Fetch plugin contents.
	plugins, err := f.fetchPluginContents(ctx, allPVIDs)
	if err != nil {
		return nil, fmt.Errorf("fetch plugin contents: %w", err)
	}

	// 5. Fetch and decrypt env vars.
	envVars, err := f.fetchEnvVars(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("fetch env vars: %w", err)
	}

	return &application.BootstrapData{
		SystemPrompt: systemPrompt,
		Plugins:      plugins,
		EnvVars:      envVars,
	}, nil
}

// ─── DB query structs (local to this file, not shared) ───

type agentVersionRow struct {
	SystemPrompt string `xorm:"system_prompt"`
}

type agentVersionPluginRow struct {
	PluginVersionID string `xorm:"plugin_version_id"`
}

type pluginVersionRow struct {
	ID      string `xorm:"id"`
	Content string `xorm:"content"`
	// Joined from plugin table:
	Name string `xorm:"name"`
	Type int8   `xorm:"type"`
}

type envVarRow struct {
	KeyName        string `xorm:"key_name"`
	EncryptedValue string `xorm:"encrypted_value"`
}

func (f *bootstrapFetcher) fetchSystemPrompt(ctx context.Context, agentVersionID string) (string, error) {
	var row agentVersionRow
	has, err := f.db.Context(ctx).Table("agent_version").
		Where("id = ? AND deleted_at = 0", agentVersionID).
		Cols("system_prompt").
		Get(&row)
	if err != nil {
		return "", err
	}
	if !has {
		return "", fmt.Errorf("agent version %s not found", agentVersionID)
	}
	return row.SystemPrompt, nil
}

func (f *bootstrapFetcher) fetchAgentPluginVersionIDs(ctx context.Context, agentVersionID string) ([]string, error) {
	var rows []agentVersionPluginRow
	err := f.db.Context(ctx).Table("agent_version_plugin").
		Where("agent_version_id = ?", agentVersionID).
		Cols("plugin_version_id").
		Find(&rows)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.PluginVersionID
	}
	return ids, nil
}

func (f *bootstrapFetcher) fetchPluginContents(ctx context.Context, pvIDs []string) ([]application.PluginContent, error) {
	if len(pvIDs) == 0 {
		return nil, nil
	}

	typeNames := map[int8]string{0: "skill", 1: "hook", 2: "command", 3: "rule"}

	var rows []pluginVersionRow
	err := f.db.Context(ctx).
		SQL("SELECT pv.id, pv.content, p.name, p.type FROM plugin_version pv "+
			"JOIN plugin p ON p.id = pv.plugin_id "+
			"WHERE pv.id IN (?) AND pv.deleted_at = 0 AND p.deleted_at = 0", pvIDs).
		Find(&rows)
	if err != nil {
		// Fallback: xorm may not handle IN with raw SQL well. Use builder.
		return f.fetchPluginContentsFallback(ctx, pvIDs, typeNames)
	}

	plugins := make([]application.PluginContent, len(rows))
	for i, r := range rows {
		typeName := typeNames[r.Type]
		if typeName == "" {
			typeName = "skill"
		}
		plugins[i] = application.PluginContent{
			Name:    r.Name,
			Type:    typeName,
			Content: r.Content,
		}
	}
	return plugins, nil
}

func (f *bootstrapFetcher) fetchPluginContentsFallback(ctx context.Context, pvIDs []string, typeNames map[int8]string) ([]application.PluginContent, error) {
	type pvRow struct {
		ID       string `xorm:"id"`
		PluginID string `xorm:"plugin_id"`
		Content  string `xorm:"content"`
	}
	var pvRows []pvRow
	err := f.db.Context(ctx).Table("plugin_version").
		In("id", pvIDs).
		Where("deleted_at = 0").
		Cols("id", "plugin_id", "content").
		Find(&pvRows)
	if err != nil {
		return nil, err
	}

	pluginIDs := make([]string, len(pvRows))
	for i, r := range pvRows {
		pluginIDs[i] = r.PluginID
	}

	type pRow struct {
		ID   string `xorm:"id"`
		Name string `xorm:"name"`
		Type int8   `xorm:"type"`
	}
	var pRows []pRow
	err = f.db.Context(ctx).Table("plugin").
		In("id", pluginIDs).
		Where("deleted_at = 0").
		Cols("id", "name", "type").
		Find(&pRows)
	if err != nil {
		return nil, err
	}

	pluginMap := make(map[string]pRow, len(pRows))
	for _, r := range pRows {
		pluginMap[r.ID] = r
	}

	plugins := make([]application.PluginContent, 0, len(pvRows))
	for _, pv := range pvRows {
		p, ok := pluginMap[pv.PluginID]
		if !ok {
			continue
		}
		typeName := typeNames[p.Type]
		if typeName == "" {
			typeName = "skill"
		}
		plugins = append(plugins, application.PluginContent{
			Name:    p.Name,
			Type:    typeName,
			Content: pv.Content,
		})
	}
	return plugins, nil
}

func (f *bootstrapFetcher) fetchEnvVars(ctx context.Context, userID string) (map[string]string, error) {
	var rows []envVarRow
	err := f.db.Context(ctx).Table("env_variable").
		Where("user_id = ? AND deleted_at = 0", userID).
		Cols("key_name", "encrypted_value").
		Find(&rows)
	if err != nil {
		return nil, err
	}

	result := make(map[string]string, len(rows))
	for _, r := range rows {
		val, err := f.decrypt(r.EncryptedValue)
		if err != nil {
			return nil, fmt.Errorf("decrypt env var %s: %w", r.KeyName, err)
		}
		result[r.KeyName] = val
	}
	return result, nil
}

func (f *bootstrapFetcher) decrypt(encoded string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(f.encryptionKey)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

func dedup(ids []string) []string {
	seen := make(map[string]bool, len(ids))
	result := make([]string, 0, len(ids))
	for _, id := range ids {
		if id != "" && !seen[id] {
			seen[id] = true
			result = append(result, id)
		}
	}
	return result
}
```

- [ ] **Step 2: Implement the K8s orchestrator**

```go
// internal/task/infrastructure/orchestration/k8s.go
package orchestration

import (
	"context"
	"fmt"
	"time"

	"github.com/jacexh/fireman/internal/pkg/k8s"
	"github.com/jacexh/fireman/internal/task/application"
)

// Compile-time interface check.
var _ application.Orchestrator = (*k8sOrchestrator)(nil)

type k8sOrchestrator struct {
	podMgr *k8s.PodManager
	pvcMgr *k8s.PVCManager
	grpcPort int32
}

// NewK8sOrchestrator creates an orchestrator backed by Kubernetes.
func NewK8sOrchestrator(podMgr *k8s.PodManager, pvcMgr *k8s.PVCManager, grpcPort int32) application.Orchestrator {
	return &k8sOrchestrator{podMgr: podMgr, pvcMgr: pvcMgr, grpcPort: grpcPort}
}

func (o *k8sOrchestrator) Provision(ctx context.Context, taskID string, envVars map[string]string) (string, string, error) {
	// Create PVC.
	pvcName, err := o.pvcMgr.Create(ctx, taskID)
	if err != nil {
		return "", "", fmt.Errorf("create pvc: %w", err)
	}

	// Create Pod.
	podName, err := o.podMgr.Create(ctx, &k8s.PodSpec{
		TaskID:  taskID,
		PVCName: pvcName,
		EnvVars: envVars,
	})
	if err != nil {
		// Rollback PVC on pod failure.
		o.pvcMgr.Delete(ctx, taskID)
		return "", "", fmt.Errorf("create pod: %w", err)
	}

	// Wait for pod to be ready (2 minute timeout).
	if _, err := o.podMgr.WaitReady(ctx, podName, 2*time.Minute); err != nil {
		o.podMgr.Delete(ctx, taskID)
		o.pvcMgr.Delete(ctx, taskID)
		return "", "", fmt.Errorf("wait pod ready: %w", err)
	}

	return podName, pvcName, nil
}

func (o *k8sOrchestrator) Deprovision(ctx context.Context, taskID string) error {
	return o.podMgr.Delete(ctx, taskID)
}

func (o *k8sOrchestrator) Reprovision(ctx context.Context, taskID, volumeName string, envVars map[string]string) (string, error) {
	podName, err := o.podMgr.Create(ctx, &k8s.PodSpec{
		TaskID:  taskID,
		PVCName: volumeName,
		EnvVars: envVars,
	})
	if err != nil {
		return "", fmt.Errorf("create pod: %w", err)
	}

	if _, err := o.podMgr.WaitReady(ctx, podName, 2*time.Minute); err != nil {
		o.podMgr.Delete(ctx, taskID)
		return "", fmt.Errorf("wait pod ready: %w", err)
	}

	return podName, nil
}

func (o *k8sOrchestrator) Cleanup(ctx context.Context, taskID string) error {
	// Delete pod (ignore error — may not exist).
	o.podMgr.Delete(ctx, taskID)
	// Delete PVC.
	return o.pvcMgr.Delete(ctx, taskID)
}

func (o *k8sOrchestrator) GetRunnerAddr(ctx context.Context, podName string) (string, error) {
	ip, err := o.podMgr.GetIP(ctx, podName)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s:%d", ip, o.grpcPort), nil
}
```

- [ ] **Step 3: Implement the gRPC runner client**

```go
// internal/task/infrastructure/runnerclient/client.go
package runnerclient

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/jacexh/fireman/api/runnerpb"
)

// Client wraps a gRPC connection to a Runner pod.
type Client struct {
	conn   *grpc.ClientConn
	runner pb.RunnerServiceClient
}

// Dial connects to a Runner at the given address.
func Dial(ctx context.Context, addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("dial runner at %s: %w", addr, err)
	}
	return &Client{
		conn:   conn,
		runner: pb.NewRunnerServiceClient(conn),
	}, nil
}

// Session opens a bidirectional stream to the Runner.
func (c *Client) Session(ctx context.Context) (pb.RunnerService_SessionClient, error) {
	return c.runner.Session(ctx)
}

// Close closes the gRPC connection.
func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
```

- [ ] **Step 4: Verify build**

Run: `go build ./...`
Expected: Clean build.

- [ ] **Step 5: Commit**

```bash
git add internal/task/infrastructure/orchestration/ internal/task/infrastructure/runnerclient/
git commit -m "feat(task): K8s orchestrator, bootstrap data fetcher, and gRPC runner client"
```

---

### Task 8: WebSocket Handler

**Files:**
- Create: `internal/task/interfaces/ws/handler.go`
- Modify: `internal/task/interfaces/http/handler.go` (add WS route)

WebSocket handler upgrades HTTP connections and bridges bidirectional messages between the frontend (JSON over WS) and the Runner (gRPC stream). Also persists messages to the database.

- [ ] **Step 1: Add gorilla/websocket dependency**

Run:
```bash
go get github.com/gorilla/websocket
go mod tidy
```

- [ ] **Step 2: Implement WebSocket handler**

```go
// internal/task/interfaces/ws/handler.go
package ws

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/gorilla/websocket"

	pb "github.com/jacexh/fireman/api/runnerpb"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
	"github.com/jacexh/fireman/internal/task/application"
	"github.com/jacexh/fireman/internal/task/domain"
	"github.com/jacexh/fireman/internal/task/infrastructure/runnerclient"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true }, // TODO: restrict in production
}

// ─── WS message types ───

type wsIncoming struct {
	Type      string `json:"type"`
	Content   string `json:"content,omitempty"`
	RequestID string `json:"requestId,omitempty"`
	Allowed   bool   `json:"allowed,omitempty"`
}

type wsOutgoing struct {
	Type      string `json:"type"`
	Content   string `json:"content,omitempty"`
	Streaming bool   `json:"streaming,omitempty"`
	Tool      string `json:"tool,omitempty"`
	Input     string `json:"input,omitempty"`
	Output    string `json:"output,omitempty"`
	Status    string `json:"status,omitempty"`
	RequestID string `json:"requestId,omitempty"`
	Command   string `json:"command,omitempty"`
	Path      string `json:"path,omitempty"`
	Action    string `json:"action,omitempty"`
	Message   string `json:"message,omitempty"`
}

// Handler handles WebSocket connections for task sessions.
type Handler struct {
	app       *application.Application
	orch      application.Orchestrator
	bootstrap application.BootstrapFetcher
	msgRepo   domain.MessageRepository
}

// NewHandler creates a new WebSocket handler.
func NewHandler(
	app *application.Application,
	orch application.Orchestrator,
	bootstrap application.BootstrapFetcher,
	msgRepo domain.MessageRepository,
) *Handler {
	return &Handler{
		app:       app,
		orch:      orch,
		bootstrap: bootstrap,
		msgRepo:   msgRepo,
	}
}

// ServeWS handles the WebSocket upgrade and session lifecycle.
func (h *Handler) ServeWS(w http.ResponseWriter, r *http.Request) {
	userID := httpsrv.GetUserID(r.Context())
	taskID := r.PathValue("id")
	if taskID == "" {
		http.Error(w, "missing task id", http.StatusBadRequest)
		return
	}

	// Verify task ownership.
	taskDTO, err := h.app.Queries.GetTask.Handle(r.Context(), taskID, userID)
	if err != nil {
		http.Error(w, "task not found", http.StatusNotFound)
		return
	}

	// Task must be Running.
	if taskDTO.Status != int8(domain.StatusRunning) {
		http.Error(w, "task is not running", http.StatusConflict)
		return
	}

	// Get runner address.
	runnerAddr, err := h.orch.GetRunnerAddr(r.Context(), taskDTO.PodName)
	if err != nil {
		slog.Error("get runner addr", slog.Any("error", err))
		http.Error(w, "runner not available", http.StatusServiceUnavailable)
		return
	}

	// Upgrade to WebSocket.
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Error("ws upgrade", slog.Any("error", err))
		return
	}
	defer conn.Close()

	// Connect to Runner via gRPC.
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	client, err := runnerclient.Dial(ctx, runnerAddr)
	if err != nil {
		slog.Error("dial runner", slog.Any("error", err))
		sendWSError(conn, "Failed to connect to runner")
		return
	}
	defer client.Close()

	stream, err := client.Session(ctx)
	if err != nil {
		slog.Error("open session", slog.Any("error", err))
		sendWSError(conn, "Failed to open session")
		return
	}

	// Fetch bootstrap data and send StartSession.
	data, err := h.bootstrap.FetchBootstrapData(ctx, userID, taskDTO.AgentVersionID, taskDTO.PluginVersionIDs)
	if err != nil {
		slog.Error("fetch bootstrap", slog.Any("error", err))
		sendWSError(conn, "Failed to load session data")
		return
	}

	// Load conversation history.
	messages, err := h.app.Queries.ListMessages.Handle(ctx, taskID, userID)
	if err != nil {
		slog.Error("load messages", slog.Any("error", err))
	}

	history := make([]*pb.ConversationMessage, len(messages))
	for i, m := range messages {
		role := "user"
		switch domain.Role(m.Role) {
		case domain.RoleAssistant:
			role = "assistant"
		case domain.RoleSystem:
			role = "system"
		}
		history[i] = &pb.ConversationMessage{Role: role, Content: m.Content}
	}

	plugins := make([]*pb.PluginFile, len(data.Plugins))
	for i, p := range data.Plugins {
		plugins[i] = &pb.PluginFile{Name: p.Name, Type: p.Type, Content: p.Content}
	}

	err = stream.Send(&pb.SessionRequest{
		Payload: &pb.SessionRequest_Start{
			Start: &pb.StartSession{
				TaskId:              taskID,
				SystemPrompt:        data.SystemPrompt,
				ConversationHistory: history,
				Plugins:             plugins,
			},
		},
	})
	if err != nil {
		slog.Error("send start", slog.Any("error", err))
		sendWSError(conn, "Failed to start session")
		return
	}

	// Bridge: gRPC responses → WebSocket.
	go func() {
		for {
			resp, err := stream.Recv()
			if err == io.EOF {
				sendWSMessage(conn, wsOutgoing{Type: "task_status", Status: "ended"})
				cancel()
				return
			}
			if err != nil {
				slog.Error("recv from runner", slog.Any("error", err))
				cancel()
				return
			}

			out := grpcResponseToWS(resp)
			if out != nil {
				// Persist assistant messages.
				if out.Type == "assistant_text" && !out.Streaming {
					h.persistMessage(ctx, taskID, domain.RoleAssistant, out.Content)
				}
				sendWSMessage(conn, *out)
			}
		}
	}()

	// Bridge: WebSocket → gRPC requests.
	for {
		_, msgBytes, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				slog.Info("ws closed normally")
			} else {
				slog.Error("ws read", slog.Any("error", err))
			}
			cancel()
			return
		}

		var incoming wsIncoming
		if err := json.Unmarshal(msgBytes, &incoming); err != nil {
			slog.Warn("ws unmarshal", slog.Any("error", err))
			continue
		}

		req := wsToGRPCRequest(&incoming)
		if req != nil {
			// Persist user messages.
			if incoming.Type == "message" {
				h.persistMessage(ctx, taskID, domain.RoleUser, incoming.Content)
			}

			if err := stream.Send(req); err != nil {
				slog.Error("send to runner", slog.Any("error", err))
				cancel()
				return
			}
		}
	}
}

func (h *Handler) persistMessage(ctx context.Context, taskID string, role domain.Role, content string) {
	msg, err := domain.NewMessage(taskID, role, content, "")
	if err != nil {
		return
	}
	if err := h.msgRepo.Save(ctx, msg); err != nil {
		slog.Error("persist message", slog.Any("error", err))
	}
}

func grpcResponseToWS(resp *pb.SessionResponse) *wsOutgoing {
	switch p := resp.Payload.(type) {
	case *pb.SessionResponse_AssistantText:
		return &wsOutgoing{Type: "assistant_text", Content: p.AssistantText.Content, Streaming: p.AssistantText.Streaming}
	case *pb.SessionResponse_ToolUse:
		return &wsOutgoing{Type: "tool_use", Tool: p.ToolUse.Tool, Input: p.ToolUse.Input, Status: p.ToolUse.Status}
	case *pb.SessionResponse_ToolResult:
		return &wsOutgoing{Type: "tool_result", Tool: p.ToolResult.Tool, Output: p.ToolResult.Output, Status: p.ToolResult.Status}
	case *pb.SessionResponse_PermissionRequest:
		return &wsOutgoing{Type: "permission_request", RequestID: p.PermissionRequest.RequestId, Tool: p.PermissionRequest.Tool, Command: p.PermissionRequest.Command}
	case *pb.SessionResponse_FileChanged:
		return &wsOutgoing{Type: "file_changed", Path: p.FileChanged.Path, Action: p.FileChanged.Action}
	case *pb.SessionResponse_SessionStatus:
		return &wsOutgoing{Type: "task_status", Status: p.SessionStatus.Status, Message: p.SessionStatus.Message}
	default:
		return nil
	}
}

func wsToGRPCRequest(msg *wsIncoming) *pb.SessionRequest {
	switch msg.Type {
	case "message":
		return &pb.SessionRequest{
			Payload: &pb.SessionRequest_UserMessage{
				UserMessage: &pb.UserMessage{Content: msg.Content},
			},
		}
	case "permission_response":
		return &pb.SessionRequest{
			Payload: &pb.SessionRequest_PermissionResponse{
				PermissionResponse: &pb.PermissionResponse{
					RequestId: msg.RequestID,
					Allowed:   msg.Allowed,
				},
			},
		}
	case "interrupt":
		return &pb.SessionRequest{
			Payload: &pb.SessionRequest_Interrupt{
				Interrupt: &pb.Interrupt{},
			},
		}
	default:
		return nil
	}
}

func sendWSMessage(conn *websocket.Conn, msg wsOutgoing) {
	data, _ := json.Marshal(msg)
	conn.WriteMessage(websocket.TextMessage, data)
}

func sendWSError(conn *websocket.Conn, message string) {
	sendWSMessage(conn, wsOutgoing{Type: "task_status", Status: "error", Message: message})
}
```

- [ ] **Step 3: Wire WebSocket route into HTTP handler**

Add to `internal/task/interfaces/http/handler.go` — add the WS route in `Register()`:

In the `Register` method, add the WebSocket route. The WS handler is a separate struct, so the HTTP handler needs a reference. Update the `Handler` struct:

```go
// Add to Handler struct (at top of file):
type Handler struct {
	app   *application.Application
	wsHandler *ws.Handler  // nil-safe: only set when orchestrator is available
}

// Update NewHandler:
func NewHandler(app *application.Application, wsHandler *ws.Handler) *Handler {
	return &Handler{app: app, wsHandler: wsHandler}
}
```

Note: This requires importing `ws "github.com/jacexh/fireman/internal/task/interfaces/ws"`. Since this creates a circular concern (http handler referencing ws handler), an alternative approach is to register the WS route separately in the fx module. Let the WS handler register its own route:

**Better approach — add a `Register` method to the WS handler:**

```go
// In internal/task/interfaces/ws/handler.go, add:
func (h *Handler) Register(r chi.Router, auth func(http.Handler) http.Handler) {
	r.Route("/api/v1/tasks", func(r chi.Router) {
		r.Use(auth)
		r.Get("/{id}/ws", h.ServeWS)
	})
}
```

Add `"github.com/go-chi/chi/v5"` to the imports.

Update `ServeWS` to use chi.URLParam instead of r.PathValue:

```go
taskID := chi.URLParam(r, "id")
```

This way the WS handler registers its own route and the HTTP handler doesn't need to change.

- [ ] **Step 4: Verify build**

Run: `go build ./...`
Expected: Clean build.

- [ ] **Step 5: Commit**

```bash
git add internal/task/interfaces/ws/ go.mod go.sum
git commit -m "feat(task): WebSocket handler bridging frontend to Runner via gRPC"
```

---

### Task 9: Integration Wiring + Dockerfile

**Files:**
- Modify: `internal/task/task.go` (fx module — add orchestrator, fetcher, WS handler)
- Create: `build/runner/Dockerfile`

- [ ] **Step 1: Update fx module wiring**

Replace `internal/task/task.go`:

```go
package task

import (
	"go.uber.org/fx"
	"k8s.io/client-go/kubernetes"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
	"github.com/jacexh/fireman/internal/pkg/k8s"
	"github.com/jacexh/fireman/internal/task/application"
	"github.com/jacexh/fireman/internal/task/domain"
	"github.com/jacexh/fireman/internal/task/infrastructure/orchestration"
	"github.com/jacexh/fireman/internal/task/infrastructure/persistence"
	httpHandler "github.com/jacexh/fireman/internal/task/interfaces/http"
	wsHandler "github.com/jacexh/fireman/internal/task/interfaces/ws"
)

var Module = fx.Module(
	"domain.task",
	// Persistence
	fx.Provide(persistence.NewRepository),
	fx.Provide(persistence.NewMessageRepository),
	fx.Provide(persistence.NewQueryRepository),

	// K8s client
	fx.Provide(func(cfg *config.Config) (kubernetes.Interface, error) {
		return k8s.NewClientset(&cfg.Kubernetes)
	}),

	// K8s managers
	fx.Provide(func(client kubernetes.Interface, cfg *config.Config) *k8s.PodManager {
		return k8s.NewPodManager(client, cfg.Kubernetes.Namespace, cfg.Kubernetes.RunnerImage, cfg.Kubernetes.GRPCPort)
	}),
	fx.Provide(func(client kubernetes.Interface, cfg *config.Config) *k8s.PVCManager {
		return k8s.NewPVCManager(client, cfg.Kubernetes.Namespace, cfg.Kubernetes.StorageClass, cfg.Kubernetes.StorageSize)
	}),

	// Orchestrator + bootstrap fetcher
	fx.Provide(func(podMgr *k8s.PodManager, pvcMgr *k8s.PVCManager, cfg *config.Config) application.Orchestrator {
		return orchestration.NewK8sOrchestrator(podMgr, pvcMgr, cfg.Kubernetes.GRPCPort)
	}),
	fx.Provide(func(db *xorm.Engine, cfg *config.Config) application.BootstrapFetcher {
		return orchestration.NewBootstrapFetcher(db, cfg.Encryption.Key)
	}),

	// Application
	fx.Provide(func(
		repo domain.Repository,
		msgRepo domain.MessageRepository,
		qr application.QueryRepository,
		cfg *config.Config,
		orch application.Orchestrator,
		bootstrap application.BootstrapFetcher,
	) *application.Application {
		return application.NewApplication(repo, msgRepo, qr, cfg.Task.GetDefaultExpiry(), orch, bootstrap)
	}),

	// HTTP handler
	fx.Provide(httpHandler.NewHandler),
	fx.Invoke(func(h *httpHandler.Handler, srv *httpsrv.Server, cfg *config.Config) {
		h.Register(srv.Router, httpsrv.AuthRequired(&cfg.Auth))
	}),

	// WebSocket handler
	fx.Provide(func(
		app *application.Application,
		orch application.Orchestrator,
		bootstrap application.BootstrapFetcher,
		msgRepo domain.MessageRepository,
	) *wsHandler.Handler {
		return wsHandler.NewHandler(app, orch, bootstrap, msgRepo)
	}),
	fx.Invoke(func(h *wsHandler.Handler, srv *httpsrv.Server, cfg *config.Config) {
		h.Register(srv.Router, httpsrv.AuthRequired(&cfg.Auth))
	}),
)
```

Note: Add `"xorm.io/xorm"` to imports for the xorm.Engine reference.

- [ ] **Step 2: Create Runner Dockerfile**

```dockerfile
# build/runner/Dockerfile
FROM golang:1.25.5-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /runner ./cmd/runner/

FROM node:22-alpine

# Install Claude Code CLI
RUN npm install -g @anthropic-ai/claude-code

# Copy runner binary
COPY --from=builder /runner /usr/local/bin/runner

# Create workspace and plugins directories
RUN mkdir -p /workspace /plugins

EXPOSE 50051

ENTRYPOINT ["runner"]
```

- [ ] **Step 3: Add POST /tasks/:id/start endpoint**

Add to `internal/task/interfaces/http/handler.go` — in the `Register` method, add:

```go
r.Post("/{id}/start", h.startTask)
```

Add the handler method:

```go
func (h *Handler) startTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	err := h.app.Commands.StartTask.Handle(r.Context(), &application.CommandStartTask{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		mapTaskError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
```

- [ ] **Step 4: Verify full project build**

Run: `go build ./...`
Expected: Clean build of both `cmd/server/` and `cmd/runner/`.

- [ ] **Step 5: Run all tests**

Run: `go test ./... -v`
Expected: All tests PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/task/task.go build/runner/Dockerfile internal/task/interfaces/http/handler.go
git commit -m "feat(task): fx wiring for K8s orchestration, WS handler, start endpoint, and Runner Dockerfile"
```

---

## Summary of API Changes

### New Endpoints
| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/tasks/{id}/start` | Start a pending task (provisions K8s pod) |
| WS | `/api/v1/tasks/{id}/ws` | WebSocket for real-time task conversation |

### Updated Endpoints
| Method | Path | Change |
|--------|------|--------|
| POST | `/api/v1/tasks/{id}/resume` | Now provisions a new K8s pod |
| POST | `/api/v1/tasks/{id}/pause` | Now deprovisions the K8s pod |
| POST | `/api/v1/tasks/{id}/stop` | Now deprovisions the K8s pod |
| DELETE | `/api/v1/tasks/{id}` | Now cleans up pod + PVC |

### New Config
```yaml
kubernetes:
  in_cluster: false
  kubeconfig: ""
  namespace: "fireman"
  runner_image: "fireman/runner:latest"
  storage_class: "standard"
  storage_size: "10Gi"
  grpc_port: 50051
```

### New Dependencies
- `google.golang.org/grpc` — gRPC framework
- `google.golang.org/protobuf` — protobuf runtime
- `k8s.io/client-go` — Kubernetes client
- `k8s.io/api` + `k8s.io/apimachinery` — K8s API types
- `github.com/gorilla/websocket` — WebSocket support
