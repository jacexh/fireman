# Agent Management Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking. Use **Sonnet** model for implementation subagents.

**Goal:** Implement Agent and AgentVersion management — full CRUD for agents, versioned system prompts with plugin bindings, visibility toggle — all JWT-protected.

**Architecture:** `internal/agent` bounded context with three database entities: `Agent` (metadata aggregate root), `AgentVersion` (immutable system prompt snapshot), and `AgentVersionPlugin` (junction table binding AgentVersion to PluginVersion). Follows the same DDD + Clean Architecture pattern as `internal/plugin`. Agent owns visibility/publish lifecycle; AgentVersion is created per Agent and binds specific PluginVersions.

**Tech Stack:** Go 1.25.5, chi router, xorm ORM, fx DI, UUIDv7, oops error wrapping, mediator domain events.

---

## File Structure

```
internal/agent/
├── domain/
│   ├── agent.go              # Agent aggregate root
│   ├── agent_version.go      # AgentVersion entity
│   ├── valueobject.go        # Visibility (reuse plugin's pattern)
│   ├── error.go              # Domain errors
│   ├── event.go              # EventAgentPublished
│   ├── repository.go         # Repository + AgentVersionRepository interfaces
│   ├── agent_test.go         # Domain unit tests
├── application/
│   ├── command.go            # Command structs
│   ├── query.go              # Query structs
│   ├── dto.go                # DTOs
│   ├── query_repository.go   # QueryRepository interface
│   ├── handler.go            # Command + query handlers
│   ├── application.go        # Application struct (wires handlers)
│   ├── handler_test.go       # Handler unit tests
├── infrastructure/
│   └── persistence/
│       ├── do.go             # Data objects (AgentDO, AgentVersionDO, AgentVersionPluginDO)
│       ├── converter.go      # Domain ↔ DO converters
│       ├── repository.go     # xorm Repository implementations
│       ├── query_repository.go # xorm QueryRepository implementation
├── interfaces/
│   └── http/
│       └── handler.go        # REST handlers
└── agent.go                  # fx Module
```

```
scripts/sql/
├── 005_create_agent.sql
├── 006_create_agent_version.sql
└── 007_create_agent_version_plugin.sql
```

---

### Task 1: SQL Migrations

**Files:**
- Create: `scripts/sql/005_create_agent.sql`
- Create: `scripts/sql/006_create_agent_version.sql`
- Create: `scripts/sql/007_create_agent_version_plugin.sql`

- [ ] **Step 1: Create agent table**

Create `scripts/sql/005_create_agent.sql`:

```sql
CREATE TABLE `agent` (
  `id`           varchar(36)       NOT NULL                COMMENT 'Primary key, UUIDv7',
  `user_id`      varchar(36)       NOT NULL DEFAULT ''     COMMENT 'Owner user ID',
  `name`         varchar(100)      NOT NULL DEFAULT ''     COMMENT 'Agent name',
  `description`  varchar(500)      NOT NULL DEFAULT ''     COMMENT 'Agent description',
  `icon`         varchar(255)      NOT NULL DEFAULT ''     COMMENT 'Agent icon URL or emoji',
  `visibility`   tinyint unsigned  NOT NULL DEFAULT '0'    COMMENT 'Visibility: 0=private, 1=public',
  `published_at` bigint            NOT NULL DEFAULT '0'    COMMENT 'First publish timestamp (ms), 0=never published',
  `version`      int unsigned      NOT NULL DEFAULT '0'    COMMENT 'Optimistic lock version',
  `created_at`   bigint            NOT NULL DEFAULT '0'    COMMENT 'Creation timestamp (ms)',
  `updated_at`   bigint            NOT NULL DEFAULT '0'    COMMENT 'Update timestamp (ms)',
  `deleted_at`   bigint            NOT NULL DEFAULT '0'    COMMENT 'Soft delete timestamp (ms), 0=active',
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  UNIQUE KEY `uniq_user_name` (`user_id`, `name`, `deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Agent definitions';
```

- [ ] **Step 2: Create agent_version table**

Create `scripts/sql/006_create_agent_version.sql`:

```sql
CREATE TABLE `agent_version` (
  `id`             varchar(36)   NOT NULL               COMMENT 'Primary key, UUIDv7',
  `agent_id`       varchar(36)   NOT NULL DEFAULT ''    COMMENT 'Parent agent ID',
  `version_number` int unsigned  NOT NULL DEFAULT '0'   COMMENT 'Sequential version number, starts at 1',
  `system_prompt`  text          NOT NULL               COMMENT 'System prompt content for this version',
  `version`        int unsigned  NOT NULL DEFAULT '0'   COMMENT 'Optimistic lock version',
  `created_at`     bigint        NOT NULL DEFAULT '0'   COMMENT 'Creation timestamp (ms)',
  `updated_at`     bigint        NOT NULL DEFAULT '0'   COMMENT 'Update timestamp (ms)',
  `deleted_at`     bigint        NOT NULL DEFAULT '0'   COMMENT 'Soft delete timestamp (ms), 0=active',
  PRIMARY KEY (`id`),
  KEY `idx_agent_id` (`agent_id`),
  UNIQUE KEY `uniq_agent_version` (`agent_id`, `version_number`, `deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Agent version snapshots with system prompt';
```

- [ ] **Step 3: Create agent_version_plugin junction table**

Create `scripts/sql/007_create_agent_version_plugin.sql`:

```sql
CREATE TABLE `agent_version_plugin` (
  `id`                varchar(36) NOT NULL             COMMENT 'Primary key, UUIDv7',
  `agent_version_id`  varchar(36) NOT NULL DEFAULT ''  COMMENT 'FK to agent_version.id',
  `plugin_version_id` varchar(36) NOT NULL DEFAULT ''  COMMENT 'FK to plugin_version.id',
  `created_at`        bigint      NOT NULL DEFAULT '0' COMMENT 'Creation timestamp (ms)',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_agent_plugin` (`agent_version_id`, `plugin_version_id`),
  KEY `idx_agent_version_id` (`agent_version_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Junction: binds AgentVersion to PluginVersions';
```

- [ ] **Step 4: Verify build**

```bash
go build ./...
```

Expected: no compilation errors.

- [ ] **Step 5: Commit**

```bash
git add scripts/sql/005_create_agent.sql scripts/sql/006_create_agent_version.sql scripts/sql/007_create_agent_version_plugin.sql
git commit -m "feat(agent): SQL migrations for agent, agent_version, and agent_version_plugin tables"
```

---

### Task 2: Agent Domain Layer

**Files:**
- Create: `internal/agent/domain/agent.go`
- Create: `internal/agent/domain/agent_version.go`
- Create: `internal/agent/domain/valueobject.go`
- Create: `internal/agent/domain/error.go`
- Create: `internal/agent/domain/event.go`
- Create: `internal/agent/domain/repository.go`
- Create: `internal/agent/domain/agent_test.go`

- [ ] **Step 1: Write domain tests**

Create `internal/agent/domain/agent_test.go`:

```go
package domain_test

import (
	"testing"

	"github.com/jacexh/fireman/internal/agent/domain"
)

func TestNewAgent_Success(t *testing.T) {
	a, err := domain.NewAgent("user-1", "my-agent", "A test agent", "🤖")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a.ID == "" {
		t.Error("ID should be generated")
	}
	if a.UserID != "user-1" {
		t.Errorf("UserID = %q, want %q", a.UserID, "user-1")
	}
	if a.Name != "my-agent" {
		t.Errorf("Name = %q, want %q", a.Name, "my-agent")
	}
	if a.Icon != "🤖" {
		t.Errorf("Icon = %q, want %q", a.Icon, "🤖")
	}
	if a.Visibility != domain.VisibilityPrivate {
		t.Errorf("Visibility = %d, want VisibilityPrivate", a.Visibility)
	}
	if a.Version != 0 {
		t.Errorf("Version = %d, want 0 (new aggregate)", a.Version)
	}
	if !a.PublishedAt.IsZero() {
		t.Error("PublishedAt should be zero (not yet published)")
	}
}

func TestNewAgent_EmptyName(t *testing.T) {
	_, err := domain.NewAgent("user-1", "", "desc", "🤖")
	if err != domain.ErrEmptyName {
		t.Errorf("err = %v, want ErrEmptyName", err)
	}
}

func TestAgent_Publish_FirstTime(t *testing.T) {
	a, _ := domain.NewAgent("user-1", "my-agent", "desc", "🤖")
	a.Publish()
	if a.Visibility != domain.VisibilityPublic {
		t.Error("Visibility should be public after Publish()")
	}
	if a.PublishedAt.IsZero() {
		t.Error("PublishedAt should be set after first Publish()")
	}
}

func TestAgent_Publish_SubsequentCallDoesNotResetPublishedAt(t *testing.T) {
	a, _ := domain.NewAgent("user-1", "my-agent", "desc", "🤖")
	a.Publish()
	first := a.PublishedAt
	a.Publish()
	if a.PublishedAt != first {
		t.Error("PublishedAt should not change on subsequent Publish() calls")
	}
}

func TestAgent_Unpublish(t *testing.T) {
	a, _ := domain.NewAgent("user-1", "my-agent", "desc", "🤖")
	a.Publish()
	a.Unpublish()
	if a.Visibility != domain.VisibilityPrivate {
		t.Error("Visibility should be private after Unpublish()")
	}
}

func TestAgent_UpdateInfo(t *testing.T) {
	a, _ := domain.NewAgent("user-1", "old-name", "old-desc", "🤖")
	if err := a.UpdateInfo("new-name", "new-desc", "🔥"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a.Name != "new-name" {
		t.Errorf("Name = %q, want %q", a.Name, "new-name")
	}
	if a.Description != "new-desc" {
		t.Errorf("Description = %q, want %q", a.Description, "new-desc")
	}
	if a.Icon != "🔥" {
		t.Errorf("Icon = %q, want %q", a.Icon, "🔥")
	}
}

func TestAgent_UpdateInfo_EmptyName(t *testing.T) {
	a, _ := domain.NewAgent("user-1", "old-name", "old-desc", "🤖")
	err := a.UpdateInfo("", "desc", "🤖")
	if err != domain.ErrEmptyName {
		t.Errorf("err = %v, want ErrEmptyName", err)
	}
}

func TestNewAgentVersion_Success(t *testing.T) {
	av, err := domain.NewAgentVersion("agent-1", 1, "You are a helpful assistant.", []string{"pv-1", "pv-2"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if av.ID == "" {
		t.Error("ID should be generated")
	}
	if av.AgentID != "agent-1" {
		t.Errorf("AgentID = %q, want %q", av.AgentID, "agent-1")
	}
	if av.VersionNumber != 1 {
		t.Errorf("VersionNumber = %d, want 1", av.VersionNumber)
	}
	if av.SystemPrompt != "You are a helpful assistant." {
		t.Errorf("SystemPrompt = %q, want %q", av.SystemPrompt, "You are a helpful assistant.")
	}
	if len(av.PluginVersionIDs) != 2 {
		t.Errorf("PluginVersionIDs len = %d, want 2", len(av.PluginVersionIDs))
	}
	if av.Version != 0 {
		t.Errorf("Version = %d, want 0 (new aggregate)", av.Version)
	}
}

func TestNewAgentVersion_EmptySystemPrompt(t *testing.T) {
	_, err := domain.NewAgentVersion("agent-1", 1, "", nil)
	if err != domain.ErrEmptySystemPrompt {
		t.Errorf("err = %v, want ErrEmptySystemPrompt", err)
	}
}

func TestNewAgentVersion_NilPlugins(t *testing.T) {
	av, err := domain.NewAgentVersion("agent-1", 1, "prompt", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if av.PluginVersionIDs != nil {
		t.Errorf("PluginVersionIDs should be nil, got %v", av.PluginVersionIDs)
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
go test ./internal/agent/domain/...
```

Expected: compilation error (package does not exist yet).

- [ ] **Step 3: Create value objects**

Create `internal/agent/domain/valueobject.go`:

```go
package domain

type Visibility int8

const (
	VisibilityPrivate Visibility = 0
	VisibilityPublic  Visibility = 1
)
```

- [ ] **Step 4: Create errors**

Create `internal/agent/domain/error.go`:

```go
package domain

import "errors"

var (
	ErrAgentNotFound          = errors.New("agent not found")
	ErrNotOwner               = errors.New("not agent owner")
	ErrEmptyName              = errors.New("agent name cannot be empty")
	ErrEmptySystemPrompt      = errors.New("system prompt cannot be empty")
	ErrConcurrentModification = errors.New("concurrent modification")
	ErrNameAlreadyExists      = errors.New("agent name already exists")
)
```

- [ ] **Step 5: Create events**

Create `internal/agent/domain/event.go`:

```go
package domain

import "github.com/go-jimu/components/mediator"

const EventKindAgentPublished mediator.EventKind = "agent.published"

type EventAgentPublished struct {
	ID     string
	UserID string
	Name   string
}

func (e EventAgentPublished) Kind() mediator.EventKind { return EventKindAgentPublished }
```

- [ ] **Step 6: Create Agent aggregate**

Create `internal/agent/domain/agent.go`:

```go
package domain

import (
	"time"

	"github.com/go-jimu/components/mediator"
	"github.com/google/uuid"
)

type Agent struct {
	ID          string
	UserID      string
	Name        string
	Description string
	Icon        string
	Visibility  Visibility
	PublishedAt time.Time
	Events      mediator.EventCollection
	Version     int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewAgent(userID, name, description, icon string) (*Agent, error) {
	if name == "" {
		return nil, ErrEmptyName
	}
	now := time.Now()
	return &Agent{
		ID:          uuid.Must(uuid.NewV7()).String(),
		UserID:      userID,
		Name:        name,
		Description: description,
		Icon:        icon,
		Visibility:  VisibilityPrivate,
		Events:      mediator.NewEventCollection(),
		Version:     0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

func (a *Agent) UpdateInfo(name, description, icon string) error {
	if name == "" {
		return ErrEmptyName
	}
	a.Name = name
	a.Description = description
	a.Icon = icon
	a.UpdatedAt = time.Now()
	return nil
}

func (a *Agent) Publish() {
	if a.PublishedAt.IsZero() {
		a.PublishedAt = time.Now()
		a.Events.Add(EventAgentPublished{
			ID:     a.ID,
			UserID: a.UserID,
			Name:   a.Name,
		})
	}
	a.Visibility = VisibilityPublic
	a.UpdatedAt = time.Now()
}

func (a *Agent) Unpublish() {
	a.Visibility = VisibilityPrivate
	a.UpdatedAt = time.Now()
}
```

- [ ] **Step 7: Create AgentVersion entity**

Create `internal/agent/domain/agent_version.go`:

```go
package domain

import (
	"time"

	"github.com/google/uuid"
)

type AgentVersion struct {
	ID               string
	AgentID          string
	VersionNumber    int
	SystemPrompt     string
	PluginVersionIDs []string // populated at creation, persisted via junction table
	Version          int
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func NewAgentVersion(agentID string, versionNumber int, systemPrompt string, pluginVersionIDs []string) (*AgentVersion, error) {
	if systemPrompt == "" {
		return nil, ErrEmptySystemPrompt
	}
	now := time.Now()
	return &AgentVersion{
		ID:               uuid.Must(uuid.NewV7()).String(),
		AgentID:          agentID,
		VersionNumber:    versionNumber,
		SystemPrompt:     systemPrompt,
		PluginVersionIDs: pluginVersionIDs,
		Version:          0,
		CreatedAt:        now,
		UpdatedAt:        now,
	}, nil
}
```

- [ ] **Step 8: Create repository interfaces**

Create `internal/agent/domain/repository.go`:

```go
package domain

import "context"

type Repository interface {
	Get(ctx context.Context, id string) (*Agent, error)
	Save(ctx context.Context, agent *Agent) error
	Delete(ctx context.Context, id string) error
}

type AgentVersionRepository interface {
	Save(ctx context.Context, av *AgentVersion) error
	CountByAgentID(ctx context.Context, agentID string) (int, error)
}
```

- [ ] **Step 9: Run tests**

```bash
go test ./internal/agent/domain/...
```

Expected: all tests pass.

- [ ] **Step 10: Commit**

```bash
git add internal/agent/domain/
git commit -m "feat(agent): domain layer — Agent aggregate, AgentVersion, value objects, events, repository interfaces"
```

---

### Task 3: Agent Application Layer

**Files:**
- Create: `internal/agent/application/command.go`
- Create: `internal/agent/application/query.go`
- Create: `internal/agent/application/dto.go`
- Create: `internal/agent/application/query_repository.go`
- Create: `internal/agent/application/handler.go`
- Create: `internal/agent/application/application.go`
- Create: `internal/agent/application/handler_test.go`

- [ ] **Step 1: Write handler tests**

Create `internal/agent/application/handler_test.go`:

```go
package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jacexh/fireman/internal/agent/application"
	"github.com/jacexh/fireman/internal/agent/domain"
)

type mockAgentRepo struct {
	agent   *domain.Agent
	saveErr error
	getErr  error
	delErr  error
}

func (m *mockAgentRepo) Get(_ context.Context, id string) (*domain.Agent, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	if m.agent != nil && m.agent.ID == id {
		return m.agent, nil
	}
	return nil, domain.ErrAgentNotFound
}

func (m *mockAgentRepo) Save(_ context.Context, a *domain.Agent) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	m.agent = a
	return nil
}

func (m *mockAgentRepo) Delete(_ context.Context, _ string) error {
	return m.delErr
}

type mockVersionRepo struct {
	count   int
	saveErr error
}

func (m *mockVersionRepo) Save(_ context.Context, _ *domain.AgentVersion) error {
	return m.saveErr
}

func (m *mockVersionRepo) CountByAgentID(_ context.Context, _ string) (int, error) {
	return m.count, nil
}

type mockQueryRepo struct{}

func (m *mockQueryRepo) ListAgents(_ context.Context, _ *application.QueryListAgents) ([]*application.AgentListItemDTO, int64, error) {
	return nil, 0, nil
}

func (m *mockQueryRepo) GetAgent(_ context.Context, _, _ string) (*application.AgentDTO, error) {
	return nil, nil
}

func (m *mockQueryRepo) ListAgentVersions(_ context.Context, _, _ string) ([]*application.AgentVersionDTO, error) {
	return nil, nil
}

func makeApp(repo *mockAgentRepo, vr *mockVersionRepo) *application.Application {
	return application.NewApplication(repo, vr, &mockQueryRepo{})
}

func TestCreateAgent_Success(t *testing.T) {
	app := makeApp(&mockAgentRepo{}, &mockVersionRepo{})
	result, err := app.Commands.CreateAgent.Handle(context.Background(), &application.CommandCreateAgent{
		UserID:      "user-1",
		Name:        "my-agent",
		Description: "A test agent",
		Icon:        "🤖",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ID == "" {
		t.Error("expected non-empty agent ID in result")
	}
	if result.Visibility != domain.VisibilityPrivate {
		t.Error("new agent should be private")
	}
}

func TestCreateAgent_EmptyName(t *testing.T) {
	app := makeApp(&mockAgentRepo{}, &mockVersionRepo{})
	_, err := app.Commands.CreateAgent.Handle(context.Background(), &application.CommandCreateAgent{
		UserID: "user-1",
		Name:   "",
		Icon:   "🤖",
	})
	if !errors.Is(err, domain.ErrEmptyName) {
		t.Errorf("err = %v, want ErrEmptyName", err)
	}
}

func TestUpdateAgent_Success(t *testing.T) {
	existing, _ := domain.NewAgent("user-1", "original", "desc", "🤖")
	existing.Version = 1
	repo := &mockAgentRepo{agent: existing}
	app := makeApp(repo, &mockVersionRepo{})

	err := app.Commands.UpdateAgent.Handle(context.Background(), &application.CommandUpdateAgent{
		ID:          existing.ID,
		UserID:      "user-1",
		Name:        "updated-name",
		Description: "updated-desc",
		Icon:        "🔥",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.agent.Name != "updated-name" {
		t.Errorf("Name = %q, want %q", repo.agent.Name, "updated-name")
	}
}

func TestUpdateAgent_NotOwner(t *testing.T) {
	existing, _ := domain.NewAgent("owner-id", "original", "desc", "🤖")
	existing.Version = 1
	app := makeApp(&mockAgentRepo{agent: existing}, &mockVersionRepo{})

	err := app.Commands.UpdateAgent.Handle(context.Background(), &application.CommandUpdateAgent{
		ID:     existing.ID,
		UserID: "other-user",
		Name:   "new-name",
	})
	if !errors.Is(err, domain.ErrNotOwner) {
		t.Errorf("err = %v, want ErrNotOwner", err)
	}
}

func TestDeleteAgent_Success(t *testing.T) {
	existing, _ := domain.NewAgent("user-1", "my-agent", "desc", "🤖")
	existing.Version = 1
	app := makeApp(&mockAgentRepo{agent: existing}, &mockVersionRepo{})

	err := app.Commands.DeleteAgent.Handle(context.Background(), &application.CommandDeleteAgent{
		ID:     existing.ID,
		UserID: "user-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDeleteAgent_NotOwner(t *testing.T) {
	existing, _ := domain.NewAgent("owner-id", "my-agent", "desc", "🤖")
	existing.Version = 1
	app := makeApp(&mockAgentRepo{agent: existing}, &mockVersionRepo{})

	err := app.Commands.DeleteAgent.Handle(context.Background(), &application.CommandDeleteAgent{
		ID:     existing.ID,
		UserID: "other-user",
	})
	if !errors.Is(err, domain.ErrNotOwner) {
		t.Errorf("err = %v, want ErrNotOwner", err)
	}
}

func TestCreateAgentVersion_Success(t *testing.T) {
	existing, _ := domain.NewAgent("user-1", "my-agent", "desc", "🤖")
	existing.Version = 1
	app := makeApp(&mockAgentRepo{agent: existing}, &mockVersionRepo{count: 0})

	result, err := app.Commands.CreateAgentVersion.Handle(context.Background(), &application.CommandCreateAgentVersion{
		AgentID:          existing.ID,
		UserID:           "user-1",
		SystemPrompt:     "You are a helpful assistant.",
		PluginVersionIDs: []string{"pv-1", "pv-2"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.VersionNumber != 1 {
		t.Errorf("VersionNumber = %d, want 1 (first version)", result.VersionNumber)
	}
	if len(result.PluginVersionIDs) != 2 {
		t.Errorf("PluginVersionIDs len = %d, want 2", len(result.PluginVersionIDs))
	}
}

func TestCreateAgentVersion_NotOwner(t *testing.T) {
	existing, _ := domain.NewAgent("user-1", "my-agent", "desc", "🤖")
	existing.Version = 1
	app := makeApp(&mockAgentRepo{agent: existing}, &mockVersionRepo{})

	_, err := app.Commands.CreateAgentVersion.Handle(context.Background(), &application.CommandCreateAgentVersion{
		AgentID:      existing.ID,
		UserID:       "other-user",
		SystemPrompt: "prompt",
	})
	if !errors.Is(err, domain.ErrNotOwner) {
		t.Errorf("err = %v, want ErrNotOwner", err)
	}
}

func TestUpdateVisibility_Publish(t *testing.T) {
	existing, _ := domain.NewAgent("user-1", "my-agent", "desc", "🤖")
	existing.Version = 1
	repo := &mockAgentRepo{agent: existing}
	app := makeApp(repo, &mockVersionRepo{})

	err := app.Commands.UpdateVisibility.Handle(context.Background(), &application.CommandUpdateVisibility{
		ID:         existing.ID,
		UserID:     "user-1",
		Visibility: domain.VisibilityPublic,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.agent.Visibility != domain.VisibilityPublic {
		t.Error("expected agent to be public after UpdateVisibility(public)")
	}
}

func TestUpdateVisibility_Unpublish(t *testing.T) {
	existing, _ := domain.NewAgent("user-1", "my-agent", "desc", "🤖")
	existing.Version = 1
	existing.Publish()
	repo := &mockAgentRepo{agent: existing}
	app := makeApp(repo, &mockVersionRepo{})

	err := app.Commands.UpdateVisibility.Handle(context.Background(), &application.CommandUpdateVisibility{
		ID:         existing.ID,
		UserID:     "user-1",
		Visibility: domain.VisibilityPrivate,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.agent.Visibility != domain.VisibilityPrivate {
		t.Error("expected agent to be private after UpdateVisibility(private)")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

```bash
go test ./internal/agent/application/...
```

Expected: compilation error (application package does not exist yet).

- [ ] **Step 3: Create command structs**

Create `internal/agent/application/command.go`:

```go
package application

import "github.com/jacexh/fireman/internal/agent/domain"

type CommandCreateAgent struct {
	UserID      string
	Name        string
	Description string
	Icon        string
}

type CommandUpdateAgent struct {
	ID          string
	UserID      string
	Name        string
	Description string
	Icon        string
}

type CommandDeleteAgent struct {
	ID     string
	UserID string
}

type CommandCreateAgentVersion struct {
	AgentID          string
	UserID           string
	SystemPrompt     string
	PluginVersionIDs []string
}

type CommandUpdateVisibility struct {
	ID         string
	UserID     string
	Visibility domain.Visibility
}
```

- [ ] **Step 4: Create query structs**

Create `internal/agent/application/query.go`:

```go
package application

type QueryListAgents struct {
	UserID string
	Limit  int
	Cursor string
}
```

- [ ] **Step 5: Create DTOs**

Create `internal/agent/application/dto.go`:

```go
package application

import "github.com/jacexh/fireman/internal/agent/domain"

type AgentDTO struct {
	ID          string
	UserID      string
	Name        string
	Description string
	Icon        string
	Visibility  domain.Visibility
	PublishedAt int64
	CreatedAt   int64
	UpdatedAt   int64
}

type AgentListItemDTO struct {
	ID          string
	UserID      string
	Name        string
	Description string
	Icon        string
	Visibility  domain.Visibility
	PublishedAt int64
	CreatedAt   int64
	UpdatedAt   int64
}

type AgentVersionDTO struct {
	ID               string
	AgentID          string
	VersionNumber    int
	SystemPrompt     string
	PluginVersionIDs []string
	CreatedAt        int64
}
```

- [ ] **Step 6: Create query repository interface**

Create `internal/agent/application/query_repository.go`:

```go
package application

import "context"

type QueryRepository interface {
	ListAgents(ctx context.Context, q *QueryListAgents) ([]*AgentListItemDTO, int64, error)
	GetAgent(ctx context.Context, id, userID string) (*AgentDTO, error)
	ListAgentVersions(ctx context.Context, agentID, userID string) ([]*AgentVersionDTO, error)
}
```

- [ ] **Step 7: Create command and query handlers**

Create `internal/agent/application/handler.go`:

```go
package application

import (
	"context"
	"time"

	"github.com/go-jimu/components/mediator"
	"github.com/samber/oops"

	"github.com/jacexh/fireman/internal/agent/domain"
)

func timeToMilli(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}

// ─── Command Handlers ───

type CommandCreateAgentHandler struct {
	repo domain.Repository
}

func (h *CommandCreateAgentHandler) Handle(ctx context.Context, cmd *CommandCreateAgent) (*AgentDTO, error) {
	a, err := domain.NewAgent(cmd.UserID, cmd.Name, cmd.Description, cmd.Icon)
	if err != nil {
		return nil, err
	}
	if err = h.repo.Save(ctx, a); err != nil {
		return nil, oops.Wrap(err)
	}
	if m := mediator.Default(); m != nil {
		a.Events.Raise(m)
	}
	return &AgentDTO{
		ID:          a.ID,
		UserID:      a.UserID,
		Name:        a.Name,
		Description: a.Description,
		Icon:        a.Icon,
		Visibility:  a.Visibility,
		PublishedAt: timeToMilli(a.PublishedAt),
		CreatedAt:   timeToMilli(a.CreatedAt),
		UpdatedAt:   timeToMilli(a.UpdatedAt),
	}, nil
}

type CommandUpdateAgentHandler struct {
	repo domain.Repository
}

func (h *CommandUpdateAgentHandler) Handle(ctx context.Context, cmd *CommandUpdateAgent) error {
	a, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if a.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	if err = a.UpdateInfo(cmd.Name, cmd.Description, cmd.Icon); err != nil {
		return err
	}
	if err = h.repo.Save(ctx, a); err != nil {
		return oops.Wrap(err)
	}
	return nil
}

type CommandDeleteAgentHandler struct {
	repo domain.Repository
}

func (h *CommandDeleteAgentHandler) Handle(ctx context.Context, cmd *CommandDeleteAgent) error {
	a, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if a.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	return h.repo.Delete(ctx, cmd.ID)
}

type CommandCreateAgentVersionHandler struct {
	repo        domain.Repository
	versionRepo domain.AgentVersionRepository
}

func (h *CommandCreateAgentVersionHandler) Handle(ctx context.Context, cmd *CommandCreateAgentVersion) (*AgentVersionDTO, error) {
	a, err := h.repo.Get(ctx, cmd.AgentID)
	if err != nil {
		return nil, err
	}
	if a.UserID != cmd.UserID {
		return nil, domain.ErrNotOwner
	}
	count, err := h.versionRepo.CountByAgentID(ctx, cmd.AgentID)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	av, err := domain.NewAgentVersion(cmd.AgentID, count+1, cmd.SystemPrompt, cmd.PluginVersionIDs)
	if err != nil {
		return nil, err
	}
	if err = h.versionRepo.Save(ctx, av); err != nil {
		return nil, oops.Wrap(err)
	}
	return &AgentVersionDTO{
		ID:               av.ID,
		AgentID:          av.AgentID,
		VersionNumber:    av.VersionNumber,
		SystemPrompt:     av.SystemPrompt,
		PluginVersionIDs: av.PluginVersionIDs,
		CreatedAt:        timeToMilli(av.CreatedAt),
	}, nil
}

type CommandUpdateVisibilityHandler struct {
	repo domain.Repository
}

func (h *CommandUpdateVisibilityHandler) Handle(ctx context.Context, cmd *CommandUpdateVisibility) error {
	a, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if a.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	if cmd.Visibility == domain.VisibilityPublic {
		a.Publish()
	} else {
		a.Unpublish()
	}
	if err = h.repo.Save(ctx, a); err != nil {
		return oops.Wrap(err)
	}
	if m := mediator.Default(); m != nil {
		a.Events.Raise(m)
	}
	return nil
}

// ─── Query Handlers ───

type QueryListAgentsHandler struct {
	qr QueryRepository
}

func (h *QueryListAgentsHandler) Handle(ctx context.Context, q *QueryListAgents) ([]*AgentListItemDTO, int64, error) {
	return h.qr.ListAgents(ctx, q)
}

type QueryGetAgentHandler struct {
	qr QueryRepository
}

func (h *QueryGetAgentHandler) Handle(ctx context.Context, id, userID string) (*AgentDTO, error) {
	return h.qr.GetAgent(ctx, id, userID)
}

type QueryListAgentVersionsHandler struct {
	qr QueryRepository
}

func (h *QueryListAgentVersionsHandler) Handle(ctx context.Context, agentID, userID string) ([]*AgentVersionDTO, error) {
	return h.qr.ListAgentVersions(ctx, agentID, userID)
}
```

- [ ] **Step 8: Create Application struct**

Create `internal/agent/application/application.go`:

```go
package application

import "github.com/jacexh/fireman/internal/agent/domain"

type Commands struct {
	CreateAgent        *CommandCreateAgentHandler
	UpdateAgent        *CommandUpdateAgentHandler
	DeleteAgent        *CommandDeleteAgentHandler
	CreateAgentVersion *CommandCreateAgentVersionHandler
	UpdateVisibility   *CommandUpdateVisibilityHandler
}

type Queries struct {
	ListAgents        *QueryListAgentsHandler
	GetAgent          *QueryGetAgentHandler
	ListAgentVersions *QueryListAgentVersionsHandler
}

type Application struct {
	Commands Commands
	Queries  Queries
}

func NewApplication(
	repo domain.Repository,
	versionRepo domain.AgentVersionRepository,
	qr QueryRepository,
) *Application {
	return &Application{
		Commands: Commands{
			CreateAgent:        &CommandCreateAgentHandler{repo: repo},
			UpdateAgent:        &CommandUpdateAgentHandler{repo: repo},
			DeleteAgent:        &CommandDeleteAgentHandler{repo: repo},
			CreateAgentVersion: &CommandCreateAgentVersionHandler{repo: repo, versionRepo: versionRepo},
			UpdateVisibility:   &CommandUpdateVisibilityHandler{repo: repo},
		},
		Queries: Queries{
			ListAgents:        &QueryListAgentsHandler{qr: qr},
			GetAgent:          &QueryGetAgentHandler{qr: qr},
			ListAgentVersions: &QueryListAgentVersionsHandler{qr: qr},
		},
	}
}
```

- [ ] **Step 9: Run tests**

```bash
go test ./internal/agent/application/...
```

Expected: all tests pass.

- [ ] **Step 10: Commit**

```bash
git add internal/agent/application/
git commit -m "feat(agent): application layer — commands, queries, handlers, DTOs, tests"
```

---

### Task 4: Agent Infrastructure Layer (Persistence)

**Files:**
- Create: `internal/agent/infrastructure/persistence/do.go`
- Create: `internal/agent/infrastructure/persistence/converter.go`
- Create: `internal/agent/infrastructure/persistence/repository.go`
- Create: `internal/agent/infrastructure/persistence/query_repository.go`

- [ ] **Step 1: Create data objects**

Create `internal/agent/infrastructure/persistence/do.go`:

```go
package persistence

import "github.com/jacexh/fireman/internal/pkg/database"

type AgentDO struct {
	ID          string             `xorm:"id pk"`
	UserID      string             `xorm:"user_id"`
	Name        string             `xorm:"name"`
	Description string             `xorm:"description"`
	Icon        string             `xorm:"icon"`
	Visibility  int8               `xorm:"visibility"`
	PublishedAt database.Timestamp `xorm:"published_at"`
	Version     int                `xorm:"version"`
	CreatedAt   database.Timestamp `xorm:"created_at"`
	UpdatedAt   database.Timestamp `xorm:"updated_at"`
	DeletedAt   database.Timestamp `xorm:"deleted_at"`
}

func (AgentDO) TableName() string { return "agent" }

type AgentVersionDO struct {
	ID            string             `xorm:"id pk"`
	AgentID       string             `xorm:"agent_id"`
	VersionNumber int                `xorm:"version_number"`
	SystemPrompt  string             `xorm:"system_prompt"`
	Version       int                `xorm:"version"`
	CreatedAt     database.Timestamp `xorm:"created_at"`
	UpdatedAt     database.Timestamp `xorm:"updated_at"`
	DeletedAt     database.Timestamp `xorm:"deleted_at"`
}

func (AgentVersionDO) TableName() string { return "agent_version" }

type AgentVersionPluginDO struct {
	ID              string             `xorm:"id pk"`
	AgentVersionID  string             `xorm:"agent_version_id"`
	PluginVersionID string             `xorm:"plugin_version_id"`
	CreatedAt       database.Timestamp `xorm:"created_at"`
}

func (AgentVersionPluginDO) TableName() string { return "agent_version_plugin" }
```

- [ ] **Step 2: Create converters**

Create `internal/agent/infrastructure/persistence/converter.go`:

```go
package persistence

import (
	"github.com/go-jimu/components/mediator"

	"github.com/jacexh/fireman/internal/agent/domain"
	"github.com/jacexh/fireman/internal/pkg/database"
)

func toAgentEntity(do *AgentDO) *domain.Agent {
	return &domain.Agent{
		ID:          do.ID,
		UserID:      do.UserID,
		Name:        do.Name,
		Description: do.Description,
		Icon:        do.Icon,
		Visibility:  domain.Visibility(do.Visibility),
		PublishedAt: do.PublishedAt.ToTime(),
		Events:      mediator.NewEventCollection(),
		Version:     do.Version,
		CreatedAt:   do.CreatedAt.ToTime(),
		UpdatedAt:   do.UpdatedAt.ToTime(),
	}
}

func toAgentDO(a *domain.Agent) *AgentDO {
	return &AgentDO{
		ID:          a.ID,
		UserID:      a.UserID,
		Name:        a.Name,
		Description: a.Description,
		Icon:        a.Icon,
		Visibility:  int8(a.Visibility),
		PublishedAt: database.NewTimestamp(a.PublishedAt),
		Version:     a.Version,
		CreatedAt:   database.NewTimestamp(a.CreatedAt),
		UpdatedAt:   database.NewTimestamp(a.UpdatedAt),
	}
}

func toAgentVersionDO(av *domain.AgentVersion) *AgentVersionDO {
	return &AgentVersionDO{
		ID:            av.ID,
		AgentID:       av.AgentID,
		VersionNumber: av.VersionNumber,
		SystemPrompt:  av.SystemPrompt,
		Version:       av.Version,
		CreatedAt:     database.NewTimestamp(av.CreatedAt),
		UpdatedAt:     database.NewTimestamp(av.UpdatedAt),
	}
}
```

- [ ] **Step 3: Create repository implementations**

Create `internal/agent/infrastructure/persistence/repository.go`:

```go
package persistence

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/agent/domain"
	"github.com/jacexh/fireman/internal/pkg/database"
)

var _ domain.Repository = (*agentRepository)(nil)
var _ domain.AgentVersionRepository = (*agentVersionRepository)(nil)

type agentRepository struct {
	db *xorm.Engine
}

func NewRepository(db *xorm.Engine) domain.Repository {
	return &agentRepository{db: db}
}

func (r *agentRepository) Get(ctx context.Context, id string) (*domain.Agent, error) {
	var do AgentDO
	has, err := r.db.Context(ctx).Where("id = ? AND deleted_at = 0", id).Get(&do)
	if err != nil {
		return nil, oops.With("agent_id", id).Wrap(err)
	}
	if !has {
		return nil, domain.ErrAgentNotFound
	}
	return toAgentEntity(&do), nil
}

func (r *agentRepository) Save(ctx context.Context, a *domain.Agent) error {
	do := toAgentDO(a)
	if a.Version == 0 {
		do.Version = 1
		_, err := r.db.Context(ctx).Insert(do)
		return oops.Wrap(err)
	}
	do.Version = a.Version + 1
	affected, err := r.db.Context(ctx).
		Where("id = ? AND version = ? AND deleted_at = 0", a.ID, a.Version).
		AllCols().
		Update(do)
	if err != nil {
		return oops.With("agent_id", a.ID).Wrap(err)
	}
	if affected == 0 {
		return domain.ErrConcurrentModification
	}
	return nil
}

func (r *agentRepository) Delete(ctx context.Context, id string) error {
	now := database.NewTimestamp(time.Now())
	affected, err := r.db.Context(ctx).
		Where("id = ? AND deleted_at = 0", id).
		Cols("deleted_at", "updated_at").
		Update(&AgentDO{DeletedAt: now, UpdatedAt: now})
	if err != nil {
		return oops.With("agent_id", id).Wrap(err)
	}
	if affected == 0 {
		return domain.ErrAgentNotFound
	}
	return nil
}

type agentVersionRepository struct {
	db *xorm.Engine
}

func NewAgentVersionRepository(db *xorm.Engine) domain.AgentVersionRepository {
	return &agentVersionRepository{db: db}
}

func (r *agentVersionRepository) Save(ctx context.Context, av *domain.AgentVersion) error {
	do := toAgentVersionDO(av)
	if av.Version == 0 {
		do.Version = 1
		_, err := r.db.Context(ctx).Insert(do)
		if err != nil {
			return oops.Wrap(err)
		}
		// Insert junction rows for plugin bindings
		for _, pvID := range av.PluginVersionIDs {
			jdo := &AgentVersionPluginDO{
				ID:              uuid.Must(uuid.NewV7()).String(),
				AgentVersionID:  av.ID,
				PluginVersionID: pvID,
				CreatedAt:       database.NewTimestamp(av.CreatedAt),
			}
			if _, err = r.db.Context(ctx).Insert(jdo); err != nil {
				return oops.Wrap(err)
			}
		}
		return nil
	}
	do.Version = av.Version + 1
	affected, err := r.db.Context(ctx).
		Where("id = ? AND version = ? AND deleted_at = 0", av.ID, av.Version).
		AllCols().
		Update(do)
	if err != nil {
		return oops.With("agent_version_id", av.ID).Wrap(err)
	}
	if affected == 0 {
		return domain.ErrConcurrentModification
	}
	return nil
}

func (r *agentVersionRepository) CountByAgentID(ctx context.Context, agentID string) (int, error) {
	count, err := r.db.Context(ctx).
		Where("agent_id = ? AND deleted_at = 0", agentID).
		Count(&AgentVersionDO{})
	if err != nil {
		return 0, oops.With("agent_id", agentID).Wrap(err)
	}
	return int(count), nil
}
```

- [ ] **Step 4: Create query repository**

Create `internal/agent/infrastructure/persistence/query_repository.go`:

```go
package persistence

import (
	"context"

	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/agent/application"
	"github.com/jacexh/fireman/internal/agent/domain"
)

var _ application.QueryRepository = (*agentQueryRepository)(nil)

type agentQueryRepository struct {
	db *xorm.Engine
}

func NewQueryRepository(db *xorm.Engine) application.QueryRepository {
	return &agentQueryRepository{db: db}
}

func (r *agentQueryRepository) ListAgents(ctx context.Context, q *application.QueryListAgents) ([]*application.AgentListItemDTO, int64, error) {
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

	var rows []AgentDO
	if err := session.Find(&rows); err != nil {
		return nil, 0, oops.Wrap(err)
	}

	total, err := r.db.Context(ctx).
		Where("user_id = ? AND deleted_at = 0", q.UserID).
		Count(&AgentDO{})
	if err != nil {
		return nil, 0, oops.Wrap(err)
	}

	dtos := make([]*application.AgentListItemDTO, len(rows))
	for i, row := range rows {
		dtos[i] = &application.AgentListItemDTO{
			ID:          row.ID,
			UserID:      row.UserID,
			Name:        row.Name,
			Description: row.Description,
			Icon:        row.Icon,
			Visibility:  domain.Visibility(row.Visibility),
			PublishedAt: int64(row.PublishedAt),
			CreatedAt:   int64(row.CreatedAt),
			UpdatedAt:   int64(row.UpdatedAt),
		}
	}
	return dtos, total, nil
}

func (r *agentQueryRepository) GetAgent(ctx context.Context, id, userID string) (*application.AgentDTO, error) {
	var do AgentDO
	has, err := r.db.Context(ctx).
		Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
		Get(&do)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if !has {
		return nil, domain.ErrAgentNotFound
	}
	return &application.AgentDTO{
		ID:          do.ID,
		UserID:      do.UserID,
		Name:        do.Name,
		Description: do.Description,
		Icon:        do.Icon,
		Visibility:  domain.Visibility(do.Visibility),
		PublishedAt: int64(do.PublishedAt),
		CreatedAt:   int64(do.CreatedAt),
		UpdatedAt:   int64(do.UpdatedAt),
	}, nil
}

func (r *agentQueryRepository) ListAgentVersions(ctx context.Context, agentID, userID string) ([]*application.AgentVersionDTO, error) {
	// Verify ownership
	var a AgentDO
	has, err := r.db.Context(ctx).
		Where("id = ? AND user_id = ? AND deleted_at = 0", agentID, userID).
		Get(&a)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if !has {
		return nil, domain.ErrAgentNotFound
	}

	// Fetch versions
	var rows []AgentVersionDO
	if err = r.db.Context(ctx).
		Where("agent_id = ? AND deleted_at = 0", agentID).
		OrderBy("version_number ASC").
		Find(&rows); err != nil {
		return nil, oops.Wrap(err)
	}

	dtos := make([]*application.AgentVersionDTO, len(rows))
	for i, row := range rows {
		// Fetch plugin bindings for this version
		var bindings []AgentVersionPluginDO
		if err = r.db.Context(ctx).
			Where("agent_version_id = ?", row.ID).
			Find(&bindings); err != nil {
			return nil, oops.Wrap(err)
		}
		pvIDs := make([]string, len(bindings))
		for j, b := range bindings {
			pvIDs[j] = b.PluginVersionID
		}

		dtos[i] = &application.AgentVersionDTO{
			ID:               row.ID,
			AgentID:          row.AgentID,
			VersionNumber:    row.VersionNumber,
			SystemPrompt:     row.SystemPrompt,
			PluginVersionIDs: pvIDs,
			CreatedAt:        int64(row.CreatedAt),
		}
	}
	return dtos, nil
}
```

- [ ] **Step 5: Verify build**

```bash
go build ./internal/agent/...
```

Expected: compiles successfully.

- [ ] **Step 6: Commit**

```bash
git add internal/agent/infrastructure/
git commit -m "feat(agent): infrastructure layer — xorm repositories and query repository"
```

---

### Task 5: Agent HTTP Interface + fx Module

**Files:**
- Create: `internal/agent/interfaces/http/handler.go`
- Create: `internal/agent/agent.go`
- Modify: `cmd/server/main.go`

- [ ] **Step 1: Create HTTP handler**

Create `internal/agent/interfaces/http/handler.go`:

```go
package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/jacexh/fireman/internal/agent/application"
	"github.com/jacexh/fireman/internal/agent/domain"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
)

type Handler struct {
	app *application.Application
}

func NewHandler(app *application.Application) *Handler {
	return &Handler{app: app}
}

func (h *Handler) Register(r chi.Router, auth func(http.Handler) http.Handler) {
	r.Route("/api/v1/agents", func(r chi.Router) {
		r.Use(auth)
		r.Get("/", h.listAgents)
		r.Post("/", h.createAgent)
		r.Get("/{id}", h.getAgent)
		r.Put("/{id}", h.updateAgent)
		r.Delete("/{id}", h.deleteAgent)
		r.Post("/{id}/versions", h.createAgentVersion)
		r.Get("/{id}/versions", h.listAgentVersions)
		r.Put("/{id}/visibility", h.updateVisibility)
	})
}

// ─── Request types ───

type createAgentRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

type updateAgentRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

type createAgentVersionRequest struct {
	SystemPrompt     string   `json:"systemPrompt"`
	PluginVersionIDs []string `json:"pluginVersionIds"`
}

type updateVisibilityRequest struct {
	Visibility domain.Visibility `json:"visibility"`
}

// ─── Response types ───

type agentResponse struct {
	ID          string `json:"id"`
	UserID      string `json:"userId"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Visibility  int8   `json:"visibility"`
	PublishedAt int64  `json:"publishedAt"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
}

type agentListItemResponse struct {
	ID          string `json:"id"`
	UserID      string `json:"userId"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Visibility  int8   `json:"visibility"`
	PublishedAt int64  `json:"publishedAt"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
}

type agentVersionResponse struct {
	ID               string   `json:"id"`
	AgentID          string   `json:"agentId"`
	VersionNumber    int      `json:"versionNumber"`
	SystemPrompt     string   `json:"systemPrompt"`
	PluginVersionIDs []string `json:"pluginVersionIds"`
	CreatedAt        int64    `json:"createdAt"`
}

// ─── Handlers ───

func (h *Handler) listAgents(w http.ResponseWriter, r *http.Request) {
	userID := httpsrv.GetUserID(r.Context())

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	cursor := r.URL.Query().Get("cursor")

	items, _, err := h.app.Queries.ListAgents.Handle(r.Context(), &application.QueryListAgents{
		UserID: userID,
		Limit:  limit,
		Cursor: cursor,
	})
	if err != nil {
		httpsrv.JSONError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
		return
	}

	resp := make([]agentListItemResponse, len(items))
	for i, item := range items {
		resp[i] = toAgentListItemResponse(item)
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

func (h *Handler) createAgent(w http.ResponseWriter, r *http.Request) {
	var req createAgentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	userID := httpsrv.GetUserID(r.Context())
	dto, err := h.app.Commands.CreateAgent.Handle(r.Context(), &application.CommandCreateAgent{
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		Icon:        req.Icon,
	})
	if err != nil {
		mapAgentError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusCreated, toAgentResponse(dto))
}

func (h *Handler) getAgent(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	dto, err := h.app.Queries.GetAgent.Handle(r.Context(), id, userID)
	if err != nil {
		mapAgentError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusOK, toAgentResponse(dto))
}

func (h *Handler) updateAgent(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req updateAgentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	userID := httpsrv.GetUserID(r.Context())
	err := h.app.Commands.UpdateAgent.Handle(r.Context(), &application.CommandUpdateAgent{
		ID:          id,
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
		Icon:        req.Icon,
	})
	if err != nil {
		mapAgentError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) deleteAgent(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	err := h.app.Commands.DeleteAgent.Handle(r.Context(), &application.CommandDeleteAgent{
		ID:     id,
		UserID: userID,
	})
	if err != nil {
		mapAgentError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) createAgentVersion(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req createAgentVersionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	userID := httpsrv.GetUserID(r.Context())
	dto, err := h.app.Commands.CreateAgentVersion.Handle(r.Context(), &application.CommandCreateAgentVersion{
		AgentID:          id,
		UserID:           userID,
		SystemPrompt:     req.SystemPrompt,
		PluginVersionIDs: req.PluginVersionIDs,
	})
	if err != nil {
		mapAgentError(w, r, err)
		return
	}

	httpsrv.JSON(w, r, http.StatusCreated, toAgentVersionResponse(dto))
}

func (h *Handler) listAgentVersions(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	dtos, err := h.app.Queries.ListAgentVersions.Handle(r.Context(), id, userID)
	if err != nil {
		mapAgentError(w, r, err)
		return
	}

	resp := make([]agentVersionResponse, len(dtos))
	for i, dto := range dtos {
		resp[i] = toAgentVersionResponse(dto)
	}

	httpsrv.JSON(w, r, http.StatusOK, resp)
}

func (h *Handler) updateVisibility(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req updateVisibilityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}

	userID := httpsrv.GetUserID(r.Context())
	err := h.app.Commands.UpdateVisibility.Handle(r.Context(), &application.CommandUpdateVisibility{
		ID:         id,
		UserID:     userID,
		Visibility: req.Visibility,
	})
	if err != nil {
		mapAgentError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ─── Error mapping ───

func mapAgentError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrAgentNotFound):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrNotOwner):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", "agent not found")
	case errors.Is(err, domain.ErrEmptyName):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	case errors.Is(err, domain.ErrEmptySystemPrompt):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	case errors.Is(err, domain.ErrNameAlreadyExists):
		httpsrv.JSONError(w, r, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, domain.ErrConcurrentModification):
		httpsrv.JSONError(w, r, http.StatusConflict, "CONFLICT", err.Error())
	default:
		httpsrv.JSONError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}
}

// ─── DTO conversion helpers ───

func toAgentResponse(dto *application.AgentDTO) agentResponse {
	return agentResponse{
		ID:          dto.ID,
		UserID:      dto.UserID,
		Name:        dto.Name,
		Description: dto.Description,
		Icon:        dto.Icon,
		Visibility:  int8(dto.Visibility),
		PublishedAt: dto.PublishedAt,
		CreatedAt:   dto.CreatedAt,
		UpdatedAt:   dto.UpdatedAt,
	}
}

func toAgentListItemResponse(dto *application.AgentListItemDTO) agentListItemResponse {
	return agentListItemResponse{
		ID:          dto.ID,
		UserID:      dto.UserID,
		Name:        dto.Name,
		Description: dto.Description,
		Icon:        dto.Icon,
		Visibility:  int8(dto.Visibility),
		PublishedAt: dto.PublishedAt,
		CreatedAt:   dto.CreatedAt,
		UpdatedAt:   dto.UpdatedAt,
	}
}

func toAgentVersionResponse(dto *application.AgentVersionDTO) agentVersionResponse {
	return agentVersionResponse{
		ID:               dto.ID,
		AgentID:          dto.AgentID,
		VersionNumber:    dto.VersionNumber,
		SystemPrompt:     dto.SystemPrompt,
		PluginVersionIDs: dto.PluginVersionIDs,
		CreatedAt:        dto.CreatedAt,
	}
}
```

- [ ] **Step 2: Create fx module**

Create `internal/agent/agent.go`:

```go
package agent

import (
	"go.uber.org/fx"

	"github.com/jacexh/fireman/internal/agent/application"
	"github.com/jacexh/fireman/internal/agent/infrastructure/persistence"
	handler "github.com/jacexh/fireman/internal/agent/interfaces/http"
	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
)

var Module = fx.Module(
	"domain.agent",
	fx.Provide(persistence.NewRepository),
	fx.Provide(persistence.NewAgentVersionRepository),
	fx.Provide(persistence.NewQueryRepository),
	fx.Provide(application.NewApplication),
	fx.Provide(handler.NewHandler),
	fx.Invoke(func(h *handler.Handler, srv *httpsrv.Server, cfg *config.Config) {
		h.Register(srv.Router, httpsrv.AuthRequired(&cfg.Auth))
	}),
)
```

- [ ] **Step 3: Wire agent module into main.go**

Modify `cmd/server/main.go` — add import and module:

```go
package main

import (
	"log/slog"
	"os"

	"go.uber.org/fx"

	"github.com/jacexh/fireman/internal/agent"
	"github.com/jacexh/fireman/internal/envvar"
	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/pkg/database"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
	"github.com/jacexh/fireman/internal/plugin"
	"github.com/jacexh/fireman/internal/user"
)

func main() {
	cfgPath := "configs/default.yml"
	if p := os.Getenv("FIREMAN_CONFIG"); p != "" {
		cfgPath = p
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		slog.Error("failed to load config", slog.Any("error", err))
		os.Exit(1)
	}

	app := fx.New(
		fx.Supply(cfg),
		fx.Provide(database.NewEngine),
		fx.Provide(httpsrv.NewServer),
		user.Module,
		envvar.Module,
		plugin.Module,
		agent.Module,
	)

	app.Run()
}
```

- [ ] **Step 4: Build and run tests**

```bash
go build ./... && go test ./internal/agent/...
```

Expected: build succeeds, all agent tests pass.

- [ ] **Step 5: Commit**

```bash
git add internal/agent/interfaces/ internal/agent/agent.go cmd/server/main.go
git commit -m "feat(agent): HTTP interface, fx module, wire into server"
```

---

### Task 6: Database Setup + Smoke Test

**Files:**
- No new files — uses existing SQL scripts and running server

- [ ] **Step 1: Create database tables**

Execute each SQL file against the local MySQL:

```bash
mysql -u root -pwosai1234 fireman < scripts/sql/005_create_agent.sql
mysql -u root -pwosai1234 fireman < scripts/sql/006_create_agent_version.sql
mysql -u root -pwosai1234 fireman < scripts/sql/007_create_agent_version_plugin.sql
```

Expected: no errors.

- [ ] **Step 2: Start server**

```bash
go run cmd/server/main.go &
sleep 2
```

Expected: server starts on port 8080.

- [ ] **Step 3: Login to get JWT token**

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"test1234"}' | jq -r '.data.token')
echo $TOKEN
```

Expected: a valid JWT token string (use a previously registered user, or register one first).

- [ ] **Step 4: Create an agent**

```bash
curl -s -X POST http://localhost:8080/api/v1/agents \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"name":"Code Assistant","description":"A helpful coding agent","icon":"🤖"}' | jq .
```

Expected: `201 Created` with agent data including `id`, `visibility: 0`, `publishedAt: 0`, non-zero `createdAt`/`updatedAt`.

- [ ] **Step 5: List agents**

```bash
curl -s http://localhost:8080/api/v1/agents \
  -H "Authorization: Bearer $TOKEN" | jq .
```

Expected: array containing the created agent.

- [ ] **Step 6: Create an agent version**

```bash
AGENT_ID=<id from step 4>
curl -s -X POST http://localhost:8080/api/v1/agents/$AGENT_ID/versions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"systemPrompt":"You are a helpful coding assistant. Write clean, tested code.","pluginVersionIds":[]}' | jq .
```

Expected: `201 Created` with `versionNumber: 1`, `systemPrompt` populated, `pluginVersionIds: []`.

- [ ] **Step 7: List agent versions**

```bash
curl -s http://localhost:8080/api/v1/agents/$AGENT_ID/versions \
  -H "Authorization: Bearer $TOKEN" | jq .
```

Expected: array with the created version.

- [ ] **Step 8: Update visibility (publish)**

```bash
curl -s -X PUT http://localhost:8080/api/v1/agents/$AGENT_ID/visibility \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"visibility":1}' -w "\n%{http_code}\n"
```

Expected: `204 No Content`.

- [ ] **Step 9: Verify publish — get agent detail**

```bash
curl -s http://localhost:8080/api/v1/agents/$AGENT_ID \
  -H "Authorization: Bearer $TOKEN" | jq .
```

Expected: `visibility: 1`, `publishedAt` > 0.

- [ ] **Step 10: Delete agent**

```bash
curl -s -X DELETE http://localhost:8080/api/v1/agents/$AGENT_ID \
  -H "Authorization: Bearer $TOKEN" -w "\n%{http_code}\n"
```

Expected: `204 No Content`.

- [ ] **Step 11: Verify delete**

```bash
curl -s http://localhost:8080/api/v1/agents/$AGENT_ID \
  -H "Authorization: Bearer $TOKEN" | jq .
```

Expected: `404 Not Found`.

- [ ] **Step 12: Stop server and commit (if any fixes were needed)**

```bash
kill %1
```

---

## REST API Summary

| Method | Path | Description |
|--------|------|-------------|
| GET    | /api/v1/agents | List user's agents (cursor pagination) |
| POST   | /api/v1/agents | Create agent |
| GET    | /api/v1/agents/:id | Get agent detail |
| PUT    | /api/v1/agents/:id | Update agent name/description/icon |
| DELETE | /api/v1/agents/:id | Soft-delete agent |
| POST   | /api/v1/agents/:id/versions | Create agent version (system prompt + plugin bindings) |
| GET    | /api/v1/agents/:id/versions | List agent versions |
| PUT    | /api/v1/agents/:id/visibility | Toggle private/public |
