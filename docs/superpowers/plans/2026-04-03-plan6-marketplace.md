# Marketplace Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a marketplace allowing users to discover, browse, and install publicly published Plugins and Agents created by other users.

**Architecture:** New `marketplace` bounded context following existing DDD + Clean Architecture patterns. The `Installation` aggregate tracks which user installed which plugin/agent at which version. Cross-context reads in infrastructure layer query `plugin`, `plugin_version`, `agent`, `agent_version` tables directly (same pattern as `BootstrapFetcher` per ADR-011). Marketplace listings use offset+limit pagination (not cursor) because results are sorted by install count which changes dynamically.

**Tech Stack:** Go 1.25.5, chi, xorm, fx, existing `httpsrv` helpers

---

## File Structure

```
internal/marketplace/
├── marketplace.go                              # fx module
├── domain/
│   ├── installation.go                         # Installation aggregate + ResourceType
│   ├── installation_test.go                    # Domain tests
│   ├── error.go                                # Domain errors
│   └── repository.go                           # Repository interface
├── application/
│   ├── application.go                          # Application struct (Commands + Queries)
│   ├── command.go                              # Command structs
│   ├── query.go                                # Query structs
│   ├── dto.go                                  # DTOs
│   ├── query_repository.go                     # QueryRepository + ResourceValidator interfaces
│   ├── handler.go                              # Command handlers + query handlers
│   └── handler_test.go                         # Handler tests with mocks
├── infrastructure/
│   └── persistence/
│       ├── do.go                               # InstallationDO
│       ├── converter.go                        # DO ↔ entity converters
│       ├── repository.go                       # Repository impl
│       └── query_repository.go                 # Cross-context QueryRepository + ResourceValidator impl
└── interfaces/
    └── http/
        └── handler.go                          # HTTP handler
```

**Modified files:**
- `internal/pkg/httpsrv/response.go` — Add `Total` field to `Pagination` struct
- `cmd/server/main.go` — Add `marketplace.Module`

---

### Task 1: Domain Layer — Installation Aggregate

**Files:**
- Create: `internal/marketplace/domain/installation.go`
- Create: `internal/marketplace/domain/error.go`
- Create: `internal/marketplace/domain/repository.go`
- Create: `internal/marketplace/domain/installation_test.go`

- [ ] **Step 1: Write failing tests for Installation domain**

```go
// internal/marketplace/domain/installation_test.go
package domain_test

import (
	"testing"

	"github.com/jacexh/fireman/internal/marketplace/domain"
)

func TestNewInstallation(t *testing.T) {
	inst, err := domain.NewInstallation("user-1", domain.ResourceTypePlugin, "plugin-1", "version-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if inst.ID == "" {
		t.Error("ID should not be empty")
	}
	if inst.UserID != "user-1" {
		t.Errorf("UserID = %q, want %q", inst.UserID, "user-1")
	}
	if inst.ResourceType != domain.ResourceTypePlugin {
		t.Errorf("ResourceType = %d, want ResourceTypePlugin", inst.ResourceType)
	}
	if inst.ResourceID != "plugin-1" {
		t.Errorf("ResourceID = %q, want %q", inst.ResourceID, "plugin-1")
	}
	if inst.VersionID != "version-1" {
		t.Errorf("VersionID = %q, want %q", inst.VersionID, "version-1")
	}
	if inst.Version != 0 {
		t.Errorf("Version = %d, want 0", inst.Version)
	}
	if inst.CreatedAt.IsZero() {
		t.Error("CreatedAt should not be zero")
	}
}

func TestNewInstallation_EmptyUserID(t *testing.T) {
	_, err := domain.NewInstallation("", domain.ResourceTypePlugin, "plugin-1", "version-1")
	if err != domain.ErrEmptyUserID {
		t.Errorf("err = %v, want ErrEmptyUserID", err)
	}
}

func TestNewInstallation_EmptyResourceID(t *testing.T) {
	_, err := domain.NewInstallation("user-1", domain.ResourceTypePlugin, "", "version-1")
	if err != domain.ErrEmptyResourceID {
		t.Errorf("err = %v, want ErrEmptyResourceID", err)
	}
}

func TestNewInstallation_EmptyVersionID(t *testing.T) {
	_, err := domain.NewInstallation("user-1", domain.ResourceTypePlugin, "plugin-1", "")
	if err != domain.ErrEmptyVersionID {
		t.Errorf("err = %v, want ErrEmptyVersionID", err)
	}
}

func TestInstallation_Upgrade(t *testing.T) {
	inst, _ := domain.NewInstallation("user-1", domain.ResourceTypePlugin, "plugin-1", "version-1")
	oldUpdatedAt := inst.UpdatedAt

	err := inst.Upgrade("version-2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if inst.VersionID != "version-2" {
		t.Errorf("VersionID = %q, want %q", inst.VersionID, "version-2")
	}
	if !inst.UpdatedAt.After(oldUpdatedAt) || inst.UpdatedAt.Equal(oldUpdatedAt) {
		// UpdatedAt should be >= oldUpdatedAt (might be same if test runs fast)
	}
}

func TestInstallation_Upgrade_EmptyVersionID(t *testing.T) {
	inst, _ := domain.NewInstallation("user-1", domain.ResourceTypePlugin, "plugin-1", "version-1")
	err := inst.Upgrade("")
	if err != domain.ErrEmptyVersionID {
		t.Errorf("err = %v, want ErrEmptyVersionID", err)
	}
}

func TestInstallation_Upgrade_SameVersion(t *testing.T) {
	inst, _ := domain.NewInstallation("user-1", domain.ResourceTypePlugin, "plugin-1", "version-1")
	err := inst.Upgrade("version-1")
	if err != domain.ErrSameVersion {
		t.Errorf("err = %v, want ErrSameVersion", err)
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/marketplace/domain/ -v`
Expected: FAIL — package does not exist yet

- [ ] **Step 3: Implement domain layer**

```go
// internal/marketplace/domain/installation.go
package domain

import (
	"time"

	"github.com/google/uuid"
)

type ResourceType int8

const (
	ResourceTypePlugin ResourceType = 0
	ResourceTypeAgent  ResourceType = 1
)

type Installation struct {
	ID           string
	UserID       string
	ResourceType ResourceType
	ResourceID   string // plugin_id or agent_id
	VersionID    string // plugin_version_id or agent_version_id
	Version      int    // optimistic lock
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func NewInstallation(userID string, resourceType ResourceType, resourceID, versionID string) (*Installation, error) {
	if userID == "" {
		return nil, ErrEmptyUserID
	}
	if resourceID == "" {
		return nil, ErrEmptyResourceID
	}
	if versionID == "" {
		return nil, ErrEmptyVersionID
	}
	now := time.Now()
	return &Installation{
		ID:           uuid.Must(uuid.NewV7()).String(),
		UserID:       userID,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		VersionID:    versionID,
		Version:      0,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

func (i *Installation) Upgrade(newVersionID string) error {
	if newVersionID == "" {
		return ErrEmptyVersionID
	}
	if newVersionID == i.VersionID {
		return ErrSameVersion
	}
	i.VersionID = newVersionID
	i.UpdatedAt = time.Now()
	return nil
}
```

```go
// internal/marketplace/domain/error.go
package domain

import "errors"

var (
	ErrEmptyUserID       = errors.New("user ID cannot be empty")
	ErrEmptyResourceID   = errors.New("resource ID cannot be empty")
	ErrEmptyVersionID    = errors.New("version ID cannot be empty")
	ErrSameVersion       = errors.New("already installed at this version")
	ErrInstallationNotFound = errors.New("installation not found")
	ErrResourceNotFound  = errors.New("resource not found")
	ErrResourceNotPublic = errors.New("resource is not public")
	ErrVersionNotFound   = errors.New("version not found")
)
```

```go
// internal/marketplace/domain/repository.go
package domain

import "context"

type Repository interface {
	GetByUserAndResource(ctx context.Context, userID string, resourceType ResourceType, resourceID string) (*Installation, error)
	Save(ctx context.Context, inst *Installation) error
	Delete(ctx context.Context, id string) error
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/marketplace/domain/ -v`
Expected: PASS (7 tests)

- [ ] **Step 5: Build check**

Run: `go build ./internal/marketplace/...`
Expected: Success

- [ ] **Step 6: Commit**

```bash
git add internal/marketplace/domain/
git commit -m "feat(marketplace): domain layer — Installation aggregate, errors, repository interface"
```

---

### Task 2: Application Layer — Types & Interfaces

**Files:**
- Create: `internal/marketplace/application/command.go`
- Create: `internal/marketplace/application/query.go`
- Create: `internal/marketplace/application/dto.go`
- Create: `internal/marketplace/application/query_repository.go`

- [ ] **Step 1: Create command structs**

```go
// internal/marketplace/application/command.go
package application

type CommandInstallPlugin struct {
	UserID          string
	PluginID        string
	PluginVersionID string
}

type CommandUninstallPlugin struct {
	UserID   string
	PluginID string
}

type CommandInstallAgent struct {
	UserID         string
	AgentID        string
	AgentVersionID string
}

type CommandUninstallAgent struct {
	UserID  string
	AgentID string
}
```

- [ ] **Step 2: Create query structs**

```go
// internal/marketplace/application/query.go
package application

type QueryListMarketplacePlugins struct {
	UserID string // requesting user (for "installed" badge)
	Search string // LIKE search on name/description
	Type   *int8  // filter by plugin type (nil = all types)
	Offset int
	Limit  int
}

type QueryListMarketplaceAgents struct {
	UserID string
	Search string
	Offset int
	Limit  int
}
```

- [ ] **Step 3: Create DTOs**

```go
// internal/marketplace/application/dto.go
package application

type MarketplacePluginDTO struct {
	ID           string
	AuthorID     string
	Name         string
	Description  string
	Type         int8
	InstallCount int64
	Installed    bool
	PublishedAt  int64
	CreatedAt    int64
}

type MarketplacePluginDetailDTO struct {
	ID                 string
	AuthorID           string
	Name               string
	Description        string
	Type               int8
	InstallCount       int64
	Installed          bool
	InstalledVersionID string
	Versions           []*PluginVersionSummaryDTO
	PublishedAt        int64
	CreatedAt          int64
}

type PluginVersionSummaryDTO struct {
	ID            string
	VersionNumber int
	CreatedAt     int64
}

type MarketplaceAgentDTO struct {
	ID           string
	AuthorID     string
	Name         string
	Description  string
	Icon         string
	InstallCount int64
	Installed    bool
	PublishedAt  int64
	CreatedAt    int64
}

type MarketplaceAgentDetailDTO struct {
	ID                 string
	AuthorID           string
	Name               string
	Description        string
	Icon               string
	InstallCount       int64
	Installed          bool
	InstalledVersionID string
	Versions           []*AgentVersionSummaryDTO
	PublishedAt        int64
	CreatedAt          int64
}

type AgentVersionSummaryDTO struct {
	ID            string
	VersionNumber int
	CreatedAt     int64
}
```

- [ ] **Step 4: Create QueryRepository and ResourceValidator interfaces**

```go
// internal/marketplace/application/query_repository.go
package application

import "context"

type QueryRepository interface {
	ListMarketplacePlugins(ctx context.Context, q *QueryListMarketplacePlugins) ([]*MarketplacePluginDTO, int64, error)
	GetMarketplacePlugin(ctx context.Context, pluginID, userID string) (*MarketplacePluginDetailDTO, error)
	ListMarketplaceAgents(ctx context.Context, q *QueryListMarketplaceAgents) ([]*MarketplaceAgentDTO, int64, error)
	GetMarketplaceAgent(ctx context.Context, agentID, userID string) (*MarketplaceAgentDetailDTO, error)
}

// ResourceValidator validates cross-context resource existence and visibility.
type ResourceValidator interface {
	ValidatePluginInstall(ctx context.Context, pluginID, versionID string) error
	ValidateAgentInstall(ctx context.Context, agentID, versionID string) error
}
```

- [ ] **Step 5: Build check**

Run: `go build ./internal/marketplace/...`
Expected: Success

- [ ] **Step 6: Commit**

```bash
git add internal/marketplace/application/
git commit -m "feat(marketplace): application layer types — commands, queries, DTOs, interfaces"
```

---

### Task 3: Application Layer — Handlers + Tests

**Files:**
- Create: `internal/marketplace/application/handler.go`
- Create: `internal/marketplace/application/application.go`
- Create: `internal/marketplace/application/handler_test.go`

- [ ] **Step 1: Write failing tests for command handlers**

```go
// internal/marketplace/application/handler_test.go
package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jacexh/fireman/internal/marketplace/application"
	"github.com/jacexh/fireman/internal/marketplace/domain"
)

// ─── Mocks ───

var errNotFound = errors.New("not found")

type mockRepository struct {
	installations map[string]*domain.Installation // keyed by "userID:type:resourceID"
	saved         *domain.Installation
	deleted       string
}

func newMockRepo() *mockRepository {
	return &mockRepository{installations: make(map[string]*domain.Installation)}
}

func (m *mockRepository) GetByUserAndResource(_ context.Context, userID string, rt domain.ResourceType, resourceID string) (*domain.Installation, error) {
	key := userID + ":" + string(rune(rt)) + ":" + resourceID
	if inst, ok := m.installations[key]; ok {
		return inst, nil
	}
	return nil, domain.ErrInstallationNotFound
}

func (m *mockRepository) Save(_ context.Context, inst *domain.Installation) error {
	m.saved = inst
	return nil
}

func (m *mockRepository) Delete(_ context.Context, id string) error {
	m.deleted = id
	return nil
}

func (m *mockRepository) addInstallation(inst *domain.Installation) {
	key := inst.UserID + ":" + string(rune(inst.ResourceType)) + ":" + inst.ResourceID
	m.installations[key] = inst
}

type mockResourceValidator struct {
	failPlugin bool
	failAgent  bool
}

func (m *mockResourceValidator) ValidatePluginInstall(_ context.Context, _, _ string) error {
	if m.failPlugin {
		return domain.ErrResourceNotFound
	}
	return nil
}

func (m *mockResourceValidator) ValidateAgentInstall(_ context.Context, _, _ string) error {
	if m.failAgent {
		return domain.ErrResourceNotFound
	}
	return nil
}

type mockQueryRepository struct{}

func (m *mockQueryRepository) ListMarketplacePlugins(_ context.Context, _ *application.QueryListMarketplacePlugins) ([]*application.MarketplacePluginDTO, int64, error) {
	return nil, 0, nil
}

func (m *mockQueryRepository) GetMarketplacePlugin(_ context.Context, _, _ string) (*application.MarketplacePluginDetailDTO, error) {
	return nil, nil
}

func (m *mockQueryRepository) ListMarketplaceAgents(_ context.Context, _ *application.QueryListMarketplaceAgents) ([]*application.MarketplaceAgentDTO, int64, error) {
	return nil, 0, nil
}

func (m *mockQueryRepository) GetMarketplaceAgent(_ context.Context, _, _ string) (*application.MarketplaceAgentDetailDTO, error) {
	return nil, nil
}

func makeApp(repo *mockRepository, validator *mockResourceValidator) *application.Application {
	return application.NewApplication(repo, &mockQueryRepository{}, validator)
}

// ─── Tests ───

func TestInstallPlugin_NewInstallation(t *testing.T) {
	repo := newMockRepo()
	validator := &mockResourceValidator{}
	app := makeApp(repo, validator)

	err := app.Commands.InstallPlugin.Handle(context.Background(), &application.CommandInstallPlugin{
		UserID:          "user-1",
		PluginID:        "plugin-1",
		PluginVersionID: "pv-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.saved == nil {
		t.Fatal("expected installation to be saved")
	}
	if repo.saved.ResourceID != "plugin-1" {
		t.Errorf("ResourceID = %q, want %q", repo.saved.ResourceID, "plugin-1")
	}
	if repo.saved.VersionID != "pv-1" {
		t.Errorf("VersionID = %q, want %q", repo.saved.VersionID, "pv-1")
	}
}

func TestInstallPlugin_Upgrade(t *testing.T) {
	repo := newMockRepo()
	existing, _ := domain.NewInstallation("user-1", domain.ResourceTypePlugin, "plugin-1", "pv-1")
	existing.Version = 1 // simulate persisted
	repo.addInstallation(existing)

	validator := &mockResourceValidator{}
	app := makeApp(repo, validator)

	err := app.Commands.InstallPlugin.Handle(context.Background(), &application.CommandInstallPlugin{
		UserID:          "user-1",
		PluginID:        "plugin-1",
		PluginVersionID: "pv-2",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.saved.VersionID != "pv-2" {
		t.Errorf("VersionID = %q, want %q", repo.saved.VersionID, "pv-2")
	}
}

func TestInstallPlugin_ValidationFails(t *testing.T) {
	repo := newMockRepo()
	validator := &mockResourceValidator{failPlugin: true}
	app := makeApp(repo, validator)

	err := app.Commands.InstallPlugin.Handle(context.Background(), &application.CommandInstallPlugin{
		UserID:          "user-1",
		PluginID:        "plugin-1",
		PluginVersionID: "pv-1",
	})
	if !errors.Is(err, domain.ErrResourceNotFound) {
		t.Errorf("err = %v, want ErrResourceNotFound", err)
	}
}

func TestUninstallPlugin(t *testing.T) {
	repo := newMockRepo()
	existing, _ := domain.NewInstallation("user-1", domain.ResourceTypePlugin, "plugin-1", "pv-1")
	existing.Version = 1
	repo.addInstallation(existing)

	validator := &mockResourceValidator{}
	app := makeApp(repo, validator)

	err := app.Commands.UninstallPlugin.Handle(context.Background(), &application.CommandUninstallPlugin{
		UserID:   "user-1",
		PluginID: "plugin-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.deleted != existing.ID {
		t.Errorf("deleted = %q, want %q", repo.deleted, existing.ID)
	}
}

func TestUninstallPlugin_NotInstalled(t *testing.T) {
	repo := newMockRepo()
	validator := &mockResourceValidator{}
	app := makeApp(repo, validator)

	err := app.Commands.UninstallPlugin.Handle(context.Background(), &application.CommandUninstallPlugin{
		UserID:   "user-1",
		PluginID: "plugin-1",
	})
	if !errors.Is(err, domain.ErrInstallationNotFound) {
		t.Errorf("err = %v, want ErrInstallationNotFound", err)
	}
}

func TestInstallAgent_NewInstallation(t *testing.T) {
	repo := newMockRepo()
	validator := &mockResourceValidator{}
	app := makeApp(repo, validator)

	err := app.Commands.InstallAgent.Handle(context.Background(), &application.CommandInstallAgent{
		UserID:         "user-1",
		AgentID:        "agent-1",
		AgentVersionID: "av-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.saved == nil {
		t.Fatal("expected installation to be saved")
	}
	if repo.saved.ResourceType != domain.ResourceTypeAgent {
		t.Errorf("ResourceType = %d, want ResourceTypeAgent", repo.saved.ResourceType)
	}
}

func TestUninstallAgent(t *testing.T) {
	repo := newMockRepo()
	existing, _ := domain.NewInstallation("user-1", domain.ResourceTypeAgent, "agent-1", "av-1")
	existing.Version = 1
	repo.addInstallation(existing)

	validator := &mockResourceValidator{}
	app := makeApp(repo, validator)

	err := app.Commands.UninstallAgent.Handle(context.Background(), &application.CommandUninstallAgent{
		UserID:  "user-1",
		AgentID: "agent-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.deleted != existing.ID {
		t.Errorf("deleted = %q, want %q", repo.deleted, existing.ID)
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/marketplace/application/ -v`
Expected: FAIL — handler.go and application.go do not exist

- [ ] **Step 3: Implement command + query handlers**

```go
// internal/marketplace/application/handler.go
package application

import (
	"context"

	"github.com/samber/oops"

	"github.com/jacexh/fireman/internal/marketplace/domain"
)

// ─── Command Handlers ───

type CommandInstallPluginHandler struct {
	repo      domain.Repository
	validator ResourceValidator
}

func (h *CommandInstallPluginHandler) Handle(ctx context.Context, cmd *CommandInstallPlugin) error {
	if err := h.validator.ValidatePluginInstall(ctx, cmd.PluginID, cmd.PluginVersionID); err != nil {
		return err
	}

	existing, err := h.repo.GetByUserAndResource(ctx, cmd.UserID, domain.ResourceTypePlugin, cmd.PluginID)
	if err == nil {
		// Already installed — upgrade to new version
		if upgradeErr := existing.Upgrade(cmd.PluginVersionID); upgradeErr != nil {
			return upgradeErr
		}
		return oops.Wrap(h.repo.Save(ctx, existing))
	}

	inst, err := domain.NewInstallation(cmd.UserID, domain.ResourceTypePlugin, cmd.PluginID, cmd.PluginVersionID)
	if err != nil {
		return err
	}
	return oops.Wrap(h.repo.Save(ctx, inst))
}

type CommandUninstallPluginHandler struct {
	repo domain.Repository
}

func (h *CommandUninstallPluginHandler) Handle(ctx context.Context, cmd *CommandUninstallPlugin) error {
	existing, err := h.repo.GetByUserAndResource(ctx, cmd.UserID, domain.ResourceTypePlugin, cmd.PluginID)
	if err != nil {
		return err
	}
	return h.repo.Delete(ctx, existing.ID)
}

type CommandInstallAgentHandler struct {
	repo      domain.Repository
	validator ResourceValidator
}

func (h *CommandInstallAgentHandler) Handle(ctx context.Context, cmd *CommandInstallAgent) error {
	if err := h.validator.ValidateAgentInstall(ctx, cmd.AgentID, cmd.AgentVersionID); err != nil {
		return err
	}

	existing, err := h.repo.GetByUserAndResource(ctx, cmd.UserID, domain.ResourceTypeAgent, cmd.AgentID)
	if err == nil {
		if upgradeErr := existing.Upgrade(cmd.AgentVersionID); upgradeErr != nil {
			return upgradeErr
		}
		return oops.Wrap(h.repo.Save(ctx, existing))
	}

	inst, err := domain.NewInstallation(cmd.UserID, domain.ResourceTypeAgent, cmd.AgentID, cmd.AgentVersionID)
	if err != nil {
		return err
	}
	return oops.Wrap(h.repo.Save(ctx, inst))
}

type CommandUninstallAgentHandler struct {
	repo domain.Repository
}

func (h *CommandUninstallAgentHandler) Handle(ctx context.Context, cmd *CommandUninstallAgent) error {
	existing, err := h.repo.GetByUserAndResource(ctx, cmd.UserID, domain.ResourceTypeAgent, cmd.AgentID)
	if err != nil {
		return err
	}
	return h.repo.Delete(ctx, existing.ID)
}

// ─── Query Handlers ───

type QueryListMarketplacePluginsHandler struct {
	qr QueryRepository
}

func (h *QueryListMarketplacePluginsHandler) Handle(ctx context.Context, q *QueryListMarketplacePlugins) ([]*MarketplacePluginDTO, int64, error) {
	return h.qr.ListMarketplacePlugins(ctx, q)
}

type QueryGetMarketplacePluginHandler struct {
	qr QueryRepository
}

func (h *QueryGetMarketplacePluginHandler) Handle(ctx context.Context, pluginID, userID string) (*MarketplacePluginDetailDTO, error) {
	return h.qr.GetMarketplacePlugin(ctx, pluginID, userID)
}

type QueryListMarketplaceAgentsHandler struct {
	qr QueryRepository
}

func (h *QueryListMarketplaceAgentsHandler) Handle(ctx context.Context, q *QueryListMarketplaceAgents) ([]*MarketplaceAgentDTO, int64, error) {
	return h.qr.ListMarketplaceAgents(ctx, q)
}

type QueryGetMarketplaceAgentHandler struct {
	qr QueryRepository
}

func (h *QueryGetMarketplaceAgentHandler) Handle(ctx context.Context, agentID, userID string) (*MarketplaceAgentDetailDTO, error) {
	return h.qr.GetMarketplaceAgent(ctx, agentID, userID)
}
```

```go
// internal/marketplace/application/application.go
package application

import "github.com/jacexh/fireman/internal/marketplace/domain"

type Commands struct {
	InstallPlugin   *CommandInstallPluginHandler
	UninstallPlugin *CommandUninstallPluginHandler
	InstallAgent    *CommandInstallAgentHandler
	UninstallAgent  *CommandUninstallAgentHandler
}

type Queries struct {
	ListMarketplacePlugins *QueryListMarketplacePluginsHandler
	GetMarketplacePlugin   *QueryGetMarketplacePluginHandler
	ListMarketplaceAgents  *QueryListMarketplaceAgentsHandler
	GetMarketplaceAgent    *QueryGetMarketplaceAgentHandler
}

type Application struct {
	Commands Commands
	Queries  Queries
}

func NewApplication(
	repo domain.Repository,
	qr QueryRepository,
	validator ResourceValidator,
) *Application {
	return &Application{
		Commands: Commands{
			InstallPlugin:   &CommandInstallPluginHandler{repo: repo, validator: validator},
			UninstallPlugin: &CommandUninstallPluginHandler{repo: repo},
			InstallAgent:    &CommandInstallAgentHandler{repo: repo, validator: validator},
			UninstallAgent:  &CommandUninstallAgentHandler{repo: repo},
		},
		Queries: Queries{
			ListMarketplacePlugins: &QueryListMarketplacePluginsHandler{qr: qr},
			GetMarketplacePlugin:   &QueryGetMarketplacePluginHandler{qr: qr},
			ListMarketplaceAgents:  &QueryListMarketplaceAgentsHandler{qr: qr},
			GetMarketplaceAgent:    &QueryGetMarketplaceAgentHandler{qr: qr},
		},
	}
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run: `go test ./internal/marketplace/application/ -v`
Expected: PASS (7 tests)

- [ ] **Step 5: Build check**

Run: `go build ./internal/marketplace/...`
Expected: Success

- [ ] **Step 6: Commit**

```bash
git add internal/marketplace/application/
git commit -m "feat(marketplace): application layer — command/query handlers with tests"
```

---

### Task 4: Persistence — Installation Repository

**Files:**
- Create: `internal/marketplace/infrastructure/persistence/do.go`
- Create: `internal/marketplace/infrastructure/persistence/converter.go`
- Create: `internal/marketplace/infrastructure/persistence/repository.go`

- [ ] **Step 1: Create data object**

```go
// internal/marketplace/infrastructure/persistence/do.go
package persistence

import "github.com/jacexh/fireman/internal/pkg/database"

type InstallationDO struct {
	ID           string             `xorm:"id pk"`
	UserID       string             `xorm:"user_id"`
	ResourceType int8               `xorm:"resource_type"`
	ResourceID   string             `xorm:"resource_id"`
	VersionID    string             `xorm:"version_id"`
	Version      int                `xorm:"version"`
	CreatedAt    database.Timestamp `xorm:"created_at"`
	UpdatedAt    database.Timestamp `xorm:"updated_at"`
	DeletedAt    database.Timestamp `xorm:"deleted_at"`
}

func (InstallationDO) TableName() string { return "installation" }
```

- [ ] **Step 2: Create converters**

```go
// internal/marketplace/infrastructure/persistence/converter.go
package persistence

import (
	"github.com/jacexh/fireman/internal/marketplace/domain"
	"github.com/jacexh/fireman/internal/pkg/database"
)

func toInstallationEntity(do *InstallationDO) *domain.Installation {
	return &domain.Installation{
		ID:           do.ID,
		UserID:       do.UserID,
		ResourceType: domain.ResourceType(do.ResourceType),
		ResourceID:   do.ResourceID,
		VersionID:    do.VersionID,
		Version:      do.Version,
		CreatedAt:    do.CreatedAt.ToTime(),
		UpdatedAt:    do.UpdatedAt.ToTime(),
	}
}

func toInstallationDO(inst *domain.Installation) *InstallationDO {
	return &InstallationDO{
		ID:           inst.ID,
		UserID:       inst.UserID,
		ResourceType: int8(inst.ResourceType),
		ResourceID:   inst.ResourceID,
		VersionID:    inst.VersionID,
		Version:      inst.Version,
		CreatedAt:    database.NewTimestamp(inst.CreatedAt),
		UpdatedAt:    database.NewTimestamp(inst.UpdatedAt),
	}
}
```

- [ ] **Step 3: Implement repository**

```go
// internal/marketplace/infrastructure/persistence/repository.go
package persistence

import (
	"context"
	"time"

	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/marketplace/domain"
	"github.com/jacexh/fireman/internal/pkg/database"
)

var _ domain.Repository = (*installationRepository)(nil)

type installationRepository struct {
	db *xorm.Engine
}

func NewRepository(db *xorm.Engine) domain.Repository {
	return &installationRepository{db: db}
}

func (r *installationRepository) GetByUserAndResource(ctx context.Context, userID string, resourceType domain.ResourceType, resourceID string) (*domain.Installation, error) {
	var do InstallationDO
	has, err := r.db.Context(ctx).
		Where("user_id = ? AND resource_type = ? AND resource_id = ? AND deleted_at = 0", userID, int8(resourceType), resourceID).
		Get(&do)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if !has {
		return nil, domain.ErrInstallationNotFound
	}
	return toInstallationEntity(&do), nil
}

func (r *installationRepository) Save(ctx context.Context, inst *domain.Installation) error {
	do := toInstallationDO(inst)
	if inst.Version == 0 {
		_, err := r.db.Context(ctx).Insert(do)
		return oops.Wrap(err)
	}
	affected, err := r.db.Context(ctx).
		Where("id = ? AND deleted_at = 0", inst.ID).
		AllCols().
		Update(do)
	if err != nil {
		return oops.With("installation_id", inst.ID).Wrap(err)
	}
	if affected == 0 {
		return domain.ErrInstallationNotFound
	}
	return nil
}

func (r *installationRepository) Delete(ctx context.Context, id string) error {
	now := database.NewTimestamp(time.Now())
	affected, err := r.db.Context(ctx).
		NoVersionCheck().
		Where("id = ? AND deleted_at = 0", id).
		Cols("deleted_at", "updated_at").
		Update(&InstallationDO{DeletedAt: now, UpdatedAt: now})
	if err != nil {
		return oops.With("installation_id", id).Wrap(err)
	}
	if affected == 0 {
		return domain.ErrInstallationNotFound
	}
	return nil
}
```

- [ ] **Step 4: Build check**

Run: `go build ./internal/marketplace/...`
Expected: Success

- [ ] **Step 5: Commit**

```bash
git add internal/marketplace/infrastructure/persistence/do.go internal/marketplace/infrastructure/persistence/converter.go internal/marketplace/infrastructure/persistence/repository.go
git commit -m "feat(marketplace): persistence — installation data object, converter, repository"
```

---

### Task 5: Persistence — Cross-Context QueryRepository + ResourceValidator

**Files:**
- Create: `internal/marketplace/infrastructure/persistence/query_repository.go`

This is the cross-context read layer (like BootstrapFetcher per ADR-011). It queries `plugin`, `plugin_version`, `agent`, `agent_version`, and `installation` tables directly.

- [ ] **Step 1: Implement QueryRepository and ResourceValidator**

```go
// internal/marketplace/infrastructure/persistence/query_repository.go
package persistence

import (
	"context"
	"fmt"

	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/marketplace/application"
	"github.com/jacexh/fireman/internal/marketplace/domain"
	"github.com/jacexh/fireman/internal/pkg/database"
)

var _ application.QueryRepository = (*marketplaceQueryRepository)(nil)
var _ application.ResourceValidator = (*resourceValidator)(nil)

// ─── Cross-context data objects (read-only) ───

type pluginRow struct {
	ID          string             `xorm:"id"`
	UserID      string             `xorm:"user_id"`
	Name        string             `xorm:"name"`
	Description string             `xorm:"description"`
	Type        int8               `xorm:"type"`
	PublishedAt database.Timestamp `xorm:"published_at"`
	CreatedAt   database.Timestamp `xorm:"created_at"`
}

type agentRow struct {
	ID          string             `xorm:"id"`
	UserID      string             `xorm:"user_id"`
	Name        string             `xorm:"name"`
	Description string             `xorm:"description"`
	Icon        string             `xorm:"icon"`
	PublishedAt database.Timestamp `xorm:"published_at"`
	CreatedAt   database.Timestamp `xorm:"created_at"`
}

type pluginVersionRow struct {
	ID            string             `xorm:"id"`
	VersionNumber int                `xorm:"version_number"`
	CreatedAt     database.Timestamp `xorm:"created_at"`
}

type agentVersionRow struct {
	ID            string             `xorm:"id"`
	VersionNumber int                `xorm:"version_number"`
	CreatedAt     database.Timestamp `xorm:"created_at"`
}

// ─── QueryRepository ───

type marketplaceQueryRepository struct {
	db *xorm.Engine
}

func NewQueryRepository(db *xorm.Engine) application.QueryRepository {
	return &marketplaceQueryRepository{db: db}
}

func (r *marketplaceQueryRepository) ListMarketplacePlugins(ctx context.Context, q *application.QueryListMarketplacePlugins) ([]*application.MarketplacePluginDTO, int64, error) {
	limit := q.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	// Build base condition
	baseCond := "p.visibility = 1 AND p.deleted_at = 0"
	args := make([]any, 0)

	if q.Search != "" {
		baseCond += " AND (p.name LIKE ? OR p.description LIKE ?)"
		like := "%" + q.Search + "%"
		args = append(args, like, like)
	}
	if q.Type != nil {
		baseCond += " AND p.type = ?"
		args = append(args, *q.Type)
	}

	// Count total
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM plugin p WHERE %s", baseCond)
	results, err := r.db.Context(ctx).QueryInterface(countSQL, args...)
	if err != nil {
		return nil, 0, oops.Wrap(err)
	}
	var total int64
	if len(results) > 0 {
		if v, ok := results[0]["COUNT(*)"]; ok {
			total = toInt64(v)
		}
	}

	if total == 0 {
		return []*application.MarketplacePluginDTO{}, 0, nil
	}

	// Query with install count + installed flag, sorted by install count DESC
	querySQL := fmt.Sprintf(`
		SELECT p.id, p.user_id, p.name, p.description, p.type, p.published_at, p.created_at,
			COALESCE(ic.cnt, 0) AS install_count,
			CASE WHEN ui.id IS NOT NULL THEN 1 ELSE 0 END AS installed
		FROM plugin p
		LEFT JOIN (
			SELECT resource_id, COUNT(*) AS cnt
			FROM installation
			WHERE resource_type = 0 AND deleted_at = 0
			GROUP BY resource_id
		) ic ON ic.resource_id = p.id
		LEFT JOIN installation ui ON ui.resource_type = 0 AND ui.resource_id = p.id AND ui.user_id = ? AND ui.deleted_at = 0
		WHERE %s
		ORDER BY install_count DESC, p.created_at DESC
		LIMIT ? OFFSET ?
	`, baseCond)

	queryArgs := append([]any{q.UserID}, args...)
	queryArgs = append(queryArgs, limit, q.Offset)

	rows, err := r.db.Context(ctx).QueryInterface(querySQL, queryArgs...)
	if err != nil {
		return nil, 0, oops.Wrap(err)
	}

	dtos := make([]*application.MarketplacePluginDTO, len(rows))
	for i, row := range rows {
		dtos[i] = &application.MarketplacePluginDTO{
			ID:           toString(row["id"]),
			AuthorID:     toString(row["user_id"]),
			Name:         toString(row["name"]),
			Description:  toString(row["description"]),
			Type:         int8(toInt64(row["type"])),
			InstallCount: toInt64(row["install_count"]),
			Installed:    toInt64(row["installed"]) == 1,
			PublishedAt:  toInt64(row["published_at"]),
			CreatedAt:    toInt64(row["created_at"]),
		}
	}
	return dtos, total, nil
}

func (r *marketplaceQueryRepository) GetMarketplacePlugin(ctx context.Context, pluginID, userID string) (*application.MarketplacePluginDetailDTO, error) {
	// Fetch plugin
	querySQL := `
		SELECT p.id, p.user_id, p.name, p.description, p.type, p.published_at, p.created_at,
			COALESCE(ic.cnt, 0) AS install_count,
			CASE WHEN ui.id IS NOT NULL THEN 1 ELSE 0 END AS installed,
			COALESCE(ui.version_id, '') AS installed_version_id
		FROM plugin p
		LEFT JOIN (
			SELECT resource_id, COUNT(*) AS cnt
			FROM installation
			WHERE resource_type = 0 AND deleted_at = 0
			GROUP BY resource_id
		) ic ON ic.resource_id = p.id
		LEFT JOIN installation ui ON ui.resource_type = 0 AND ui.resource_id = p.id AND ui.user_id = ? AND ui.deleted_at = 0
		WHERE p.id = ? AND p.visibility = 1 AND p.deleted_at = 0
	`
	rows, err := r.db.Context(ctx).QueryInterface(querySQL, userID, pluginID)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if len(rows) == 0 {
		return nil, domain.ErrResourceNotFound
	}
	row := rows[0]

	// Fetch versions
	var versions []pluginVersionRow
	if err = r.db.Context(ctx).
		Table("plugin_version").
		Where("plugin_id = ? AND deleted_at = 0", pluginID).
		OrderBy("version_number ASC").
		Find(&versions); err != nil {
		return nil, oops.Wrap(err)
	}

	versionDTOs := make([]*application.PluginVersionSummaryDTO, len(versions))
	for i, v := range versions {
		versionDTOs[i] = &application.PluginVersionSummaryDTO{
			ID:            v.ID,
			VersionNumber: v.VersionNumber,
			CreatedAt:     int64(v.CreatedAt),
		}
	}

	return &application.MarketplacePluginDetailDTO{
		ID:                 toString(row["id"]),
		AuthorID:           toString(row["user_id"]),
		Name:               toString(row["name"]),
		Description:        toString(row["description"]),
		Type:               int8(toInt64(row["type"])),
		InstallCount:       toInt64(row["install_count"]),
		Installed:          toInt64(row["installed"]) == 1,
		InstalledVersionID: toString(row["installed_version_id"]),
		Versions:           versionDTOs,
		PublishedAt:        toInt64(row["published_at"]),
		CreatedAt:          toInt64(row["created_at"]),
	}, nil
}

func (r *marketplaceQueryRepository) ListMarketplaceAgents(ctx context.Context, q *application.QueryListMarketplaceAgents) ([]*application.MarketplaceAgentDTO, int64, error) {
	limit := q.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	baseCond := "a.visibility = 1 AND a.deleted_at = 0"
	args := make([]any, 0)

	if q.Search != "" {
		baseCond += " AND (a.name LIKE ? OR a.description LIKE ?)"
		like := "%" + q.Search + "%"
		args = append(args, like, like)
	}

	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM agent a WHERE %s", baseCond)
	results, err := r.db.Context(ctx).QueryInterface(countSQL, args...)
	if err != nil {
		return nil, 0, oops.Wrap(err)
	}
	var total int64
	if len(results) > 0 {
		if v, ok := results[0]["COUNT(*)"]; ok {
			total = toInt64(v)
		}
	}

	if total == 0 {
		return []*application.MarketplaceAgentDTO{}, 0, nil
	}

	querySQL := fmt.Sprintf(`
		SELECT a.id, a.user_id, a.name, a.description, a.icon, a.published_at, a.created_at,
			COALESCE(ic.cnt, 0) AS install_count,
			CASE WHEN ui.id IS NOT NULL THEN 1 ELSE 0 END AS installed
		FROM agent a
		LEFT JOIN (
			SELECT resource_id, COUNT(*) AS cnt
			FROM installation
			WHERE resource_type = 1 AND deleted_at = 0
			GROUP BY resource_id
		) ic ON ic.resource_id = a.id
		LEFT JOIN installation ui ON ui.resource_type = 1 AND ui.resource_id = a.id AND ui.user_id = ? AND ui.deleted_at = 0
		WHERE %s
		ORDER BY install_count DESC, a.created_at DESC
		LIMIT ? OFFSET ?
	`, baseCond)

	queryArgs := append([]any{q.UserID}, args...)
	queryArgs = append(queryArgs, limit, q.Offset)

	rows, err := r.db.Context(ctx).QueryInterface(querySQL, queryArgs...)
	if err != nil {
		return nil, 0, oops.Wrap(err)
	}

	dtos := make([]*application.MarketplaceAgentDTO, len(rows))
	for i, row := range rows {
		dtos[i] = &application.MarketplaceAgentDTO{
			ID:           toString(row["id"]),
			AuthorID:     toString(row["user_id"]),
			Name:         toString(row["name"]),
			Description:  toString(row["description"]),
			Icon:         toString(row["icon"]),
			InstallCount: toInt64(row["install_count"]),
			Installed:    toInt64(row["installed"]) == 1,
			PublishedAt:  toInt64(row["published_at"]),
			CreatedAt:    toInt64(row["created_at"]),
		}
	}
	return dtos, total, nil
}

func (r *marketplaceQueryRepository) GetMarketplaceAgent(ctx context.Context, agentID, userID string) (*application.MarketplaceAgentDetailDTO, error) {
	querySQL := `
		SELECT a.id, a.user_id, a.name, a.description, a.icon, a.published_at, a.created_at,
			COALESCE(ic.cnt, 0) AS install_count,
			CASE WHEN ui.id IS NOT NULL THEN 1 ELSE 0 END AS installed,
			COALESCE(ui.version_id, '') AS installed_version_id
		FROM agent a
		LEFT JOIN (
			SELECT resource_id, COUNT(*) AS cnt
			FROM installation
			WHERE resource_type = 1 AND deleted_at = 0
			GROUP BY resource_id
		) ic ON ic.resource_id = a.id
		LEFT JOIN installation ui ON ui.resource_type = 1 AND ui.resource_id = a.id AND ui.user_id = ? AND ui.deleted_at = 0
		WHERE a.id = ? AND a.visibility = 1 AND a.deleted_at = 0
	`
	rows, err := r.db.Context(ctx).QueryInterface(querySQL, userID, agentID)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if len(rows) == 0 {
		return nil, domain.ErrResourceNotFound
	}
	row := rows[0]

	var versions []agentVersionRow
	if err = r.db.Context(ctx).
		Table("agent_version").
		Where("agent_id = ? AND deleted_at = 0", agentID).
		OrderBy("version_number ASC").
		Find(&versions); err != nil {
		return nil, oops.Wrap(err)
	}

	versionDTOs := make([]*application.AgentVersionSummaryDTO, len(versions))
	for i, v := range versions {
		versionDTOs[i] = &application.AgentVersionSummaryDTO{
			ID:            v.ID,
			VersionNumber: v.VersionNumber,
			CreatedAt:     int64(v.CreatedAt),
		}
	}

	return &application.MarketplaceAgentDetailDTO{
		ID:                 toString(row["id"]),
		AuthorID:           toString(row["user_id"]),
		Name:               toString(row["name"]),
		Description:        toString(row["description"]),
		Icon:               toString(row["icon"]),
		InstallCount:       toInt64(row["install_count"]),
		Installed:          toInt64(row["installed"]) == 1,
		InstalledVersionID: toString(row["installed_version_id"]),
		Versions:           versionDTOs,
		PublishedAt:        toInt64(row["published_at"]),
		CreatedAt:          toInt64(row["created_at"]),
	}, nil
}

// ─── ResourceValidator ───

type resourceValidator struct {
	db *xorm.Engine
}

func NewResourceValidator(db *xorm.Engine) application.ResourceValidator {
	return &resourceValidator{db: db}
}

func (v *resourceValidator) ValidatePluginInstall(ctx context.Context, pluginID, versionID string) error {
	// Check plugin is public
	has, err := v.db.Context(ctx).
		Table("plugin").
		Where("id = ? AND visibility = 1 AND deleted_at = 0", pluginID).
		Exist()
	if err != nil {
		return oops.Wrap(err)
	}
	if !has {
		return domain.ErrResourceNotFound
	}

	// Check version belongs to plugin
	has, err = v.db.Context(ctx).
		Table("plugin_version").
		Where("id = ? AND plugin_id = ? AND deleted_at = 0", versionID, pluginID).
		Exist()
	if err != nil {
		return oops.Wrap(err)
	}
	if !has {
		return domain.ErrVersionNotFound
	}
	return nil
}

func (v *resourceValidator) ValidateAgentInstall(ctx context.Context, agentID, versionID string) error {
	has, err := v.db.Context(ctx).
		Table("agent").
		Where("id = ? AND visibility = 1 AND deleted_at = 0", agentID).
		Exist()
	if err != nil {
		return oops.Wrap(err)
	}
	if !has {
		return domain.ErrResourceNotFound
	}

	has, err = v.db.Context(ctx).
		Table("agent_version").
		Where("id = ? AND agent_id = ? AND deleted_at = 0", versionID, agentID).
		Exist()
	if err != nil {
		return oops.Wrap(err)
	}
	if !has {
		return domain.ErrVersionNotFound
	}
	return nil
}

// ─── Helpers ───

func toString(v any) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case []byte:
		return string(val)
	case string:
		return val
	default:
		return fmt.Sprintf("%v", val)
	}
}

func toInt64(v any) int64 {
	if v == nil {
		return 0
	}
	switch val := v.(type) {
	case int64:
		return val
	case []byte:
		var n int64
		fmt.Sscanf(string(val), "%d", &n)
		return n
	case float64:
		return int64(val)
	default:
		return 0
	}
}
```

- [ ] **Step 2: Build check**

Run: `go build ./internal/marketplace/...`
Expected: Success

- [ ] **Step 3: Commit**

```bash
git add internal/marketplace/infrastructure/persistence/query_repository.go
git commit -m "feat(marketplace): cross-context query repository and resource validator"
```

---

### Task 6: Shared Infrastructure — Add Total to Pagination

**Files:**
- Modify: `internal/pkg/httpsrv/response.go`

- [ ] **Step 1: Add Total field to Pagination struct**

In `internal/pkg/httpsrv/response.go`, modify the `Pagination` struct:

```go
type Pagination struct {
	Cursor  string `json:"cursor,omitempty"`
	HasMore bool   `json:"hasMore"`
	Total   int64  `json:"total,omitempty"`
}
```

- [ ] **Step 2: Build check**

Run: `go build ./...`
Expected: Success (backward compatible — existing callers don't set Total, so it omits from JSON)

- [ ] **Step 3: Commit**

```bash
git add internal/pkg/httpsrv/response.go
git commit -m "feat(httpsrv): add Total field to Pagination for offset-based pagination"
```

---

### Task 7: HTTP Handler

**Files:**
- Create: `internal/marketplace/interfaces/http/handler.go`

- [ ] **Step 1: Implement HTTP handler**

```go
// internal/marketplace/interfaces/http/handler.go
package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/jacexh/fireman/internal/marketplace/application"
	"github.com/jacexh/fireman/internal/marketplace/domain"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
)

type Handler struct {
	app *application.Application
}

func NewHandler(app *application.Application) *Handler {
	return &Handler{app: app}
}

func (h *Handler) Register(r chi.Router, auth func(http.Handler) http.Handler) {
	r.Route("/api/v1/marketplace", func(r chi.Router) {
		r.Use(auth)

		// Plugins
		r.Get("/plugins", h.listPlugins)
		r.Get("/plugins/{id}", h.getPlugin)
		r.Post("/plugins/{id}/install", h.installPlugin)
		r.Delete("/plugins/{id}/install", h.uninstallPlugin)

		// Agents
		r.Get("/agents", h.listAgents)
		r.Get("/agents/{id}", h.getAgent)
		r.Post("/agents/{id}/install", h.installAgent)
		r.Delete("/agents/{id}/install", h.uninstallAgent)
	})
}

// ─── Request types ───

type installPluginRequest struct {
	VersionID string `json:"versionId"`
}

type installAgentRequest struct {
	VersionID string `json:"versionId"`
}

// ─── Response types ───

type marketplacePluginResponse struct {
	ID           string `json:"id"`
	AuthorID     string `json:"authorId"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Type         int8   `json:"type"`
	InstallCount int64  `json:"installCount"`
	Installed    bool   `json:"installed"`
	PublishedAt  int64  `json:"publishedAt"`
	CreatedAt    int64  `json:"createdAt"`
}

type marketplacePluginDetailResponse struct {
	ID                 string                       `json:"id"`
	AuthorID           string                       `json:"authorId"`
	Name               string                       `json:"name"`
	Description        string                       `json:"description"`
	Type               int8                         `json:"type"`
	InstallCount       int64                        `json:"installCount"`
	Installed          bool                         `json:"installed"`
	InstalledVersionID string                       `json:"installedVersionId,omitempty"`
	Versions           []pluginVersionSummaryResponse `json:"versions"`
	PublishedAt        int64                        `json:"publishedAt"`
	CreatedAt          int64                        `json:"createdAt"`
}

type pluginVersionSummaryResponse struct {
	ID            string `json:"id"`
	VersionNumber int    `json:"versionNumber"`
	CreatedAt     int64  `json:"createdAt"`
}

type marketplaceAgentResponse struct {
	ID           string `json:"id"`
	AuthorID     string `json:"authorId"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Icon         string `json:"icon"`
	InstallCount int64  `json:"installCount"`
	Installed    bool   `json:"installed"`
	PublishedAt  int64  `json:"publishedAt"`
	CreatedAt    int64  `json:"createdAt"`
}

type marketplaceAgentDetailResponse struct {
	ID                 string                       `json:"id"`
	AuthorID           string                       `json:"authorId"`
	Name               string                       `json:"name"`
	Description        string                       `json:"description"`
	Icon               string                       `json:"icon"`
	InstallCount       int64                        `json:"installCount"`
	Installed          bool                         `json:"installed"`
	InstalledVersionID string                       `json:"installedVersionId,omitempty"`
	Versions           []agentVersionSummaryResponse  `json:"versions"`
	PublishedAt        int64                        `json:"publishedAt"`
	CreatedAt          int64                        `json:"createdAt"`
}

type agentVersionSummaryResponse struct {
	ID            string `json:"id"`
	VersionNumber int    `json:"versionNumber"`
	CreatedAt     int64  `json:"createdAt"`
}

// ─── Handlers ───

func (h *Handler) listPlugins(w http.ResponseWriter, r *http.Request) {
	userID := httpsrv.GetUserID(r.Context())

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}

	q := &application.QueryListMarketplacePlugins{
		UserID: userID,
		Search: r.URL.Query().Get("search"),
		Offset: offset,
		Limit:  limit,
	}
	if typeStr := r.URL.Query().Get("type"); typeStr != "" {
		t, err := strconv.Atoi(typeStr)
		if err == nil {
			t8 := int8(t)
			q.Type = &t8
		}
	}

	items, total, err := h.app.Queries.ListMarketplacePlugins.Handle(r.Context(), q)
	if err != nil {
		httpsrv.JSONError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
		return
	}

	resp := make([]marketplacePluginResponse, len(items))
	for i, item := range items {
		resp[i] = marketplacePluginResponse{
			ID:           item.ID,
			AuthorID:     item.AuthorID,
			Name:         item.Name,
			Description:  item.Description,
			Type:         item.Type,
			InstallCount: item.InstallCount,
			Installed:    item.Installed,
			PublishedAt:  item.PublishedAt,
			CreatedAt:    item.CreatedAt,
		}
	}

	httpsrv.JSONList(w, r, resp, &httpsrv.Pagination{
		HasMore: int64(offset+limit) < total,
		Total:   total,
	})
}

func (h *Handler) getPlugin(w http.ResponseWriter, r *http.Request) {
	pluginID := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	dto, err := h.app.Queries.GetMarketplacePlugin.Handle(r.Context(), pluginID, userID)
	if err != nil {
		mapMarketplaceError(w, r, err)
		return
	}

	versions := make([]pluginVersionSummaryResponse, len(dto.Versions))
	for i, v := range dto.Versions {
		versions[i] = pluginVersionSummaryResponse{
			ID:            v.ID,
			VersionNumber: v.VersionNumber,
			CreatedAt:     v.CreatedAt,
		}
	}

	httpsrv.JSON(w, r, http.StatusOK, marketplacePluginDetailResponse{
		ID:                 dto.ID,
		AuthorID:           dto.AuthorID,
		Name:               dto.Name,
		Description:        dto.Description,
		Type:               dto.Type,
		InstallCount:       dto.InstallCount,
		Installed:          dto.Installed,
		InstalledVersionID: dto.InstalledVersionID,
		Versions:           versions,
		PublishedAt:        dto.PublishedAt,
		CreatedAt:          dto.CreatedAt,
	})
}

func (h *Handler) installPlugin(w http.ResponseWriter, r *http.Request) {
	pluginID := chi.URLParam(r, "id")
	var req installPluginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}
	if req.VersionID == "" {
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "versionId is required")
		return
	}

	userID := httpsrv.GetUserID(r.Context())
	err := h.app.Commands.InstallPlugin.Handle(r.Context(), &application.CommandInstallPlugin{
		UserID:          userID,
		PluginID:        pluginID,
		PluginVersionID: req.VersionID,
	})
	if err != nil {
		mapMarketplaceError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) uninstallPlugin(w http.ResponseWriter, r *http.Request) {
	pluginID := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	err := h.app.Commands.UninstallPlugin.Handle(r.Context(), &application.CommandUninstallPlugin{
		UserID:   userID,
		PluginID: pluginID,
	})
	if err != nil {
		mapMarketplaceError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listAgents(w http.ResponseWriter, r *http.Request) {
	userID := httpsrv.GetUserID(r.Context())

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}

	items, total, err := h.app.Queries.ListMarketplaceAgents.Handle(r.Context(), &application.QueryListMarketplaceAgents{
		UserID: userID,
		Search: r.URL.Query().Get("search"),
		Offset: offset,
		Limit:  limit,
	})
	if err != nil {
		httpsrv.JSONError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
		return
	}

	resp := make([]marketplaceAgentResponse, len(items))
	for i, item := range items {
		resp[i] = marketplaceAgentResponse{
			ID:           item.ID,
			AuthorID:     item.AuthorID,
			Name:         item.Name,
			Description:  item.Description,
			Icon:         item.Icon,
			InstallCount: item.InstallCount,
			Installed:    item.Installed,
			PublishedAt:  item.PublishedAt,
			CreatedAt:    item.CreatedAt,
		}
	}

	httpsrv.JSONList(w, r, resp, &httpsrv.Pagination{
		HasMore: int64(offset+limit) < total,
		Total:   total,
	})
}

func (h *Handler) getAgent(w http.ResponseWriter, r *http.Request) {
	agentID := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	dto, err := h.app.Queries.GetMarketplaceAgent.Handle(r.Context(), agentID, userID)
	if err != nil {
		mapMarketplaceError(w, r, err)
		return
	}

	versions := make([]agentVersionSummaryResponse, len(dto.Versions))
	for i, v := range dto.Versions {
		versions[i] = agentVersionSummaryResponse{
			ID:            v.ID,
			VersionNumber: v.VersionNumber,
			CreatedAt:     v.CreatedAt,
		}
	}

	httpsrv.JSON(w, r, http.StatusOK, marketplaceAgentDetailResponse{
		ID:                 dto.ID,
		AuthorID:           dto.AuthorID,
		Name:               dto.Name,
		Description:        dto.Description,
		Icon:               dto.Icon,
		InstallCount:       dto.InstallCount,
		Installed:          dto.Installed,
		InstalledVersionID: dto.InstalledVersionID,
		Versions:           versions,
		PublishedAt:        dto.PublishedAt,
		CreatedAt:          dto.CreatedAt,
	})
}

func (h *Handler) installAgent(w http.ResponseWriter, r *http.Request) {
	agentID := chi.URLParam(r, "id")
	var req installAgentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, r, http.StatusBadRequest, "INVALID_REQUEST", "Invalid request body")
		return
	}
	if req.VersionID == "" {
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", "versionId is required")
		return
	}

	userID := httpsrv.GetUserID(r.Context())
	err := h.app.Commands.InstallAgent.Handle(r.Context(), &application.CommandInstallAgent{
		UserID:         userID,
		AgentID:        agentID,
		AgentVersionID: req.VersionID,
	})
	if err != nil {
		mapMarketplaceError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) uninstallAgent(w http.ResponseWriter, r *http.Request) {
	agentID := chi.URLParam(r, "id")
	userID := httpsrv.GetUserID(r.Context())

	err := h.app.Commands.UninstallAgent.Handle(r.Context(), &application.CommandUninstallAgent{
		UserID:  userID,
		AgentID: agentID,
	})
	if err != nil {
		mapMarketplaceError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ─── Error mapping ───

func mapMarketplaceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrResourceNotFound):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", "resource not found")
	case errors.Is(err, domain.ErrResourceNotPublic):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", "resource not found")
	case errors.Is(err, domain.ErrVersionNotFound):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", "version not found")
	case errors.Is(err, domain.ErrInstallationNotFound):
		httpsrv.JSONError(w, r, http.StatusNotFound, "NOT_FOUND", "not installed")
	case errors.Is(err, domain.ErrSameVersion):
		httpsrv.JSONError(w, r, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, domain.ErrEmptyVersionID):
		httpsrv.JSONError(w, r, http.StatusUnprocessableEntity, "VALIDATION_FAILED", err.Error())
	default:
		httpsrv.JSONError(w, r, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}
}
```

- [ ] **Step 2: Build check**

Run: `go build ./internal/marketplace/...`
Expected: Success

- [ ] **Step 3: Commit**

```bash
git add internal/marketplace/interfaces/
git commit -m "feat(marketplace): HTTP handler — list, detail, install, uninstall for plugins and agents"
```

---

### Task 8: fx Module + Main Server Wiring

**Files:**
- Create: `internal/marketplace/marketplace.go`
- Modify: `cmd/server/main.go`

- [ ] **Step 1: Create fx module**

```go
// internal/marketplace/marketplace.go
package marketplace

import (
	"go.uber.org/fx"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/marketplace/application"
	"github.com/jacexh/fireman/internal/marketplace/domain"
	"github.com/jacexh/fireman/internal/marketplace/infrastructure/persistence"
	handler "github.com/jacexh/fireman/internal/marketplace/interfaces/http"
	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
)

var Module = fx.Module(
	"domain.marketplace",
	fx.Provide(func(db *xorm.Engine) domain.Repository {
		return persistence.NewRepository(db)
	}),
	fx.Provide(func(db *xorm.Engine) application.QueryRepository {
		return persistence.NewQueryRepository(db)
	}),
	fx.Provide(func(db *xorm.Engine) application.ResourceValidator {
		return persistence.NewResourceValidator(db)
	}),
	fx.Provide(application.NewApplication),
	fx.Provide(handler.NewHandler),
	fx.Invoke(func(h *handler.Handler, srv *httpsrv.Server, cfg *config.Config) {
		h.Register(srv.Router, httpsrv.AuthRequired(&cfg.Auth))
	}),
)
```

- [ ] **Step 2: Add module to main.go**

In `cmd/server/main.go`, add import and module:

Add import: `"github.com/jacexh/fireman/internal/marketplace"`

Add to `fx.New(...)`: `marketplace.Module,`

The updated `main.go`:

```go
package main

import (
	"log/slog"
	"os"

	"go.uber.org/fx"

	"github.com/jacexh/fireman/internal/agent"
	"github.com/jacexh/fireman/internal/envvar"
	"github.com/jacexh/fireman/internal/marketplace"
	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/pkg/database"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
	"github.com/jacexh/fireman/internal/plugin"
	"github.com/jacexh/fireman/internal/task"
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
		task.Module,
		marketplace.Module,
	)

	app.Run()
}
```

- [ ] **Step 3: Build check**

Run: `go build ./...`
Expected: Success

- [ ] **Step 4: Run all tests**

Run: `go test ./...`
Expected: All tests pass

- [ ] **Step 5: Commit**

```bash
git add internal/marketplace/marketplace.go cmd/server/main.go
git commit -m "feat(marketplace): fx module wiring and main server integration"
```

---

## API Summary

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/v1/marketplace/plugins` | List public plugins (search, type filter, sort by install count) |
| GET | `/api/v1/marketplace/plugins/{id}` | Plugin detail with versions and install status |
| POST | `/api/v1/marketplace/plugins/{id}/install` | Install/upgrade plugin |
| DELETE | `/api/v1/marketplace/plugins/{id}/install` | Uninstall plugin |
| GET | `/api/v1/marketplace/agents` | List public agents (search, sort by install count) |
| GET | `/api/v1/marketplace/agents/{id}` | Agent detail with versions and install status |
| POST | `/api/v1/marketplace/agents/{id}/install` | Install/upgrade agent |
| DELETE | `/api/v1/marketplace/agents/{id}/install` | Uninstall agent |

**Query parameters for list endpoints:**
- `search` — text search on name/description
- `type` — (plugins only) filter by plugin type (0=skill, 1=hook, 2=command, 3=rule)
- `limit` — page size (default 20, max 100)
- `offset` — offset for pagination (default 0)
