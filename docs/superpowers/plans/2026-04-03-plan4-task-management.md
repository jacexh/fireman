# Task Management Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking. Use **Sonnet** model for implementation subagents.

**Goal:** Implement Task bounded context — domain model with status state machine, message storage, persistence, and REST API. K8s pod orchestration is deferred to Plan 5; this plan covers data modeling, business rules, and HTTP interface.

**Architecture:** `internal/task` bounded context following the same DDD + Clean Architecture pattern as `internal/agent`. Task is the aggregate root with a status state machine (pending/running/paused/completed/expired). TaskPlugin is a junction table for extra plugin bindings. Message is a simple entity for conversation history. Cross-context references (agent_version_id, plugin_version_id) are stored as IDs without cross-import validation, consistent with the existing agent context pattern.

**Tech Stack:** Go 1.25.5, chi router, xorm ORM, fx DI, UUIDv7, oops error wrapping, mediator domain events.

---

## File Structure

```
internal/task/
├── domain/
│   ├── task.go              # Task aggregate root with status state machine
│   ├── message.go           # Message entity (append-only conversation record)
│   ├── valueobject.go       # Status enum, Role enum
│   ├── error.go             # Domain errors
│   ├── event.go             # EventTaskCreated
│   ├── repository.go        # Repository + MessageRepository interfaces
│   ├── task_test.go         # Domain unit tests
├── application/
│   ├── command.go           # Command structs
│   ├── query.go             # Query structs
│   ├── dto.go               # DTOs
│   ├── query_repository.go  # QueryRepository interface
│   ├── handler.go           # Command + query handlers
│   ├── application.go       # Application struct (wires handlers)
│   ├── handler_test.go      # Handler unit tests
├── infrastructure/
│   └── persistence/
│       ├── do.go            # Data objects (TaskDO, TaskPluginDO, MessageDO)
│       ├── converter.go     # Domain ↔ DO converters
│       ├── repository.go    # xorm Repository implementations
│       ├── query_repository.go # xorm QueryRepository implementation
├── interfaces/
│   └── http/
│       └── handler.go       # REST handlers
└── task.go                  # fx Module
```

```
internal/pkg/config/config.go  # Add TaskConfig
configs/default.yml             # Add task section
```

```
scripts/sql/
├── 008_create_task.sql
├── 009_create_task_plugin.sql
└── 010_create_message.sql
```

---

### Task 1: SQL Migrations

**Files:**
- Create: `scripts/sql/008_create_task.sql`
- Create: `scripts/sql/009_create_task_plugin.sql`
- Create: `scripts/sql/010_create_message.sql`

- [ ] **Step 1: Create task table**

Create `scripts/sql/008_create_task.sql`:

```sql
CREATE TABLE `task` (
  `id`               varchar(36)       NOT NULL                COMMENT 'Primary key, UUIDv7',
  `user_id`          varchar(36)       NOT NULL DEFAULT ''     COMMENT 'Owner user ID',
  `agent_version_id` varchar(36)       NOT NULL DEFAULT ''     COMMENT 'Agent version used for this task',
  `name`             varchar(200)      NOT NULL DEFAULT ''     COMMENT 'Task name',
  `status`           tinyint unsigned  NOT NULL DEFAULT '0'    COMMENT 'Status: 0=pending, 1=running, 2=paused, 3=completed, 4=expired',
  `pod_name`         varchar(255)      NOT NULL DEFAULT ''     COMMENT 'K8s Pod name (empty when no pod)',
  `volume_name`      varchar(255)      NOT NULL DEFAULT ''     COMMENT 'K8s PersistentVolume name',
  `expires_at`       bigint            NOT NULL DEFAULT '0'    COMMENT 'Task expiration timestamp (ms)',
  `version`          int unsigned      NOT NULL DEFAULT '0'    COMMENT 'Optimistic lock version',
  `created_at`       bigint            NOT NULL DEFAULT '0'    COMMENT 'Creation timestamp (ms)',
  `updated_at`       bigint            NOT NULL DEFAULT '0'    COMMENT 'Update timestamp (ms)',
  `deleted_at`       bigint            NOT NULL DEFAULT '0'    COMMENT 'Soft delete timestamp (ms), 0=active',
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Task instances';
```

- [ ] **Step 2: Create task_plugin junction table**

Create `scripts/sql/009_create_task_plugin.sql`:

```sql
CREATE TABLE `task_plugin` (
  `id`                varchar(36)  NOT NULL              COMMENT 'Primary key, UUIDv7',
  `task_id`           varchar(36)  NOT NULL DEFAULT ''   COMMENT 'Task ID',
  `plugin_version_id` varchar(36)  NOT NULL DEFAULT ''   COMMENT 'Plugin version ID',
  `created_at`        bigint       NOT NULL DEFAULT '0'  COMMENT 'Creation timestamp (ms)',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_task_plugin` (`task_id`, `plugin_version_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Extra plugins loaded per task';
```

- [ ] **Step 3: Create message table**

Create `scripts/sql/010_create_message.sql`:

```sql
CREATE TABLE `message` (
  `id`         varchar(36)       NOT NULL              COMMENT 'Primary key, UUIDv7',
  `task_id`    varchar(36)       NOT NULL DEFAULT ''   COMMENT 'Parent task ID',
  `role`       tinyint unsigned  NOT NULL DEFAULT '0'  COMMENT 'Role: 0=user, 1=assistant, 2=system',
  `content`    text              NOT NULL              COMMENT 'Message content',
  `metadata`   text              NOT NULL              COMMENT 'JSON metadata (tool calls, token usage, etc.)',
  `created_at` bigint            NOT NULL DEFAULT '0'  COMMENT 'Creation timestamp (ms)',
  PRIMARY KEY (`id`),
  KEY `idx_task_id` (`task_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Conversation messages per task';
```

- [ ] **Step 4: Commit**

```bash
git add scripts/sql/008_create_task.sql scripts/sql/009_create_task_plugin.sql scripts/sql/010_create_message.sql
git commit -m "feat(task): SQL migrations for task, task_plugin, and message tables"
```

---

### Task 2: Config — Add TaskConfig

**Files:**
- Modify: `internal/pkg/config/config.go`
- Modify: `configs/default.yml`

- [ ] **Step 1: Add TaskConfig to config.go**

Add the following to `internal/pkg/config/config.go`:

After the `EncryptionConfig` struct, add:

```go
type TaskConfig struct {
	DefaultExpiry string `yaml:"default_expiry"`
}

func (t TaskConfig) GetDefaultExpiry() time.Duration {
	d, err := time.ParseDuration(t.DefaultExpiry)
	if err != nil {
		return 7 * 24 * time.Hour // default: 7 days
	}
	return d
}
```

Add to the `Config` struct:

```go
type Config struct {
	Server     ServerConfig     `yaml:"server"`
	Database   DatabaseConfig   `yaml:"database"`
	Auth       AuthConfig       `yaml:"auth"`
	Encryption EncryptionConfig `yaml:"encryption"`
	Task       TaskConfig       `yaml:"task"`
}
```

- [ ] **Step 2: Add task section to default.yml**

Append to `configs/default.yml`:

```yaml
task:
  default_expiry: "168h"
```

- [ ] **Step 3: Verify build**

Run: `go build ./...`
Expected: SUCCESS

- [ ] **Step 4: Commit**

```bash
git add internal/pkg/config/config.go configs/default.yml
git commit -m "feat(config): add TaskConfig with default_expiry"
```

---

### Task 3: Domain Layer

**Files:**
- Create: `internal/task/domain/valueobject.go`
- Create: `internal/task/domain/error.go`
- Create: `internal/task/domain/event.go`
- Create: `internal/task/domain/repository.go`
- Create: `internal/task/domain/task.go`
- Create: `internal/task/domain/message.go`
- Create: `internal/task/domain/task_test.go`

- [ ] **Step 1: Write value objects**

Create `internal/task/domain/valueobject.go`:

```go
package domain

type Status int8

const (
	StatusPending   Status = 0
	StatusRunning   Status = 1
	StatusPaused    Status = 2
	StatusCompleted Status = 3
	StatusExpired   Status = 4
)

type Role int8

const (
	RoleUser      Role = 0
	RoleAssistant Role = 1
	RoleSystem    Role = 2
)
```

- [ ] **Step 2: Write domain errors**

Create `internal/task/domain/error.go`:

```go
package domain

import "errors"

var (
	ErrTaskNotFound            = errors.New("task not found")
	ErrNotOwner                = errors.New("not task owner")
	ErrEmptyName               = errors.New("task name cannot be empty")
	ErrEmptyAgentVersionID     = errors.New("agent version ID cannot be empty")
	ErrInvalidStatusTransition = errors.New("invalid status transition")
	ErrConcurrentModification  = errors.New("concurrent modification")
	ErrEmptyContent            = errors.New("message content cannot be empty")
)
```

- [ ] **Step 3: Write domain events**

Create `internal/task/domain/event.go`:

```go
package domain

import "github.com/go-jimu/components/mediator"

const EventKindTaskCreated mediator.EventKind = "task.created"

type EventTaskCreated struct {
	ID             string
	UserID         string
	AgentVersionID string
}

func (e EventTaskCreated) Kind() mediator.EventKind { return EventKindTaskCreated }
```

- [ ] **Step 4: Write repository interfaces**

Create `internal/task/domain/repository.go`:

```go
package domain

import "context"

type Repository interface {
	Get(ctx context.Context, id string) (*Task, error)
	Save(ctx context.Context, task *Task) error
	Delete(ctx context.Context, id string) error
}

type MessageRepository interface {
	Save(ctx context.Context, msg *Message) error
}
```

- [ ] **Step 5: Write Task aggregate root**

Create `internal/task/domain/task.go`:

```go
package domain

import (
	"time"

	"github.com/go-jimu/components/mediator"
	"github.com/google/uuid"
)

type Task struct {
	ID               string
	UserID           string
	AgentVersionID   string
	Name             string
	Status           Status
	PodName          string
	VolumeName       string
	PluginVersionIDs []string
	ExpiresAt        time.Time
	Events           mediator.EventCollection
	Version          int
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func NewTask(userID, agentVersionID, name string, pluginVersionIDs []string, expiresIn time.Duration) (*Task, error) {
	if name == "" {
		return nil, ErrEmptyName
	}
	if agentVersionID == "" {
		return nil, ErrEmptyAgentVersionID
	}
	now := time.Now()
	t := &Task{
		ID:               uuid.Must(uuid.NewV7()).String(),
		UserID:           userID,
		AgentVersionID:   agentVersionID,
		Name:             name,
		Status:           StatusPending,
		PluginVersionIDs: pluginVersionIDs,
		ExpiresAt:        now.Add(expiresIn),
		Events:           mediator.NewEventCollection(),
		Version:          0,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	t.Events.Add(EventTaskCreated{
		ID:             t.ID,
		UserID:         t.UserID,
		AgentVersionID: t.AgentVersionID,
	})
	return t, nil
}

func (t *Task) Start(podName, volumeName string) error {
	if t.Status != StatusPending {
		return ErrInvalidStatusTransition
	}
	t.Status = StatusRunning
	t.PodName = podName
	t.VolumeName = volumeName
	t.UpdatedAt = time.Now()
	return nil
}

func (t *Task) Pause() error {
	if t.Status != StatusRunning {
		return ErrInvalidStatusTransition
	}
	t.Status = StatusPaused
	t.PodName = ""
	t.UpdatedAt = time.Now()
	return nil
}

func (t *Task) Resume() error {
	if t.Status != StatusPaused {
		return ErrInvalidStatusTransition
	}
	t.Status = StatusRunning
	t.UpdatedAt = time.Now()
	return nil
}

func (t *Task) Stop() error {
	if t.Status != StatusRunning && t.Status != StatusPaused {
		return ErrInvalidStatusTransition
	}
	t.Status = StatusCompleted
	t.PodName = ""
	t.UpdatedAt = time.Now()
	return nil
}

func (t *Task) Expire() error {
	if t.Status == StatusCompleted || t.Status == StatusExpired {
		return ErrInvalidStatusTransition
	}
	t.Status = StatusExpired
	t.PodName = ""
	t.UpdatedAt = time.Now()
	return nil
}
```

- [ ] **Step 6: Write Message entity**

Create `internal/task/domain/message.go`:

```go
package domain

import (
	"time"

	"github.com/google/uuid"
)

type Message struct {
	ID        string
	TaskID    string
	Role      Role
	Content   string
	Metadata  string
	CreatedAt time.Time
}

func NewMessage(taskID string, role Role, content, metadata string) (*Message, error) {
	if content == "" {
		return nil, ErrEmptyContent
	}
	return &Message{
		ID:        uuid.Must(uuid.NewV7()).String(),
		TaskID:    taskID,
		Role:      role,
		Content:   content,
		Metadata:  metadata,
		CreatedAt: time.Now(),
	}, nil
}
```

- [ ] **Step 7: Write domain tests (failing)**

Create `internal/task/domain/task_test.go`:

```go
package domain_test

import (
	"testing"
	"time"

	"github.com/jacexh/fireman/internal/task/domain"
)

func TestNewTask_Success(t *testing.T) {
	task, err := domain.NewTask("user-1", "av-1", "my-task", []string{"pv-1"}, 7*24*time.Hour)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.ID == "" {
		t.Error("ID should be generated")
	}
	if task.UserID != "user-1" {
		t.Errorf("UserID = %q, want %q", task.UserID, "user-1")
	}
	if task.AgentVersionID != "av-1" {
		t.Errorf("AgentVersionID = %q, want %q", task.AgentVersionID, "av-1")
	}
	if task.Name != "my-task" {
		t.Errorf("Name = %q, want %q", task.Name, "my-task")
	}
	if task.Status != domain.StatusPending {
		t.Errorf("Status = %d, want StatusPending", task.Status)
	}
	if task.Version != 0 {
		t.Errorf("Version = %d, want 0 (new aggregate)", task.Version)
	}
	if task.ExpiresAt.IsZero() {
		t.Error("ExpiresAt should be set")
	}
	if len(task.PluginVersionIDs) != 1 {
		t.Errorf("PluginVersionIDs len = %d, want 1", len(task.PluginVersionIDs))
	}
}

func TestNewTask_EmptyName(t *testing.T) {
	_, err := domain.NewTask("user-1", "av-1", "", nil, time.Hour)
	if err != domain.ErrEmptyName {
		t.Errorf("err = %v, want ErrEmptyName", err)
	}
}

func TestNewTask_EmptyAgentVersionID(t *testing.T) {
	_, err := domain.NewTask("user-1", "", "name", nil, time.Hour)
	if err != domain.ErrEmptyAgentVersionID {
		t.Errorf("err = %v, want ErrEmptyAgentVersionID", err)
	}
}

func TestNewTask_NilPlugins(t *testing.T) {
	task, err := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.PluginVersionIDs != nil {
		t.Errorf("PluginVersionIDs should be nil, got %v", task.PluginVersionIDs)
	}
}

func TestTask_Start(t *testing.T) {
	task, _ := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	err := task.Start("pod-abc", "vol-xyz")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.Status != domain.StatusRunning {
		t.Errorf("Status = %d, want StatusRunning", task.Status)
	}
	if task.PodName != "pod-abc" {
		t.Errorf("PodName = %q, want %q", task.PodName, "pod-abc")
	}
	if task.VolumeName != "vol-xyz" {
		t.Errorf("VolumeName = %q, want %q", task.VolumeName, "vol-xyz")
	}
}

func TestTask_Start_InvalidFromRunning(t *testing.T) {
	task, _ := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	task.Start("pod", "vol")
	err := task.Start("pod2", "vol2")
	if err != domain.ErrInvalidStatusTransition {
		t.Errorf("err = %v, want ErrInvalidStatusTransition", err)
	}
}

func TestTask_Pause(t *testing.T) {
	task, _ := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	task.Start("pod", "vol")
	err := task.Pause()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.Status != domain.StatusPaused {
		t.Errorf("Status = %d, want StatusPaused", task.Status)
	}
	if task.PodName != "" {
		t.Errorf("PodName = %q, want empty (pod deleted)", task.PodName)
	}
}

func TestTask_Pause_InvalidFromPending(t *testing.T) {
	task, _ := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	err := task.Pause()
	if err != domain.ErrInvalidStatusTransition {
		t.Errorf("err = %v, want ErrInvalidStatusTransition", err)
	}
}

func TestTask_Resume(t *testing.T) {
	task, _ := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	task.Start("pod", "vol")
	task.Pause()
	err := task.Resume()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.Status != domain.StatusRunning {
		t.Errorf("Status = %d, want StatusRunning", task.Status)
	}
	if task.VolumeName != "vol" {
		t.Errorf("VolumeName = %q, want %q (preserved across pause/resume)", task.VolumeName, "vol")
	}
}

func TestTask_Resume_InvalidFromPending(t *testing.T) {
	task, _ := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	err := task.Resume()
	if err != domain.ErrInvalidStatusTransition {
		t.Errorf("err = %v, want ErrInvalidStatusTransition", err)
	}
}

func TestTask_Stop_FromRunning(t *testing.T) {
	task, _ := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	task.Start("pod", "vol")
	err := task.Stop()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.Status != domain.StatusCompleted {
		t.Errorf("Status = %d, want StatusCompleted", task.Status)
	}
	if task.PodName != "" {
		t.Errorf("PodName should be empty after stop")
	}
}

func TestTask_Stop_FromPaused(t *testing.T) {
	task, _ := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	task.Start("pod", "vol")
	task.Pause()
	err := task.Stop()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.Status != domain.StatusCompleted {
		t.Errorf("Status = %d, want StatusCompleted", task.Status)
	}
}

func TestTask_Stop_InvalidFromPending(t *testing.T) {
	task, _ := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	err := task.Stop()
	if err != domain.ErrInvalidStatusTransition {
		t.Errorf("err = %v, want ErrInvalidStatusTransition", err)
	}
}

func TestTask_Expire(t *testing.T) {
	task, _ := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	task.Start("pod", "vol")
	err := task.Expire()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.Status != domain.StatusExpired {
		t.Errorf("Status = %d, want StatusExpired", task.Status)
	}
}

func TestTask_Expire_InvalidFromCompleted(t *testing.T) {
	task, _ := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	task.Start("pod", "vol")
	task.Stop()
	err := task.Expire()
	if err != domain.ErrInvalidStatusTransition {
		t.Errorf("err = %v, want ErrInvalidStatusTransition", err)
	}
}

func TestNewMessage_Success(t *testing.T) {
	msg, err := domain.NewMessage("task-1", domain.RoleUser, "Hello", `{"tokens": 5}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if msg.ID == "" {
		t.Error("ID should be generated")
	}
	if msg.TaskID != "task-1" {
		t.Errorf("TaskID = %q, want %q", msg.TaskID, "task-1")
	}
	if msg.Role != domain.RoleUser {
		t.Errorf("Role = %d, want RoleUser", msg.Role)
	}
	if msg.Content != "Hello" {
		t.Errorf("Content = %q, want %q", msg.Content, "Hello")
	}
}

func TestNewMessage_EmptyContent(t *testing.T) {
	_, err := domain.NewMessage("task-1", domain.RoleUser, "", "")
	if err != domain.ErrEmptyContent {
		t.Errorf("err = %v, want ErrEmptyContent", err)
	}
}
```

- [ ] **Step 8: Run tests to verify they pass**

Run: `go test ./internal/task/domain/ -v`
Expected: All PASS

- [ ] **Step 9: Commit**

```bash
git add internal/task/domain/
git commit -m "feat(task): domain layer — aggregate root, message entity, state machine, tests"
```

---

### Task 4: Application Layer

**Files:**
- Create: `internal/task/application/command.go`
- Create: `internal/task/application/query.go`
- Create: `internal/task/application/dto.go`
- Create: `internal/task/application/query_repository.go`
- Create: `internal/task/application/handler.go`
- Create: `internal/task/application/application.go`
- Create: `internal/task/application/handler_test.go`

- [ ] **Step 1: Write command structs**

Create `internal/task/application/command.go`:

```go
package application

type CommandCreateTask struct {
	UserID           string
	AgentVersionID   string
	Name             string
	PluginVersionIDs []string
}

type CommandDeleteTask struct {
	ID     string
	UserID string
}

type CommandPauseTask struct {
	ID     string
	UserID string
}

type CommandResumeTask struct {
	ID     string
	UserID string
}

type CommandStopTask struct {
	ID     string
	UserID string
}
```

- [ ] **Step 2: Write query structs**

Create `internal/task/application/query.go`:

```go
package application

type QueryListTasks struct {
	UserID string
	Limit  int
	Cursor string
}
```

- [ ] **Step 3: Write DTOs**

Create `internal/task/application/dto.go`:

```go
package application

type TaskDTO struct {
	ID               string
	UserID           string
	AgentVersionID   string
	Name             string
	Status           int8
	PodName          string
	VolumeName       string
	PluginVersionIDs []string
	ExpiresAt        int64
	CreatedAt        int64
	UpdatedAt        int64
}

type TaskListItemDTO struct {
	ID             string
	UserID         string
	AgentVersionID string
	Name           string
	Status         int8
	ExpiresAt      int64
	CreatedAt      int64
	UpdatedAt      int64
}

type MessageDTO struct {
	ID        string
	TaskID    string
	Role      int8
	Content   string
	Metadata  string
	CreatedAt int64
}
```

- [ ] **Step 4: Write QueryRepository interface**

Create `internal/task/application/query_repository.go`:

```go
package application

import "context"

type QueryRepository interface {
	ListTasks(ctx context.Context, q *QueryListTasks) ([]*TaskListItemDTO, int64, error)
	GetTask(ctx context.Context, id, userID string) (*TaskDTO, error)
	ListMessages(ctx context.Context, taskID, userID string) ([]*MessageDTO, error)
}
```

- [ ] **Step 5: Write command and query handlers**

Create `internal/task/application/handler.go`:

```go
package application

import (
	"context"
	"time"

	"github.com/go-jimu/components/mediator"
	"github.com/samber/oops"

	"github.com/jacexh/fireman/internal/task/domain"
)

func timeToMilli(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}

// ─── Command Handlers ───

type CommandCreateTaskHandler struct {
	repo      domain.Repository
	expiresIn time.Duration
}

func (h *CommandCreateTaskHandler) Handle(ctx context.Context, cmd *CommandCreateTask) (*TaskDTO, error) {
	t, err := domain.NewTask(cmd.UserID, cmd.AgentVersionID, cmd.Name, cmd.PluginVersionIDs, h.expiresIn)
	if err != nil {
		return nil, err
	}
	if err = h.repo.Save(ctx, t); err != nil {
		return nil, oops.Wrap(err)
	}
	if m := mediator.Default(); m != nil {
		t.Events.Raise(m)
	}
	return &TaskDTO{
		ID:               t.ID,
		UserID:           t.UserID,
		AgentVersionID:   t.AgentVersionID,
		Name:             t.Name,
		Status:           int8(t.Status),
		PodName:          t.PodName,
		VolumeName:       t.VolumeName,
		PluginVersionIDs: t.PluginVersionIDs,
		ExpiresAt:        timeToMilli(t.ExpiresAt),
		CreatedAt:        timeToMilli(t.CreatedAt),
		UpdatedAt:        timeToMilli(t.UpdatedAt),
	}, nil
}

type CommandDeleteTaskHandler struct {
	repo domain.Repository
}

func (h *CommandDeleteTaskHandler) Handle(ctx context.Context, cmd *CommandDeleteTask) error {
	t, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if t.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	return h.repo.Delete(ctx, cmd.ID)
}

type CommandPauseTaskHandler struct {
	repo domain.Repository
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
	return nil
}

type CommandResumeTaskHandler struct {
	repo domain.Repository
}

func (h *CommandResumeTaskHandler) Handle(ctx context.Context, cmd *CommandResumeTask) error {
	t, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if t.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	if err = t.Resume(); err != nil {
		return err
	}
	if err = h.repo.Save(ctx, t); err != nil {
		return oops.Wrap(err)
	}
	return nil
}

type CommandStopTaskHandler struct {
	repo domain.Repository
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
	return nil
}

// ─── Query Handlers ───

type QueryListTasksHandler struct {
	qr QueryRepository
}

func (h *QueryListTasksHandler) Handle(ctx context.Context, q *QueryListTasks) ([]*TaskListItemDTO, int64, error) {
	return h.qr.ListTasks(ctx, q)
}

type QueryGetTaskHandler struct {
	qr QueryRepository
}

func (h *QueryGetTaskHandler) Handle(ctx context.Context, id, userID string) (*TaskDTO, error) {
	return h.qr.GetTask(ctx, id, userID)
}

type QueryListMessagesHandler struct {
	qr QueryRepository
}

func (h *QueryListMessagesHandler) Handle(ctx context.Context, taskID, userID string) ([]*MessageDTO, error) {
	return h.qr.ListMessages(ctx, taskID, userID)
}
```

- [ ] **Step 6: Write Application struct**

Create `internal/task/application/application.go`:

```go
package application

import (
	"time"

	"github.com/jacexh/fireman/internal/task/domain"
)

type Commands struct {
	CreateTask *CommandCreateTaskHandler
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
) *Application {
	return &Application{
		Commands: Commands{
			CreateTask: &CommandCreateTaskHandler{repo: repo, expiresIn: defaultExpiry},
			DeleteTask: &CommandDeleteTaskHandler{repo: repo},
			PauseTask:  &CommandPauseTaskHandler{repo: repo},
			ResumeTask: &CommandResumeTaskHandler{repo: repo},
			StopTask:   &CommandStopTaskHandler{repo: repo},
		},
		Queries: Queries{
			ListTasks:    &QueryListTasksHandler{qr: qr},
			GetTask:      &QueryGetTaskHandler{qr: qr},
			ListMessages: &QueryListMessagesHandler{qr: qr},
		},
	}
}
```

- [ ] **Step 7: Write handler tests (failing then passing)**

Create `internal/task/application/handler_test.go`:

```go
package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jacexh/fireman/internal/task/application"
	"github.com/jacexh/fireman/internal/task/domain"
)

type mockTaskRepo struct {
	task    *domain.Task
	saveErr error
	getErr  error
	delErr  error
}

func (m *mockTaskRepo) Get(_ context.Context, id string) (*domain.Task, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	if m.task != nil && m.task.ID == id {
		return m.task, nil
	}
	return nil, domain.ErrTaskNotFound
}

func (m *mockTaskRepo) Save(_ context.Context, t *domain.Task) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	m.task = t
	return nil
}

func (m *mockTaskRepo) Delete(_ context.Context, _ string) error {
	return m.delErr
}

type mockMsgRepo struct{}

func (m *mockMsgRepo) Save(_ context.Context, _ *domain.Message) error {
	return nil
}

type mockQueryRepo struct{}

func (m *mockQueryRepo) ListTasks(_ context.Context, _ *application.QueryListTasks) ([]*application.TaskListItemDTO, int64, error) {
	return nil, 0, nil
}

func (m *mockQueryRepo) GetTask(_ context.Context, _, _ string) (*application.TaskDTO, error) {
	return nil, nil
}

func (m *mockQueryRepo) ListMessages(_ context.Context, _, _ string) ([]*application.MessageDTO, error) {
	return nil, nil
}

func makeApp(repo *mockTaskRepo) *application.Application {
	return application.NewApplication(repo, &mockMsgRepo{}, &mockQueryRepo{}, 7*24*time.Hour)
}

func TestCreateTask_Success(t *testing.T) {
	app := makeApp(&mockTaskRepo{})
	result, err := app.Commands.CreateTask.Handle(context.Background(), &application.CommandCreateTask{
		UserID:           "user-1",
		AgentVersionID:   "av-1",
		Name:             "my-task",
		PluginVersionIDs: []string{"pv-1"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ID == "" {
		t.Error("expected non-empty task ID")
	}
	if result.Status != int8(domain.StatusPending) {
		t.Errorf("Status = %d, want StatusPending", result.Status)
	}
}

func TestCreateTask_EmptyName(t *testing.T) {
	app := makeApp(&mockTaskRepo{})
	_, err := app.Commands.CreateTask.Handle(context.Background(), &application.CommandCreateTask{
		UserID:         "user-1",
		AgentVersionID: "av-1",
		Name:           "",
	})
	if !errors.Is(err, domain.ErrEmptyName) {
		t.Errorf("err = %v, want ErrEmptyName", err)
	}
}

func TestDeleteTask_Success(t *testing.T) {
	existing, _ := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	existing.Version = 1
	app := makeApp(&mockTaskRepo{task: existing})

	err := app.Commands.DeleteTask.Handle(context.Background(), &application.CommandDeleteTask{
		ID:     existing.ID,
		UserID: "user-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDeleteTask_NotOwner(t *testing.T) {
	existing, _ := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	existing.Version = 1
	app := makeApp(&mockTaskRepo{task: existing})

	err := app.Commands.DeleteTask.Handle(context.Background(), &application.CommandDeleteTask{
		ID:     existing.ID,
		UserID: "other-user",
	})
	if !errors.Is(err, domain.ErrNotOwner) {
		t.Errorf("err = %v, want ErrNotOwner", err)
	}
}

func TestPauseTask_Success(t *testing.T) {
	existing, _ := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	existing.Version = 1
	existing.Start("pod-1", "vol-1")
	repo := &mockTaskRepo{task: existing}
	app := makeApp(repo)

	err := app.Commands.PauseTask.Handle(context.Background(), &application.CommandPauseTask{
		ID:     existing.ID,
		UserID: "user-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.task.Status != domain.StatusPaused {
		t.Errorf("Status = %d, want StatusPaused", repo.task.Status)
	}
}

func TestPauseTask_InvalidTransition(t *testing.T) {
	existing, _ := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	existing.Version = 1
	app := makeApp(&mockTaskRepo{task: existing})

	err := app.Commands.PauseTask.Handle(context.Background(), &application.CommandPauseTask{
		ID:     existing.ID,
		UserID: "user-1",
	})
	if !errors.Is(err, domain.ErrInvalidStatusTransition) {
		t.Errorf("err = %v, want ErrInvalidStatusTransition", err)
	}
}

func TestResumeTask_Success(t *testing.T) {
	existing, _ := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	existing.Version = 1
	existing.Start("pod-1", "vol-1")
	existing.Pause()
	repo := &mockTaskRepo{task: existing}
	app := makeApp(repo)

	err := app.Commands.ResumeTask.Handle(context.Background(), &application.CommandResumeTask{
		ID:     existing.ID,
		UserID: "user-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.task.Status != domain.StatusRunning {
		t.Errorf("Status = %d, want StatusRunning", repo.task.Status)
	}
}

func TestStopTask_FromRunning(t *testing.T) {
	existing, _ := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	existing.Version = 1
	existing.Start("pod-1", "vol-1")
	repo := &mockTaskRepo{task: existing}
	app := makeApp(repo)

	err := app.Commands.StopTask.Handle(context.Background(), &application.CommandStopTask{
		ID:     existing.ID,
		UserID: "user-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.task.Status != domain.StatusCompleted {
		t.Errorf("Status = %d, want StatusCompleted", repo.task.Status)
	}
}

func TestStopTask_FromPaused(t *testing.T) {
	existing, _ := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	existing.Version = 1
	existing.Start("pod-1", "vol-1")
	existing.Pause()
	repo := &mockTaskRepo{task: existing}
	app := makeApp(repo)

	err := app.Commands.StopTask.Handle(context.Background(), &application.CommandStopTask{
		ID:     existing.ID,
		UserID: "user-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.task.Status != domain.StatusCompleted {
		t.Errorf("Status = %d, want StatusCompleted", repo.task.Status)
	}
}

func TestStopTask_NotOwner(t *testing.T) {
	existing, _ := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	existing.Version = 1
	existing.Start("pod-1", "vol-1")
	app := makeApp(&mockTaskRepo{task: existing})

	err := app.Commands.StopTask.Handle(context.Background(), &application.CommandStopTask{
		ID:     existing.ID,
		UserID: "other-user",
	})
	if !errors.Is(err, domain.ErrNotOwner) {
		t.Errorf("err = %v, want ErrNotOwner", err)
	}
}
```

- [ ] **Step 8: Run tests to verify they pass**

Run: `go test ./internal/task/application/ -v`
Expected: All PASS

- [ ] **Step 9: Commit**

```bash
git add internal/task/application/
git commit -m "feat(task): application layer — commands, queries, handlers, DTOs, tests"
```

---

### Task 5: Infrastructure — Persistence

**Files:**
- Create: `internal/task/infrastructure/persistence/do.go`
- Create: `internal/task/infrastructure/persistence/converter.go`
- Create: `internal/task/infrastructure/persistence/repository.go`
- Create: `internal/task/infrastructure/persistence/query_repository.go`

- [ ] **Step 1: Write data objects**

Create `internal/task/infrastructure/persistence/do.go`:

```go
package persistence

import "github.com/jacexh/fireman/internal/pkg/database"

type TaskDO struct {
	ID             string             `xorm:"id pk"`
	UserID         string             `xorm:"user_id"`
	AgentVersionID string             `xorm:"agent_version_id"`
	Name           string             `xorm:"name"`
	Status         int8               `xorm:"status"`
	PodName        string             `xorm:"pod_name"`
	VolumeName     string             `xorm:"volume_name"`
	ExpiresAt      database.Timestamp `xorm:"expires_at"`
	Version        int                `xorm:"version"`
	CreatedAt      database.Timestamp `xorm:"created_at"`
	UpdatedAt      database.Timestamp `xorm:"updated_at"`
	DeletedAt      database.Timestamp `xorm:"deleted_at"`
}

func (TaskDO) TableName() string { return "task" }

type TaskPluginDO struct {
	ID              string             `xorm:"id pk"`
	TaskID          string             `xorm:"task_id"`
	PluginVersionID string             `xorm:"plugin_version_id"`
	CreatedAt       database.Timestamp `xorm:"created_at"`
}

func (TaskPluginDO) TableName() string { return "task_plugin" }

type MessageDO struct {
	ID        string             `xorm:"id pk"`
	TaskID    string             `xorm:"task_id"`
	Role      int8               `xorm:"role"`
	Content   string             `xorm:"content"`
	Metadata  string             `xorm:"metadata"`
	CreatedAt database.Timestamp `xorm:"created_at"`
}

func (MessageDO) TableName() string { return "message" }
```

- [ ] **Step 2: Write converters**

Create `internal/task/infrastructure/persistence/converter.go`:

```go
package persistence

import (
	"github.com/go-jimu/components/mediator"

	"github.com/jacexh/fireman/internal/pkg/database"
	"github.com/jacexh/fireman/internal/task/domain"
)

func toTaskEntity(do *TaskDO, pluginVersionIDs []string) *domain.Task {
	return &domain.Task{
		ID:               do.ID,
		UserID:           do.UserID,
		AgentVersionID:   do.AgentVersionID,
		Name:             do.Name,
		Status:           domain.Status(do.Status),
		PodName:          do.PodName,
		VolumeName:       do.VolumeName,
		PluginVersionIDs: pluginVersionIDs,
		ExpiresAt:        do.ExpiresAt.ToTime(),
		Events:           mediator.NewEventCollection(),
		Version:          do.Version,
		CreatedAt:        do.CreatedAt.ToTime(),
		UpdatedAt:        do.UpdatedAt.ToTime(),
	}
}

func toTaskDO(t *domain.Task) *TaskDO {
	return &TaskDO{
		ID:             t.ID,
		UserID:         t.UserID,
		AgentVersionID: t.AgentVersionID,
		Name:           t.Name,
		Status:         int8(t.Status),
		PodName:        t.PodName,
		VolumeName:     t.VolumeName,
		ExpiresAt:      database.NewTimestamp(t.ExpiresAt),
		Version:        t.Version,
		CreatedAt:      database.NewTimestamp(t.CreatedAt),
		UpdatedAt:      database.NewTimestamp(t.UpdatedAt),
	}
}

func toMessageDO(m *domain.Message) *MessageDO {
	return &MessageDO{
		ID:        m.ID,
		TaskID:    m.TaskID,
		Role:      int8(m.Role),
		Content:   m.Content,
		Metadata:  m.Metadata,
		CreatedAt: database.NewTimestamp(m.CreatedAt),
	}
}
```

- [ ] **Step 3: Write repository implementations**

Create `internal/task/infrastructure/persistence/repository.go`:

```go
package persistence

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/pkg/database"
	"github.com/jacexh/fireman/internal/task/domain"
)

var _ domain.Repository = (*taskRepository)(nil)
var _ domain.MessageRepository = (*messageRepository)(nil)

type taskRepository struct {
	db *xorm.Engine
}

func NewRepository(db *xorm.Engine) domain.Repository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Get(ctx context.Context, id string) (*domain.Task, error) {
	var do TaskDO
	has, err := r.db.Context(ctx).Where("id = ? AND deleted_at = 0", id).Get(&do)
	if err != nil {
		return nil, oops.With("task_id", id).Wrap(err)
	}
	if !has {
		return nil, domain.ErrTaskNotFound
	}

	// Load plugin bindings
	var bindings []TaskPluginDO
	if err = r.db.Context(ctx).Where("task_id = ?", id).Find(&bindings); err != nil {
		return nil, oops.With("task_id", id).Wrap(err)
	}
	pvIDs := make([]string, len(bindings))
	for i, b := range bindings {
		pvIDs[i] = b.PluginVersionID
	}

	return toTaskEntity(&do, pvIDs), nil
}

func (r *taskRepository) Save(ctx context.Context, t *domain.Task) error {
	do := toTaskDO(t)
	if t.Version == 0 {
		_, err := r.db.Context(ctx).Insert(do)
		if err != nil {
			return oops.Wrap(err)
		}
		// Insert junction rows for plugin bindings
		for _, pvID := range t.PluginVersionIDs {
			jdo := &TaskPluginDO{
				ID:              uuid.Must(uuid.NewV7()).String(),
				TaskID:          t.ID,
				PluginVersionID: pvID,
				CreatedAt:       database.NewTimestamp(t.CreatedAt),
			}
			if _, err = r.db.Context(ctx).Insert(jdo); err != nil {
				return oops.Wrap(err)
			}
		}
		return nil
	}
	affected, err := r.db.Context(ctx).
		Where("id = ? AND deleted_at = 0", t.ID).
		AllCols().
		Update(do)
	if err != nil {
		return oops.With("task_id", t.ID).Wrap(err)
	}
	if affected == 0 {
		return domain.ErrConcurrentModification
	}
	return nil
}

func (r *taskRepository) Delete(ctx context.Context, id string) error {
	now := database.NewTimestamp(time.Now())
	affected, err := r.db.Context(ctx).
		NoVersionCheck().
		Where("id = ? AND deleted_at = 0", id).
		Cols("deleted_at", "updated_at").
		Update(&TaskDO{DeletedAt: now, UpdatedAt: now})
	if err != nil {
		return oops.With("task_id", id).Wrap(err)
	}
	if affected == 0 {
		return domain.ErrTaskNotFound
	}
	return nil
}

type messageRepository struct {
	db *xorm.Engine
}

func NewMessageRepository(db *xorm.Engine) domain.MessageRepository {
	return &messageRepository{db: db}
}

func (r *messageRepository) Save(ctx context.Context, msg *domain.Message) error {
	do := toMessageDO(msg)
	_, err := r.db.Context(ctx).Insert(do)
	return oops.Wrap(err)
}
```

- [ ] **Step 4: Write query repository**

Create `internal/task/infrastructure/persistence/query_repository.go`:

```go
package persistence

import (
	"context"

	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/task/application"
	"github.com/jacexh/fireman/internal/task/domain"
)

var _ application.QueryRepository = (*taskQueryRepository)(nil)

type taskQueryRepository struct {
	db *xorm.Engine
}

func NewQueryRepository(db *xorm.Engine) application.QueryRepository {
	return &taskQueryRepository{db: db}
}

func (r *taskQueryRepository) ListTasks(ctx context.Context, q *application.QueryListTasks) ([]*application.TaskListItemDTO, int64, error) {
	limit := q.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	session := r.db.Context(ctx).
		Where("user_id = ? AND deleted_at = 0", q.UserID).
		OrderBy("id ASC").
		Limit(limit)

	if q.Cursor != "" {
		session = session.And("id > ?", q.Cursor)
	}

	var rows []TaskDO
	if err := session.Find(&rows); err != nil {
		return nil, 0, oops.Wrap(err)
	}

	total, err := r.db.Context(ctx).
		Where("user_id = ? AND deleted_at = 0", q.UserID).
		Count(&TaskDO{})
	if err != nil {
		return nil, 0, oops.Wrap(err)
	}

	dtos := make([]*application.TaskListItemDTO, len(rows))
	for i, row := range rows {
		dtos[i] = &application.TaskListItemDTO{
			ID:             row.ID,
			UserID:         row.UserID,
			AgentVersionID: row.AgentVersionID,
			Name:           row.Name,
			Status:         row.Status,
			ExpiresAt:      int64(row.ExpiresAt),
			CreatedAt:      int64(row.CreatedAt),
			UpdatedAt:      int64(row.UpdatedAt),
		}
	}
	return dtos, total, nil
}

func (r *taskQueryRepository) GetTask(ctx context.Context, id, userID string) (*application.TaskDTO, error) {
	var do TaskDO
	has, err := r.db.Context(ctx).
		Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
		Get(&do)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if !has {
		return nil, domain.ErrTaskNotFound
	}

	// Load plugin bindings
	var bindings []TaskPluginDO
	if err = r.db.Context(ctx).Where("task_id = ?", id).Find(&bindings); err != nil {
		return nil, oops.Wrap(err)
	}
	pvIDs := make([]string, len(bindings))
	for i, b := range bindings {
		pvIDs[i] = b.PluginVersionID
	}

	return &application.TaskDTO{
		ID:               do.ID,
		UserID:           do.UserID,
		AgentVersionID:   do.AgentVersionID,
		Name:             do.Name,
		Status:           do.Status,
		PodName:          do.PodName,
		VolumeName:       do.VolumeName,
		PluginVersionIDs: pvIDs,
		ExpiresAt:        int64(do.ExpiresAt),
		CreatedAt:        int64(do.CreatedAt),
		UpdatedAt:        int64(do.UpdatedAt),
	}, nil
}

func (r *taskQueryRepository) ListMessages(ctx context.Context, taskID, userID string) ([]*application.MessageDTO, error) {
	// Verify task ownership
	var t TaskDO
	has, err := r.db.Context(ctx).
		Where("id = ? AND user_id = ? AND deleted_at = 0", taskID, userID).
		Get(&t)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if !has {
		return nil, domain.ErrTaskNotFound
	}

	// Fetch messages
	var rows []MessageDO
	if err = r.db.Context(ctx).
		Where("task_id = ?", taskID).
		OrderBy("created_at ASC").
		Find(&rows); err != nil {
		return nil, oops.Wrap(err)
	}

	dtos := make([]*application.MessageDTO, len(rows))
	for i, row := range rows {
		dtos[i] = &application.MessageDTO{
			ID:        row.ID,
			TaskID:    row.TaskID,
			Role:      row.Role,
			Content:   row.Content,
			Metadata:  row.Metadata,
			CreatedAt: int64(row.CreatedAt),
		}
	}
	return dtos, nil
}
```

- [ ] **Step 5: Verify build**

Run: `go build ./...`
Expected: SUCCESS

- [ ] **Step 6: Commit**

```bash
git add internal/task/infrastructure/
git commit -m "feat(task): infrastructure layer — xorm repositories and query repository"
```

---

### Task 6: HTTP Interface

**Files:**
- Create: `internal/task/interfaces/http/handler.go`

- [ ] **Step 1: Write HTTP handler**

Create `internal/task/interfaces/http/handler.go`:

```go
package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/jacexh/fireman/internal/pkg/httpsrv"
	"github.com/jacexh/fireman/internal/task/application"
	"github.com/jacexh/fireman/internal/task/domain"
)

type Handler struct {
	app *application.Application
}

func NewHandler(app *application.Application) *Handler {
	return &Handler{app: app}
}

func (h *Handler) Register(r chi.Router, auth func(http.Handler) http.Handler) {
	r.Route("/api/v1/tasks", func(r chi.Router) {
		r.Use(auth)
		r.Get("/", h.listTasks)
		r.Post("/", h.createTask)
		r.Get("/{id}", h.getTask)
		r.Delete("/{id}", h.deleteTask)
		r.Post("/{id}/pause", h.pauseTask)
		r.Post("/{id}/resume", h.resumeTask)
		r.Post("/{id}/stop", h.stopTask)
		r.Get("/{id}/messages", h.listMessages)
	})
}

// ─── Request types ───

type createTaskRequest struct {
	AgentVersionID   string   `json:"agentVersionId"`
	Name             string   `json:"name"`
	PluginVersionIDs []string `json:"pluginVersionIds"`
}

// ─── Response types ───

type taskResponse struct {
	ID               string   `json:"id"`
	UserID           string   `json:"userId"`
	AgentVersionID   string   `json:"agentVersionId"`
	Name             string   `json:"name"`
	Status           int8     `json:"status"`
	PodName          string   `json:"podName"`
	VolumeName       string   `json:"volumeName"`
	PluginVersionIDs []string `json:"pluginVersionIds"`
	ExpiresAt        int64    `json:"expiresAt"`
	CreatedAt        int64    `json:"createdAt"`
	UpdatedAt        int64    `json:"updatedAt"`
}

type taskListItemResponse struct {
	ID             string `json:"id"`
	UserID         string `json:"userId"`
	AgentVersionID string `json:"agentVersionId"`
	Name           string `json:"name"`
	Status         int8   `json:"status"`
	ExpiresAt      int64  `json:"expiresAt"`
	CreatedAt      int64  `json:"createdAt"`
	UpdatedAt      int64  `json:"updatedAt"`
}

type messageResponse struct {
	ID        string `json:"id"`
	TaskID    string `json:"taskId"`
	Role      int8   `json:"role"`
	Content   string `json:"content"`
	Metadata  string `json:"metadata"`
	CreatedAt int64  `json:"createdAt"`
}

// ─── Handlers ───

func (h *Handler) listTasks(w http.ResponseWriter, r *http.Request) {
	userID := httpsrv.GetUserID(r.Context())

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	cursor := r.URL.Query().Get("cursor")

	items, _, err := h.app.Queries.ListTasks.Handle(r.Context(), &application.QueryListTasks{
		UserID: userID,
		Limit:  limit,
		Cursor: cursor,
	})
	if err != nil {
		httpsrv.JSONError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
		return
	}

	resp := make([]taskListItemResponse, len(items))
	for i, item := range items {
		resp[i] = toTaskListItemResponse(item)
	}

	var paginationCursor string
	hasMore := false
	if len(items) > 0 {
		paginationCursor = items[len(items)-1].ID
		hasMore = len(items) == limit
	}

	httpsrv.JSONList(w, r, resp, &httpsrv.Pagination{
		Cursor:  paginationCursor,
		HasMore: hasMore,
	})
}

func (h *Handler) createTask(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	userID := httpsrv.GetUserID(r.Context())
	dto, err := h.app.Commands.CreateTask.Handle(r.Context(), &application.CommandCreateTask{
		UserID:           userID,
		AgentVersionID:   req.AgentVersionID,
		Name:             req.Name,
		PluginVersionIDs: req.PluginVersionIDs,
	})
	if err != nil {
		mapTaskError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusCreated, toTaskResponse(dto))
}

func (h *Handler) getTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	dto, err := h.app.Queries.GetTask.Handle(r.Context(), id, userID)
	if err != nil {
		mapTaskError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusOK, toTaskResponse(dto))
}

func (h *Handler) deleteTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	err := h.app.Commands.DeleteTask.Handle(r.Context(), &application.CommandDeleteTask{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		mapTaskError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) pauseTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	err := h.app.Commands.PauseTask.Handle(r.Context(), &application.CommandPauseTask{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		mapTaskError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) resumeTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	err := h.app.Commands.ResumeTask.Handle(r.Context(), &application.CommandResumeTask{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		mapTaskError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) stopTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	err := h.app.Commands.StopTask.Handle(r.Context(), &application.CommandStopTask{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		mapTaskError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listMessages(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	dtos, err := h.app.Queries.ListMessages.Handle(r.Context(), id, userID)
	if err != nil {
		mapTaskError(w, r, err)
		return
	}

	resp := make([]messageResponse, len(dtos))
	for i, dto := range dtos {
		resp[i] = toMessageResponse(dto)
	}

	httpsrv.JSON(w, r, http.StatusOK, resp)
}

// ─── Error mapping ───

func mapTaskError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrTaskNotFound):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrNotOwner):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", "task not found")
	case errors.Is(err, domain.ErrEmptyName):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	case errors.Is(err, domain.ErrEmptyAgentVersionID):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	case errors.Is(err, domain.ErrInvalidStatusTransition):
		httpsrv.JSONError(w, r, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, domain.ErrConcurrentModification):
		httpsrv.JSONError(w, r, http.StatusConflict, "CONFLICT", err.Error())
	default:
		httpsrv.JSONError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}
}

// ─── DTO conversion helpers ───

func toTaskResponse(dto *application.TaskDTO) taskResponse {
	return taskResponse{
		ID:               dto.ID,
		UserID:           dto.UserID,
		AgentVersionID:   dto.AgentVersionID,
		Name:             dto.Name,
		Status:           dto.Status,
		PodName:          dto.PodName,
		VolumeName:       dto.VolumeName,
		PluginVersionIDs: dto.PluginVersionIDs,
		ExpiresAt:        dto.ExpiresAt,
		CreatedAt:        dto.CreatedAt,
		UpdatedAt:        dto.UpdatedAt,
	}
}

func toTaskListItemResponse(dto *application.TaskListItemDTO) taskListItemResponse {
	return taskListItemResponse{
		ID:             dto.ID,
		UserID:         dto.UserID,
		AgentVersionID: dto.AgentVersionID,
		Name:           dto.Name,
		Status:         dto.Status,
		ExpiresAt:      dto.ExpiresAt,
		CreatedAt:      dto.CreatedAt,
		UpdatedAt:      dto.UpdatedAt,
	}
}

func toMessageResponse(dto *application.MessageDTO) messageResponse {
	return messageResponse{
		ID:        dto.ID,
		TaskID:    dto.TaskID,
		Role:      dto.Role,
		Content:   dto.Content,
		Metadata:  dto.Metadata,
		CreatedAt: dto.CreatedAt,
	}
}
```

- [ ] **Step 2: Verify build**

Run: `go build ./...`
Expected: SUCCESS

- [ ] **Step 3: Commit**

```bash
git add internal/task/interfaces/
git commit -m "feat(task): HTTP interface — REST handlers for task CRUD and status transitions"
```

---

### Task 7: FX Module + Wire into Server

**Files:**
- Create: `internal/task/task.go`
- Modify: `cmd/server/main.go`

- [ ] **Step 1: Create fx module**

Create `internal/task/task.go`:

```go
package task

import (
	"go.uber.org/fx"

	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
	"github.com/jacexh/fireman/internal/task/application"
	"github.com/jacexh/fireman/internal/task/domain"
	"github.com/jacexh/fireman/internal/task/infrastructure/persistence"
	handler "github.com/jacexh/fireman/internal/task/interfaces/http"
)

var Module = fx.Module(
	"domain.task",
	fx.Provide(persistence.NewRepository),
	fx.Provide(persistence.NewMessageRepository),
	fx.Provide(persistence.NewQueryRepository),
	fx.Provide(func(
		repo domain.Repository,
		msgRepo domain.MessageRepository,
		qr application.QueryRepository,
		cfg *config.Config,
	) *application.Application {
		return application.NewApplication(repo, msgRepo, qr, cfg.Task.GetDefaultExpiry())
	}),
	fx.Provide(handler.NewHandler),
	fx.Invoke(func(h *handler.Handler, srv *httpsrv.Server, cfg *config.Config) {
		h.Register(srv.Router, httpsrv.AuthRequired(&cfg.Auth))
	}),
)
```

- [ ] **Step 2: Wire task module into main.go**

Add import and module to `cmd/server/main.go`:

Add import:
```go
"github.com/jacexh/fireman/internal/task"
```

Add to fx.New:
```go
task.Module,
```

The full fx.New block should be:
```go
app := fx.New(
    fx.Supply(cfg),
    fx.Provide(database.NewEngine),
    fx.Provide(httpsrv.NewServer),
    user.Module,
    envvar.Module,
    plugin.Module,
    agent.Module,
    task.Module,
)
```

- [ ] **Step 3: Verify build**

Run: `go build ./...`
Expected: SUCCESS

- [ ] **Step 4: Run all tests**

Run: `go test ./...`
Expected: All PASS

- [ ] **Step 5: Commit**

```bash
git add internal/task/task.go cmd/server/main.go
git commit -m "feat(task): HTTP interface, fx module, wire into server"
```

---

## Deferred to Plan 5 (Pod Runner)

The following endpoints and features require the Pod Runner and K8s integration, deferred to Plan 5:

- `WS /api/v1/tasks/:id/ws` — WebSocket for real-time chat
- `GET /api/v1/tasks/:id/files` — File listing (requires running pod)
- `GET /api/v1/tasks/:id/files/*path` — File content (requires running pod)
- Pod lifecycle orchestration (create/delete K8s pods on task state transitions)
- Auto-setting `podName` and `volumeName` when pods are created
- Task expiration scheduler (background goroutine to expire old tasks)
- Injecting environment variables into sandbox containers
- Loading conversation history from messages table when resuming
