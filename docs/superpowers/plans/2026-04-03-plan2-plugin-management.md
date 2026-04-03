# Plugin Management Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement Plugin and PluginVersion management — full CRUD for plugins plus versioned content snapshots, all JWT-protected.

**Architecture:** `internal/plugin` bounded context with two aggregates (`Plugin`, `PluginVersion`); DDD + Clean Architecture following the same structure as `internal/user` and `internal/envvar`. Plugin is the metadata container; PluginVersion holds immutable content snapshots with sequential version numbers.

**Tech Stack:** Go 1.25.5, chi router, xorm ORM, fx DI, UUIDv7, oops error wrapping, mediator domain events.

---

### Task 1: SQL Migrations

**Files:**
- Create: `scripts/sql/003_create_plugin.sql`
- Create: `scripts/sql/004_create_plugin_version.sql`

- [ ] **Step 1: Create plugin table**

Create `scripts/sql/003_create_plugin.sql`:

```sql
CREATE TABLE `plugin` (
  `id`           varchar(36)       NOT NULL                COMMENT 'Primary key, UUIDv7',
  `user_id`      varchar(36)       NOT NULL DEFAULT ''     COMMENT 'Owner user ID',
  `name`         varchar(100)      NOT NULL DEFAULT ''     COMMENT 'Plugin name',
  `description`  varchar(500)      NOT NULL DEFAULT ''     COMMENT 'Plugin description',
  `type`         tinyint unsigned  NOT NULL DEFAULT '0'    COMMENT 'Type: 0=skill, 1=hook, 2=command, 3=rule',
  `visibility`   tinyint unsigned  NOT NULL DEFAULT '0'    COMMENT 'Visibility: 0=private, 1=public',
  `published_at` bigint            NOT NULL DEFAULT '0'    COMMENT 'First publish timestamp (ms), 0=never published',
  `version`      int unsigned      NOT NULL DEFAULT '0'    COMMENT 'Optimistic lock version',
  `created_at`   bigint            NOT NULL DEFAULT '0'    COMMENT 'Creation timestamp (ms)',
  `updated_at`   bigint            NOT NULL DEFAULT '0'    COMMENT 'Update timestamp (ms)',
  `deleted_at`   bigint            NOT NULL DEFAULT '0'    COMMENT 'Soft delete timestamp (ms), 0=active',
  PRIMARY KEY (`id`),
  KEY `idx_user_id` (`user_id`),
  UNIQUE KEY `uniq_user_name` (`user_id`, `name`, `deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Plugin definitions';
```

- [ ] **Step 2: Create plugin_version table**

Create `scripts/sql/004_create_plugin_version.sql`:

```sql
CREATE TABLE `plugin_version` (
  `id`             varchar(36)   NOT NULL               COMMENT 'Primary key, UUIDv7',
  `plugin_id`      varchar(36)   NOT NULL DEFAULT ''    COMMENT 'Parent plugin ID',
  `version_number` int unsigned  NOT NULL DEFAULT '0'   COMMENT 'Sequential version number within this plugin, starts at 1',
  `content`        text          NOT NULL               COMMENT 'Plugin content (Markdown for skill/command/rule, shell for hook)',
  `version`        int unsigned  NOT NULL DEFAULT '0'   COMMENT 'Optimistic lock version',
  `created_at`     bigint        NOT NULL DEFAULT '0'   COMMENT 'Creation timestamp (ms)',
  `updated_at`     bigint        NOT NULL DEFAULT '0'   COMMENT 'Update timestamp (ms)',
  `deleted_at`     bigint        NOT NULL DEFAULT '0'   COMMENT 'Soft delete timestamp (ms), 0=active',
  PRIMARY KEY (`id`),
  KEY `idx_plugin_id` (`plugin_id`),
  UNIQUE KEY `uniq_plugin_version` (`plugin_id`, `version_number`, `deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='Plugin version snapshots';
```

- [ ] **Step 3: Verify build**

```bash
go build ./...
```

Expected: no compilation errors (SQL files are not compiled; this just checks no Go changes broke the build).

- [ ] **Step 4: Commit**

```bash
git add scripts/sql/003_create_plugin.sql scripts/sql/004_create_plugin_version.sql
git commit -m "feat(plugin): SQL migrations for plugin and plugin_version tables"
```

---

### Task 2: Plugin Domain Layer

**Files:**
- Create: `internal/plugin/domain/error.go`
- Create: `internal/plugin/domain/valueobject.go`
- Create: `internal/plugin/domain/event.go`
- Create: `internal/plugin/domain/plugin.go`
- Create: `internal/plugin/domain/plugin_version.go`
- Create: `internal/plugin/domain/repository.go`
- Create: `internal/plugin/domain/plugin_test.go`

- [ ] **Step 1: Write failing domain tests**

Create `internal/plugin/domain/plugin_test.go`:

```go
package domain_test

import (
	"testing"

	"github.com/jacexh/fireman/internal/plugin/domain"
)

func TestNewPlugin_Success(t *testing.T) {
	p, err := domain.NewPlugin("user-1", "my-skill", "A test skill", domain.PluginTypeSkill)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.ID == "" {
		t.Error("ID should be generated")
	}
	if p.UserID != "user-1" {
		t.Errorf("UserID = %q, want %q", p.UserID, "user-1")
	}
	if p.Name != "my-skill" {
		t.Errorf("Name = %q, want %q", p.Name, "my-skill")
	}
	if p.Type != domain.PluginTypeSkill {
		t.Errorf("Type = %d, want PluginTypeSkill", p.Type)
	}
	if p.Visibility != domain.VisibilityPrivate {
		t.Errorf("Visibility = %d, want VisibilityPrivate", p.Visibility)
	}
	if p.Version != 0 {
		t.Errorf("Version = %d, want 0 (new aggregate)", p.Version)
	}
	if p.PublishedAt != 0 {
		t.Errorf("PublishedAt = %d, want 0 (not yet published)", p.PublishedAt)
	}
}

func TestNewPlugin_EmptyName(t *testing.T) {
	_, err := domain.NewPlugin("user-1", "", "desc", domain.PluginTypeSkill)
	if err != domain.ErrEmptyName {
		t.Errorf("err = %v, want ErrEmptyName", err)
	}
}

func TestPlugin_Publish_FirstTime(t *testing.T) {
	p, _ := domain.NewPlugin("user-1", "my-skill", "desc", domain.PluginTypeSkill)
	p.Publish()
	if p.Visibility != domain.VisibilityPublic {
		t.Error("Visibility should be public after Publish()")
	}
	if p.PublishedAt == 0 {
		t.Error("PublishedAt should be set after first Publish()")
	}
}

func TestPlugin_Publish_SubsequentCallDoesNotResetPublishedAt(t *testing.T) {
	p, _ := domain.NewPlugin("user-1", "my-skill", "desc", domain.PluginTypeSkill)
	p.Publish()
	first := p.PublishedAt
	p.Publish()
	if p.PublishedAt != first {
		t.Error("PublishedAt should not change on subsequent Publish() calls")
	}
}

func TestPlugin_Unpublish(t *testing.T) {
	p, _ := domain.NewPlugin("user-1", "my-skill", "desc", domain.PluginTypeSkill)
	p.Publish()
	p.Unpublish()
	if p.Visibility != domain.VisibilityPrivate {
		t.Error("Visibility should be private after Unpublish()")
	}
}

func TestPlugin_UpdateInfo(t *testing.T) {
	p, _ := domain.NewPlugin("user-1", "old-name", "old-desc", domain.PluginTypeSkill)
	if err := p.UpdateInfo("new-name", "new-desc"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Name != "new-name" {
		t.Errorf("Name = %q, want %q", p.Name, "new-name")
	}
	if p.Description != "new-desc" {
		t.Errorf("Description = %q, want %q", p.Description, "new-desc")
	}
}

func TestPlugin_UpdateInfo_EmptyName(t *testing.T) {
	p, _ := domain.NewPlugin("user-1", "old-name", "old-desc", domain.PluginTypeSkill)
	err := p.UpdateInfo("", "desc")
	if err != domain.ErrEmptyName {
		t.Errorf("err = %v, want ErrEmptyName", err)
	}
}

func TestNewPluginVersion_Success(t *testing.T) {
	pv, err := domain.NewPluginVersion("plugin-1", 1, "# My Skill\nContent here.")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pv.ID == "" {
		t.Error("ID should be generated")
	}
	if pv.PluginID != "plugin-1" {
		t.Errorf("PluginID = %q, want %q", pv.PluginID, "plugin-1")
	}
	if pv.VersionNumber != 1 {
		t.Errorf("VersionNumber = %d, want 1", pv.VersionNumber)
	}
	if pv.Version != 0 {
		t.Errorf("Version = %d, want 0 (new aggregate)", pv.Version)
	}
}

func TestNewPluginVersion_EmptyContent(t *testing.T) {
	_, err := domain.NewPluginVersion("plugin-1", 1, "")
	if err != domain.ErrEmptyContent {
		t.Errorf("err = %v, want ErrEmptyContent", err)
	}
}
```

- [ ] **Step 2: Run to confirm failure**

```bash
go test ./internal/plugin/domain/...
```

Expected: FAIL — package does not exist yet.

- [ ] **Step 3: Write error sentinels**

Create `internal/plugin/domain/error.go`:

```go
package domain

import "errors"

var (
	ErrPluginNotFound         = errors.New("plugin not found")
	ErrNotOwner               = errors.New("not plugin owner")
	ErrEmptyName              = errors.New("plugin name cannot be empty")
	ErrEmptyContent           = errors.New("plugin content cannot be empty")
	ErrConcurrentModification = errors.New("concurrent modification")
	ErrNameAlreadyExists      = errors.New("plugin name already exists")
)
```

- [ ] **Step 4: Write value objects**

Create `internal/plugin/domain/valueobject.go`:

```go
package domain

// PluginType identifies the functional category of a plugin.
type PluginType int8

const (
	PluginTypeSkill   PluginType = 0
	PluginTypeHook    PluginType = 1
	PluginTypeCommand PluginType = 2
	PluginTypeRule    PluginType = 3
)

// Visibility controls who can discover and use the plugin.
type Visibility int8

const (
	VisibilityPrivate Visibility = 0
	VisibilityPublic  Visibility = 1
)
```

- [ ] **Step 5: Write domain events**

Create `internal/plugin/domain/event.go`:

```go
package domain

import "github.com/go-jimu/components/mediator"

const EventKindPluginPublished mediator.EventKind = "plugin.published"

// EventPluginPublished is emitted the first time a plugin is made public.
type EventPluginPublished struct {
	ID     string
	UserID string
	Name   string
	Type   PluginType
}

func (e EventPluginPublished) Kind() mediator.EventKind { return EventKindPluginPublished }
```

- [ ] **Step 6: Write Plugin aggregate**

Create `internal/plugin/domain/plugin.go`:

```go
package domain

import (
	"time"

	"github.com/go-jimu/components/mediator"
	"github.com/google/uuid"

	"github.com/jacexh/fireman/internal/pkg/database"
)

// Plugin is the aggregate root for plugin management.
// It stores metadata; actual content lives in PluginVersion.
type Plugin struct {
	ID          string
	UserID      string
	Name        string
	Description string
	Type        PluginType
	Visibility  Visibility
	PublishedAt database.Timestamp // 0 means never published
	Events      mediator.EventCollection
	Version     int // optimistic lock token — Infrastructure increments via SQL
	CreatedAt   database.Timestamp
	UpdatedAt   database.Timestamp
}

// NewPlugin creates a new private plugin owned by userID.
func NewPlugin(userID, name, description string, typ PluginType) (*Plugin, error) {
	if name == "" {
		return nil, ErrEmptyName
	}
	now := database.NewTimestamp(time.Now())
	return &Plugin{
		ID:          uuid.Must(uuid.NewV7()).String(),
		UserID:      userID,
		Name:        name,
		Description: description,
		Type:        typ,
		Visibility:  VisibilityPrivate,
		Events:      mediator.NewEventCollection(),
		Version:     0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// UpdateInfo changes the plugin name and description. Name must not be empty.
func (p *Plugin) UpdateInfo(name, description string) error {
	if name == "" {
		return ErrEmptyName
	}
	p.Name = name
	p.Description = description
	p.UpdatedAt = database.NewTimestamp(time.Now())
	return nil
}

// Publish makes the plugin publicly visible.
// PublishedAt is set only on the first call; subsequent calls are idempotent.
// Emits EventPluginPublished on first publish only.
func (p *Plugin) Publish() {
	if p.PublishedAt == 0 {
		p.PublishedAt = database.NewTimestamp(time.Now())
		p.Events.Add(EventPluginPublished{
			ID:     p.ID,
			UserID: p.UserID,
			Name:   p.Name,
			Type:   p.Type,
		})
	}
	p.Visibility = VisibilityPublic
	p.UpdatedAt = database.NewTimestamp(time.Now())
}

// Unpublish reverts the plugin to private visibility.
func (p *Plugin) Unpublish() {
	p.Visibility = VisibilityPrivate
	p.UpdatedAt = database.NewTimestamp(time.Now())
}
```

- [ ] **Step 7: Write PluginVersion aggregate**

Create `internal/plugin/domain/plugin_version.go`:

```go
package domain

import (
	"time"

	"github.com/google/uuid"

	"github.com/jacexh/fireman/internal/pkg/database"
)

// PluginVersion is an immutable content snapshot of a Plugin.
// VersionNumber is sequential per plugin, starting at 1.
type PluginVersion struct {
	ID            string
	PluginID      string
	VersionNumber int
	Content       string
	Version       int // optimistic lock token
	CreatedAt     database.Timestamp
	UpdatedAt     database.Timestamp
}

// NewPluginVersion creates a new immutable version snapshot. Content must not be empty.
func NewPluginVersion(pluginID string, versionNumber int, content string) (*PluginVersion, error) {
	if content == "" {
		return nil, ErrEmptyContent
	}
	now := database.NewTimestamp(time.Now())
	return &PluginVersion{
		ID:            uuid.Must(uuid.NewV7()).String(),
		PluginID:      pluginID,
		VersionNumber: versionNumber,
		Content:       content,
		Version:       0,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}
```

- [ ] **Step 8: Write repository interfaces**

Create `internal/plugin/domain/repository.go`:

```go
package domain

import "context"

// Repository is the write repository for Plugin aggregates.
// Delete performs a soft delete (sets deleted_at); the domain is unaware of deleted_at.
type Repository interface {
	Get(ctx context.Context, id string) (*Plugin, error)
	Save(ctx context.Context, plugin *Plugin) error
	Delete(ctx context.Context, id string) error
}

// PluginVersionRepository is the write repository for PluginVersion aggregates.
type PluginVersionRepository interface {
	Save(ctx context.Context, pv *PluginVersion) error
	// CountByPluginID returns the number of active (non-deleted) versions for a plugin.
	// The application layer uses this to derive the next sequential version number.
	CountByPluginID(ctx context.Context, pluginID string) (int, error)
}
```

- [ ] **Step 9: Run tests**

```bash
go test ./internal/plugin/domain/...
```

Expected: all 9 tests pass.

- [ ] **Step 10: Commit**

```bash
git add internal/plugin/domain/
git commit -m "feat(plugin): domain layer — Plugin and PluginVersion aggregates with tests"
```

---

### Task 3: Application Layer

**Files:**
- Create: `internal/plugin/application/command.go`
- Create: `internal/plugin/application/query.go`
- Create: `internal/plugin/application/dto.go`
- Create: `internal/plugin/application/query_repository.go`
- Create: `internal/plugin/application/application.go`
- Create: `internal/plugin/application/handler.go`
- Create: `internal/plugin/application/handler_test.go`

- [ ] **Step 1: Write failing application tests**

Create `internal/plugin/application/handler_test.go`:

```go
package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jacexh/fireman/internal/plugin/application"
	"github.com/jacexh/fireman/internal/plugin/domain"
)

// errNotFound is a local infrastructure sentinel for mock "record not found".
// Do NOT use domain sentinels here — they represent business rules, not DB errors.
var errNotFound = errors.New("not found")

// --- Mock Plugin Repository ---

type mockPluginRepo struct {
	plugin  *domain.Plugin
	saveErr error
	getErr  error
	delErr  error
}

func (m *mockPluginRepo) Get(_ context.Context, id string) (*domain.Plugin, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	if m.plugin != nil && m.plugin.ID == id {
		return m.plugin, nil
	}
	return nil, domain.ErrPluginNotFound
}

func (m *mockPluginRepo) Save(_ context.Context, p *domain.Plugin) error {
	if m.saveErr != nil {
		return m.saveErr
	}
	m.plugin = p
	return nil
}

func (m *mockPluginRepo) Delete(_ context.Context, _ string) error {
	return m.delErr
}

// --- Mock PluginVersion Repository ---

type mockVersionRepo struct {
	count   int
	saveErr error
}

func (m *mockVersionRepo) Save(_ context.Context, _ *domain.PluginVersion) error {
	return m.saveErr
}

func (m *mockVersionRepo) CountByPluginID(_ context.Context, _ string) (int, error) {
	return m.count, nil
}

// --- Mock QueryRepository ---

type mockQueryRepo struct{}

func (m *mockQueryRepo) ListPlugins(_ context.Context, _ *application.QueryListPlugins) ([]*application.PluginListItemDTO, int64, error) {
	return nil, 0, nil
}

func (m *mockQueryRepo) GetPlugin(_ context.Context, _, _ string) (*application.PluginDTO, error) {
	return nil, nil
}

func (m *mockQueryRepo) ListPluginVersions(_ context.Context, _, _ string) ([]*application.PluginVersionDTO, error) {
	return nil, nil
}

// --- Tests ---

func makeApp(repo *mockPluginRepo, vr *mockVersionRepo) *application.Application {
	return application.NewApplication(repo, vr, &mockQueryRepo{})
}

func TestCreatePlugin_Success(t *testing.T) {
	app := makeApp(&mockPluginRepo{}, &mockVersionRepo{})
	result, err := app.Commands.CreatePlugin.Handle(context.Background(), &application.CommandCreatePlugin{
		UserID:      "user-1",
		Name:        "my-skill",
		Description: "A test skill",
		Type:        domain.PluginTypeSkill,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ID == "" {
		t.Error("expected non-empty plugin ID in result")
	}
	if result.Visibility != domain.VisibilityPrivate {
		t.Error("new plugin should be private")
	}
}

func TestCreatePlugin_EmptyName(t *testing.T) {
	app := makeApp(&mockPluginRepo{}, &mockVersionRepo{})
	_, err := app.Commands.CreatePlugin.Handle(context.Background(), &application.CommandCreatePlugin{
		UserID: "user-1",
		Name:   "",
		Type:   domain.PluginTypeSkill,
	})
	if !errors.Is(err, domain.ErrEmptyName) {
		t.Errorf("err = %v, want ErrEmptyName", err)
	}
}

func TestUpdatePlugin_Success(t *testing.T) {
	existing, _ := domain.NewPlugin("user-1", "original", "desc", domain.PluginTypeSkill)
	existing.Version = 1
	repo := &mockPluginRepo{plugin: existing}
	app := makeApp(repo, &mockVersionRepo{})

	err := app.Commands.UpdatePlugin.Handle(context.Background(), &application.CommandUpdatePlugin{
		ID:          existing.ID,
		UserID:      "user-1",
		Name:        "updated-name",
		Description: "updated-desc",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.plugin.Name != "updated-name" {
		t.Errorf("Name = %q, want %q", repo.plugin.Name, "updated-name")
	}
}

func TestUpdatePlugin_NotOwner(t *testing.T) {
	existing, _ := domain.NewPlugin("owner-id", "original", "desc", domain.PluginTypeSkill)
	existing.Version = 1
	app := makeApp(&mockPluginRepo{plugin: existing}, &mockVersionRepo{})

	err := app.Commands.UpdatePlugin.Handle(context.Background(), &application.CommandUpdatePlugin{
		ID:     existing.ID,
		UserID: "other-user",
		Name:   "new-name",
	})
	if !errors.Is(err, domain.ErrNotOwner) {
		t.Errorf("err = %v, want ErrNotOwner", err)
	}
}

func TestDeletePlugin_Success(t *testing.T) {
	existing, _ := domain.NewPlugin("user-1", "my-skill", "desc", domain.PluginTypeSkill)
	existing.Version = 1
	app := makeApp(&mockPluginRepo{plugin: existing}, &mockVersionRepo{})

	err := app.Commands.DeletePlugin.Handle(context.Background(), &application.CommandDeletePlugin{
		ID:     existing.ID,
		UserID: "user-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDeletePlugin_NotOwner(t *testing.T) {
	existing, _ := domain.NewPlugin("owner-id", "my-skill", "desc", domain.PluginTypeSkill)
	existing.Version = 1
	app := makeApp(&mockPluginRepo{plugin: existing}, &mockVersionRepo{})

	err := app.Commands.DeletePlugin.Handle(context.Background(), &application.CommandDeletePlugin{
		ID:     existing.ID,
		UserID: "other-user",
	})
	if !errors.Is(err, domain.ErrNotOwner) {
		t.Errorf("err = %v, want ErrNotOwner", err)
	}
}

func TestCreatePluginVersion_Success(t *testing.T) {
	existing, _ := domain.NewPlugin("user-1", "my-skill", "desc", domain.PluginTypeSkill)
	existing.Version = 1
	app := makeApp(&mockPluginRepo{plugin: existing}, &mockVersionRepo{count: 0})

	result, err := app.Commands.CreatePluginVersion.Handle(context.Background(), &application.CommandCreatePluginVersion{
		PluginID: existing.ID,
		UserID:   "user-1",
		Content:  "# My Skill\nHelp text here.",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.VersionNumber != 1 {
		t.Errorf("VersionNumber = %d, want 1 (first version)", result.VersionNumber)
	}
}

func TestCreatePluginVersion_SecondVersion(t *testing.T) {
	existing, _ := domain.NewPlugin("user-1", "my-skill", "desc", domain.PluginTypeSkill)
	existing.Version = 1
	app := makeApp(&mockPluginRepo{plugin: existing}, &mockVersionRepo{count: 1})

	result, err := app.Commands.CreatePluginVersion.Handle(context.Background(), &application.CommandCreatePluginVersion{
		PluginID: existing.ID,
		UserID:   "user-1",
		Content:  "Updated content.",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.VersionNumber != 2 {
		t.Errorf("VersionNumber = %d, want 2", result.VersionNumber)
	}
}

func TestCreatePluginVersion_NotOwner(t *testing.T) {
	existing, _ := domain.NewPlugin("user-1", "my-skill", "desc", domain.PluginTypeSkill)
	existing.Version = 1
	app := makeApp(&mockPluginRepo{plugin: existing}, &mockVersionRepo{})

	_, err := app.Commands.CreatePluginVersion.Handle(context.Background(), &application.CommandCreatePluginVersion{
		PluginID: existing.ID,
		UserID:   "other-user",
		Content:  "some content",
	})
	if !errors.Is(err, domain.ErrNotOwner) {
		t.Errorf("err = %v, want ErrNotOwner", err)
	}
}

func TestUpdateVisibility_Publish(t *testing.T) {
	existing, _ := domain.NewPlugin("user-1", "my-skill", "desc", domain.PluginTypeSkill)
	existing.Version = 1
	repo := &mockPluginRepo{plugin: existing}
	app := makeApp(repo, &mockVersionRepo{})

	err := app.Commands.UpdateVisibility.Handle(context.Background(), &application.CommandUpdateVisibility{
		ID:         existing.ID,
		UserID:     "user-1",
		Visibility: domain.VisibilityPublic,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.plugin.Visibility != domain.VisibilityPublic {
		t.Error("expected plugin to be public after UpdateVisibility(public)")
	}
}

func TestUpdateVisibility_Unpublish(t *testing.T) {
	existing, _ := domain.NewPlugin("user-1", "my-skill", "desc", domain.PluginTypeSkill)
	existing.Version = 1
	existing.Publish()
	repo := &mockPluginRepo{plugin: existing}
	app := makeApp(repo, &mockVersionRepo{})

	err := app.Commands.UpdateVisibility.Handle(context.Background(), &application.CommandUpdateVisibility{
		ID:         existing.ID,
		UserID:     "user-1",
		Visibility: domain.VisibilityPrivate,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.plugin.Visibility != domain.VisibilityPrivate {
		t.Error("expected plugin to be private after UpdateVisibility(private)")
	}
}
```

- [ ] **Step 2: Run to confirm failure**

```bash
go test ./internal/plugin/application/...
```

Expected: FAIL — package does not exist yet.

- [ ] **Step 3: Write commands**

Create `internal/plugin/application/command.go`:

```go
package application

import "github.com/jacexh/fireman/internal/plugin/domain"

type CommandCreatePlugin struct {
	UserID      string
	Name        string
	Description string
	Type        domain.PluginType
}

type CommandUpdatePlugin struct {
	ID          string
	UserID      string
	Name        string
	Description string
}

type CommandDeletePlugin struct {
	ID     string
	UserID string
}

type CommandCreatePluginVersion struct {
	PluginID string
	UserID   string
	Content  string
}

type CommandUpdateVisibility struct {
	ID         string
	UserID     string
	Visibility domain.Visibility
}
```

- [ ] **Step 4: Write queries**

Create `internal/plugin/application/query.go`:

```go
package application

type QueryListPlugins struct {
	UserID string
	Limit  int
	Cursor string // last plugin ID seen; empty means start from beginning
}
```

- [ ] **Step 5: Write DTOs**

Create `internal/plugin/application/dto.go`:

```go
package application

import "github.com/jacexh/fireman/internal/plugin/domain"

type PluginDTO struct {
	ID          string
	UserID      string
	Name        string
	Description string
	Type        domain.PluginType
	Visibility  domain.Visibility
	PublishedAt int64
	CreatedAt   int64
	UpdatedAt   int64
}

type PluginListItemDTO struct {
	ID          string
	UserID      string
	Name        string
	Description string
	Type        domain.PluginType
	Visibility  domain.Visibility
	PublishedAt int64
	CreatedAt   int64
	UpdatedAt   int64
}

type PluginVersionDTO struct {
	ID            string
	PluginID      string
	VersionNumber int
	Content       string
	CreatedAt     int64
}
```

- [ ] **Step 6: Write QueryRepository interface**

Create `internal/plugin/application/query_repository.go`:

```go
package application

import "context"

// QueryRepository is the read-side repository (CQRS).
// Implementations live in infrastructure/persistence; queries return DTOs directly.
type QueryRepository interface {
	ListPlugins(ctx context.Context, q *QueryListPlugins) ([]*PluginListItemDTO, int64, error)
	// GetPlugin returns the plugin only if it belongs to userID; returns ErrPluginNotFound otherwise.
	GetPlugin(ctx context.Context, id, userID string) (*PluginDTO, error)
	// ListPluginVersions returns all active versions for a plugin owned by userID, ordered by version_number ASC.
	ListPluginVersions(ctx context.Context, pluginID, userID string) ([]*PluginVersionDTO, error)
}
```

- [ ] **Step 7: Write Application struct**

Create `internal/plugin/application/application.go`:

```go
package application

import "github.com/jacexh/fireman/internal/plugin/domain"

type Commands struct {
	CreatePlugin        *CommandCreatePluginHandler
	UpdatePlugin        *CommandUpdatePluginHandler
	DeletePlugin        *CommandDeletePluginHandler
	CreatePluginVersion *CommandCreatePluginVersionHandler
	UpdateVisibility    *CommandUpdateVisibilityHandler
}

type Queries struct {
	ListPlugins        *QueryListPluginsHandler
	GetPlugin          *QueryGetPluginHandler
	ListPluginVersions *QueryListPluginVersionsHandler
}

type Application struct {
	Commands Commands
	Queries  Queries
}

func NewApplication(
	repo domain.Repository,
	versionRepo domain.PluginVersionRepository,
	qr QueryRepository,
) *Application {
	return &Application{
		Commands: Commands{
			CreatePlugin:        &CommandCreatePluginHandler{repo: repo},
			UpdatePlugin:        &CommandUpdatePluginHandler{repo: repo},
			DeletePlugin:        &CommandDeletePluginHandler{repo: repo},
			CreatePluginVersion: &CommandCreatePluginVersionHandler{repo: repo, versionRepo: versionRepo},
			UpdateVisibility:    &CommandUpdateVisibilityHandler{repo: repo},
		},
		Queries: Queries{
			ListPlugins:        &QueryListPluginsHandler{qr: qr},
			GetPlugin:          &QueryGetPluginHandler{qr: qr},
			ListPluginVersions: &QueryListPluginVersionsHandler{qr: qr},
		},
	}
}
```

- [ ] **Step 8: Write all handlers**

Create `internal/plugin/application/handler.go`:

```go
package application

import (
	"context"

	"github.com/go-jimu/components/mediator"
	"github.com/samber/oops"

	"github.com/jacexh/fireman/internal/plugin/domain"
)

// ─── Command Handlers ───────────────────────────────────────────────────────

type CommandCreatePluginHandler struct {
	repo domain.Repository
}

func (h *CommandCreatePluginHandler) Handle(ctx context.Context, cmd *CommandCreatePlugin) (*PluginDTO, error) {
	p, err := domain.NewPlugin(cmd.UserID, cmd.Name, cmd.Description, cmd.Type)
	if err != nil {
		return nil, err
	}
	if err = h.repo.Save(ctx, p); err != nil {
		return nil, oops.Wrap(err)
	}
	if m := mediator.Default(); m != nil {
		p.Events.Raise(m)
	}
	return &PluginDTO{
		ID:          p.ID,
		UserID:      p.UserID,
		Name:        p.Name,
		Description: p.Description,
		Type:        p.Type,
		Visibility:  p.Visibility,
		PublishedAt: int64(p.PublishedAt),
		CreatedAt:   int64(p.CreatedAt),
		UpdatedAt:   int64(p.UpdatedAt),
	}, nil
}

type CommandUpdatePluginHandler struct {
	repo domain.Repository
}

func (h *CommandUpdatePluginHandler) Handle(ctx context.Context, cmd *CommandUpdatePlugin) error {
	p, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if p.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	if err = p.UpdateInfo(cmd.Name, cmd.Description); err != nil {
		return err
	}
	if err = h.repo.Save(ctx, p); err != nil {
		return oops.Wrap(err)
	}
	return nil
}

type CommandDeletePluginHandler struct {
	repo domain.Repository
}

func (h *CommandDeletePluginHandler) Handle(ctx context.Context, cmd *CommandDeletePlugin) error {
	p, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if p.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	return h.repo.Delete(ctx, cmd.ID)
}

type CommandCreatePluginVersionHandler struct {
	repo        domain.Repository
	versionRepo domain.PluginVersionRepository
}

func (h *CommandCreatePluginVersionHandler) Handle(ctx context.Context, cmd *CommandCreatePluginVersion) (*PluginVersionDTO, error) {
	p, err := h.repo.Get(ctx, cmd.PluginID)
	if err != nil {
		return nil, err
	}
	if p.UserID != cmd.UserID {
		return nil, domain.ErrNotOwner
	}
	count, err := h.versionRepo.CountByPluginID(ctx, cmd.PluginID)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	pv, err := domain.NewPluginVersion(cmd.PluginID, count+1, cmd.Content)
	if err != nil {
		return nil, err
	}
	if err = h.versionRepo.Save(ctx, pv); err != nil {
		return nil, oops.Wrap(err)
	}
	return &PluginVersionDTO{
		ID:            pv.ID,
		PluginID:      pv.PluginID,
		VersionNumber: pv.VersionNumber,
		Content:       pv.Content,
		CreatedAt:     int64(pv.CreatedAt),
	}, nil
}

type CommandUpdateVisibilityHandler struct {
	repo domain.Repository
}

func (h *CommandUpdateVisibilityHandler) Handle(ctx context.Context, cmd *CommandUpdateVisibility) error {
	p, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if p.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	if cmd.Visibility == domain.VisibilityPublic {
		p.Publish()
	} else {
		p.Unpublish()
	}
	if err = h.repo.Save(ctx, p); err != nil {
		return oops.Wrap(err)
	}
	if m := mediator.Default(); m != nil {
		p.Events.Raise(m)
	}
	return nil
}

// ─── Query Handlers ──────────────────────────────────────────────────────────

type QueryListPluginsHandler struct {
	qr QueryRepository
}

func (h *QueryListPluginsHandler) Handle(ctx context.Context, q *QueryListPlugins) ([]*PluginListItemDTO, int64, error) {
	return h.qr.ListPlugins(ctx, q)
}

type QueryGetPluginHandler struct {
	qr QueryRepository
}

func (h *QueryGetPluginHandler) Handle(ctx context.Context, id, userID string) (*PluginDTO, error) {
	return h.qr.GetPlugin(ctx, id, userID)
}

type QueryListPluginVersionsHandler struct {
	qr QueryRepository
}

func (h *QueryListPluginVersionsHandler) Handle(ctx context.Context, pluginID, userID string) ([]*PluginVersionDTO, error) {
	return h.qr.ListPluginVersions(ctx, pluginID, userID)
}
```

- [ ] **Step 9: Run application tests**

```bash
go test ./internal/plugin/application/...
```

Expected: all 10 tests pass.

- [ ] **Step 10: Commit**

```bash
git add internal/plugin/application/
git commit -m "feat(plugin): application layer — commands, queries, DTOs, handlers with tests"
```

---

### Task 4: Infrastructure Persistence

**Files:**
- Create: `internal/plugin/infrastructure/persistence/do.go`
- Create: `internal/plugin/infrastructure/persistence/converter.go`
- Create: `internal/plugin/infrastructure/persistence/repository.go`
- Create: `internal/plugin/infrastructure/persistence/query_repository.go`

- [ ] **Step 1: Write Data Objects**

Create `internal/plugin/infrastructure/persistence/do.go`:

```go
package persistence

import "github.com/jacexh/fireman/internal/pkg/database"

// PluginDO maps to the `plugin` table.
type PluginDO struct {
	ID          string             `xorm:"id pk"`
	UserID      string             `xorm:"user_id"`
	Name        string             `xorm:"name"`
	Description string             `xorm:"description"`
	Type        int8               `xorm:"type"`
	Visibility  int8               `xorm:"visibility"`
	PublishedAt database.Timestamp `xorm:"published_at"`
	Version     int                `xorm:"version"`
	CreatedAt   database.Timestamp `xorm:"created_at"`
	UpdatedAt   database.Timestamp `xorm:"updated_at"`
	DeletedAt   database.Timestamp `xorm:"deleted_at"`
}

func (PluginDO) TableName() string { return "plugin" }

// PluginVersionDO maps to the `plugin_version` table.
type PluginVersionDO struct {
	ID            string             `xorm:"id pk"`
	PluginID      string             `xorm:"plugin_id"`
	VersionNumber int                `xorm:"version_number"`
	Content       string             `xorm:"content"`
	Version       int                `xorm:"version"`
	CreatedAt     database.Timestamp `xorm:"created_at"`
	UpdatedAt     database.Timestamp `xorm:"updated_at"`
	DeletedAt     database.Timestamp `xorm:"deleted_at"`
}

func (PluginVersionDO) TableName() string { return "plugin_version" }
```

- [ ] **Step 2: Write converters**

Create `internal/plugin/infrastructure/persistence/converter.go`:

```go
package persistence

import (
	"github.com/go-jimu/components/mediator"

	"github.com/jacexh/fireman/internal/plugin/domain"
)

func toPluginEntity(do *PluginDO) *domain.Plugin {
	return &domain.Plugin{
		ID:          do.ID,
		UserID:      do.UserID,
		Name:        do.Name,
		Description: do.Description,
		Type:        domain.PluginType(do.Type),
		Visibility:  domain.Visibility(do.Visibility),
		PublishedAt: do.PublishedAt,
		Events:      mediator.NewEventCollection(),
		Version:     do.Version,
		CreatedAt:   do.CreatedAt,
		UpdatedAt:   do.UpdatedAt,
	}
}

func toPluginDO(p *domain.Plugin) *PluginDO {
	return &PluginDO{
		ID:          p.ID,
		UserID:      p.UserID,
		Name:        p.Name,
		Description: p.Description,
		Type:        int8(p.Type),
		Visibility:  int8(p.Visibility),
		PublishedAt: p.PublishedAt,
		Version:     p.Version,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}

func toPluginVersionEntity(do *PluginVersionDO) *domain.PluginVersion {
	return &domain.PluginVersion{
		ID:            do.ID,
		PluginID:      do.PluginID,
		VersionNumber: do.VersionNumber,
		Content:       do.Content,
		Version:       do.Version,
		CreatedAt:     do.CreatedAt,
		UpdatedAt:     do.UpdatedAt,
	}
}

func toPluginVersionDO(pv *domain.PluginVersion) *PluginVersionDO {
	return &PluginVersionDO{
		ID:            pv.ID,
		PluginID:      pv.PluginID,
		VersionNumber: pv.VersionNumber,
		Content:       pv.Content,
		Version:       pv.Version,
		CreatedAt:     pv.CreatedAt,
		UpdatedAt:     pv.UpdatedAt,
	}
}
```

- [ ] **Step 3: Write Plugin write repository**

Create `internal/plugin/infrastructure/persistence/repository.go`:

```go
package persistence

import (
	"context"
	"time"

	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/pkg/database"
	"github.com/jacexh/fireman/internal/plugin/domain"
)

// Compile-time interface checks
var _ domain.Repository = (*pluginRepository)(nil)
var _ domain.PluginVersionRepository = (*pluginVersionRepository)(nil)

// ─── Plugin Repository ───────────────────────────────────────────────────────

type pluginRepository struct {
	db *xorm.Engine
}

func NewRepository(db *xorm.Engine) domain.Repository {
	return &pluginRepository{db: db}
}

func (r *pluginRepository) Get(ctx context.Context, id string) (*domain.Plugin, error) {
	var do PluginDO
	has, err := r.db.Context(ctx).Where("id = ? AND deleted_at = 0", id).Get(&do)
	if err != nil {
		return nil, oops.With("plugin_id", id).Wrap(err)
	}
	if !has {
		return nil, domain.ErrPluginNotFound
	}
	return toPluginEntity(&do), nil
}

func (r *pluginRepository) Save(ctx context.Context, p *domain.Plugin) error {
	do := toPluginDO(p)
	if p.Version == 0 {
		do.Version = 1
		_, err := r.db.Context(ctx).Insert(do)
		return oops.Wrap(err)
	}
	do.Version = p.Version + 1
	affected, err := r.db.Context(ctx).
		Where("id = ? AND version = ? AND deleted_at = 0", p.ID, p.Version).
		AllCols().
		Update(do)
	if err != nil {
		return oops.With("plugin_id", p.ID).Wrap(err)
	}
	if affected == 0 {
		return domain.ErrConcurrentModification
	}
	return nil
}

func (r *pluginRepository) Delete(ctx context.Context, id string) error {
	now := database.NewTimestamp(time.Now())
	affected, err := r.db.Context(ctx).
		Where("id = ? AND deleted_at = 0", id).
		Cols("deleted_at", "updated_at").
		Update(&PluginDO{DeletedAt: now, UpdatedAt: now})
	if err != nil {
		return oops.With("plugin_id", id).Wrap(err)
	}
	if affected == 0 {
		return domain.ErrPluginNotFound
	}
	return nil
}

// ─── PluginVersion Repository ────────────────────────────────────────────────

type pluginVersionRepository struct {
	db *xorm.Engine
}

func NewPluginVersionRepository(db *xorm.Engine) domain.PluginVersionRepository {
	return &pluginVersionRepository{db: db}
}

func (r *pluginVersionRepository) Save(ctx context.Context, pv *domain.PluginVersion) error {
	do := toPluginVersionDO(pv)
	if pv.Version == 0 {
		do.Version = 1
		_, err := r.db.Context(ctx).Insert(do)
		return oops.Wrap(err)
	}
	do.Version = pv.Version + 1
	affected, err := r.db.Context(ctx).
		Where("id = ? AND version = ? AND deleted_at = 0", pv.ID, pv.Version).
		AllCols().
		Update(do)
	if err != nil {
		return oops.With("plugin_version_id", pv.ID).Wrap(err)
	}
	if affected == 0 {
		return domain.ErrConcurrentModification
	}
	return nil
}

func (r *pluginVersionRepository) CountByPluginID(ctx context.Context, pluginID string) (int, error) {
	count, err := r.db.Context(ctx).
		Where("plugin_id = ? AND deleted_at = 0", pluginID).
		Count(&PluginVersionDO{})
	if err != nil {
		return 0, oops.With("plugin_id", pluginID).Wrap(err)
	}
	return int(count), nil
}
```

- [ ] **Step 4: Write QueryRepository implementation**

Create `internal/plugin/infrastructure/persistence/query_repository.go`:

```go
package persistence

import (
	"context"

	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/plugin/application"
	"github.com/jacexh/fireman/internal/plugin/domain"
)

// Compile-time interface check
var _ application.QueryRepository = (*pluginQueryRepository)(nil)

type pluginQueryRepository struct {
	db *xorm.Engine
}

func NewQueryRepository(db *xorm.Engine) application.QueryRepository {
	return &pluginQueryRepository{db: db}
}

func (r *pluginQueryRepository) ListPlugins(ctx context.Context, q *application.QueryListPlugins) ([]*application.PluginListItemDTO, int64, error) {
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

	var rows []PluginDO
	if err := session.Find(&rows); err != nil {
		return nil, 0, oops.Wrap(err)
	}

	total, err := r.db.Context(ctx).
		Where("user_id = ? AND deleted_at = 0", q.UserID).
		Count(&PluginDO{})
	if err != nil {
		return nil, 0, oops.Wrap(err)
	}

	dtos := make([]*application.PluginListItemDTO, len(rows))
	for i, row := range rows {
		dtos[i] = &application.PluginListItemDTO{
			ID:          row.ID,
			UserID:      row.UserID,
			Name:        row.Name,
			Description: row.Description,
			Type:        domain.PluginType(row.Type),
			Visibility:  domain.Visibility(row.Visibility),
			PublishedAt: int64(row.PublishedAt),
			CreatedAt:   int64(row.CreatedAt),
			UpdatedAt:   int64(row.UpdatedAt),
		}
	}
	return dtos, total, nil
}

func (r *pluginQueryRepository) GetPlugin(ctx context.Context, id, userID string) (*application.PluginDTO, error) {
	var do PluginDO
	has, err := r.db.Context(ctx).
		Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
		Get(&do)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if !has {
		return nil, domain.ErrPluginNotFound
	}
	return &application.PluginDTO{
		ID:          do.ID,
		UserID:      do.UserID,
		Name:        do.Name,
		Description: do.Description,
		Type:        domain.PluginType(do.Type),
		Visibility:  domain.Visibility(do.Visibility),
		PublishedAt: int64(do.PublishedAt),
		CreatedAt:   int64(do.CreatedAt),
		UpdatedAt:   int64(do.UpdatedAt),
	}, nil
}

func (r *pluginQueryRepository) ListPluginVersions(ctx context.Context, pluginID, userID string) ([]*application.PluginVersionDTO, error) {
	// Verify plugin ownership first to prevent enumeration
	var p PluginDO
	has, err := r.db.Context(ctx).
		Where("id = ? AND user_id = ? AND deleted_at = 0", pluginID, userID).
		Get(&p)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if !has {
		return nil, domain.ErrPluginNotFound
	}

	var rows []PluginVersionDO
	if err = r.db.Context(ctx).
		Where("plugin_id = ? AND deleted_at = 0", pluginID).
		OrderBy("version_number ASC").
		Find(&rows); err != nil {
		return nil, oops.Wrap(err)
	}

	dtos := make([]*application.PluginVersionDTO, len(rows))
	for i, row := range rows {
		dtos[i] = &application.PluginVersionDTO{
			ID:            row.ID,
			PluginID:      row.PluginID,
			VersionNumber: row.VersionNumber,
			Content:       row.Content,
			CreatedAt:     int64(row.CreatedAt),
		}
	}
	return dtos, nil
}
```

- [ ] **Step 5: Verify build**

```bash
go build ./...
```

Expected: no compilation errors.

- [ ] **Step 6: Commit**

```bash
git add internal/plugin/infrastructure/
git commit -m "feat(plugin): infrastructure persistence — repositories and query repository"
```

---

### Task 5: HTTP Interface Layer

**Files:**
- Create: `internal/plugin/interfaces/http/handler.go`

- [ ] **Step 1: Write HTTP handler**

Create `internal/plugin/interfaces/http/handler.go`:

```go
package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/jacexh/fireman/internal/pkg/httpsrv"
	"github.com/jacexh/fireman/internal/plugin/application"
	"github.com/jacexh/fireman/internal/plugin/domain"
)

type Handler struct {
	app *application.Application
}

func NewHandler(app *application.Application) *Handler {
	return &Handler{app: app}
}

func RegisterRoutes(r chi.Router, h *Handler, auth func(http.Handler) http.Handler) {
	r.Route("/api/v1/plugins", func(r chi.Router) {
		r.Use(auth)
		r.Get("/", h.listPlugins)
		r.Post("/", h.createPlugin)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.getPlugin)
			r.Put("/", h.updatePlugin)
			r.Delete("/", h.deletePlugin)
			r.Put("/visibility", h.updateVisibility)
			r.Post("/versions", h.createPluginVersion)
			r.Get("/versions", h.listPluginVersions)
		})
	})
}

// mapError converts domain errors to appropriate HTTP status codes.
// ErrNotOwner → 404 to prevent resource enumeration.
func mapError(err error) (int, string) {
	switch {
	case errors.Is(err, domain.ErrPluginNotFound), errors.Is(err, domain.ErrNotOwner):
		return http.StatusNotFound, "NOT_FOUND"
	case errors.Is(err, domain.ErrEmptyName), errors.Is(err, domain.ErrEmptyContent):
		return http.StatusUnprocessableEntity, "VALIDATION_FAILED"
	case errors.Is(err, domain.ErrNameAlreadyExists):
		return http.StatusConflict, "CONFLICT"
	case errors.Is(err, domain.ErrConcurrentModification):
		return http.StatusConflict, "CONFLICT"
	default:
		return http.StatusInternalServerError, "INTERNAL_ERROR"
	}
}

func userIDFromCtx(r *http.Request) string {
	v := r.Context().Value(httpsrv.ContextKeyUserID)
	if v == nil {
		return ""
	}
	return v.(string)
}

// GET /api/v1/plugins
func (h *Handler) listPlugins(w http.ResponseWriter, r *http.Request) {
	userID := userIDFromCtx(r)
	q := &application.QueryListPlugins{
		UserID: userID,
		Cursor: r.URL.Query().Get("cursor"),
	}
	items, total, err := h.app.Queries.ListPlugins.Handle(r.Context(), q)
	if err != nil {
		code, errCode := mapError(err)
		httpsrv.JSONError(w, code, errCode, err.Error())
		return
	}

	type item struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Type        int8   `json:"type"`
		Visibility  int8   `json:"visibility"`
		PublishedAt int64  `json:"publishedAt"`
		CreatedAt   int64  `json:"createdAt"`
		UpdatedAt   int64  `json:"updatedAt"`
	}
	result := make([]item, len(items))
	for i, dto := range items {
		result[i] = item{
			ID:          dto.ID,
			Name:        dto.Name,
			Description: dto.Description,
			Type:        int8(dto.Type),
			Visibility:  int8(dto.Visibility),
			PublishedAt: dto.PublishedAt,
			CreatedAt:   dto.CreatedAt,
			UpdatedAt:   dto.UpdatedAt,
		}
	}
	httpsrv.JSONList(w, result, total)
}

// POST /api/v1/plugins
func (h *Handler) createPlugin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string             `json:"name"`
		Description string             `json:"description"`
		Type        domain.PluginType  `json:"type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	dto, err := h.app.Commands.CreatePlugin.Handle(r.Context(), &application.CommandCreatePlugin{
		UserID:      userIDFromCtx(r),
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
	})
	if err != nil {
		code, errCode := mapError(err)
		httpsrv.JSONError(w, code, errCode, err.Error())
		return
	}
	httpsrv.JSON(w, http.StatusCreated, map[string]any{
		"id":          dto.ID,
		"name":        dto.Name,
		"description": dto.Description,
		"type":        int8(dto.Type),
		"visibility":  int8(dto.Visibility),
		"publishedAt": dto.PublishedAt,
		"createdAt":   dto.CreatedAt,
		"updatedAt":   dto.UpdatedAt,
	})
}

// GET /api/v1/plugins/{id}
func (h *Handler) getPlugin(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	dto, err := h.app.Queries.GetPlugin.Handle(r.Context(), id, userIDFromCtx(r))
	if err != nil {
		code, errCode := mapError(err)
		httpsrv.JSONError(w, code, errCode, err.Error())
		return
	}
	httpsrv.JSON(w, http.StatusOK, map[string]any{
		"id":          dto.ID,
		"name":        dto.Name,
		"description": dto.Description,
		"type":        int8(dto.Type),
		"visibility":  int8(dto.Visibility),
		"publishedAt": dto.PublishedAt,
		"createdAt":   dto.CreatedAt,
		"updatedAt":   dto.UpdatedAt,
	})
}

// PUT /api/v1/plugins/{id}
func (h *Handler) updatePlugin(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}
	err := h.app.Commands.UpdatePlugin.Handle(r.Context(), &application.CommandUpdatePlugin{
		ID:          id,
		UserID:      userIDFromCtx(r),
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		code, errCode := mapError(err)
		httpsrv.JSONError(w, code, errCode, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DELETE /api/v1/plugins/{id}
func (h *Handler) deletePlugin(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	err := h.app.Commands.DeletePlugin.Handle(r.Context(), &application.CommandDeletePlugin{
		ID:     id,
		UserID: userIDFromCtx(r),
	})
	if err != nil {
		code, errCode := mapError(err)
		httpsrv.JSONError(w, code, errCode, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// PUT /api/v1/plugins/{id}/visibility
func (h *Handler) updateVisibility(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		Visibility domain.Visibility `json:"visibility"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}
	err := h.app.Commands.UpdateVisibility.Handle(r.Context(), &application.CommandUpdateVisibility{
		ID:         id,
		UserID:     userIDFromCtx(r),
		Visibility: req.Visibility,
	})
	if err != nil {
		code, errCode := mapError(err)
		httpsrv.JSONError(w, code, errCode, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// POST /api/v1/plugins/{id}/versions
func (h *Handler) createPluginVersion(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpsrv.JSONError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}
	dto, err := h.app.Commands.CreatePluginVersion.Handle(r.Context(), &application.CommandCreatePluginVersion{
		PluginID: id,
		UserID:   userIDFromCtx(r),
		Content:  req.Content,
	})
	if err != nil {
		code, errCode := mapError(err)
		httpsrv.JSONError(w, code, errCode, err.Error())
		return
	}
	httpsrv.JSON(w, http.StatusCreated, map[string]any{
		"id":            dto.ID,
		"pluginId":      dto.PluginID,
		"versionNumber": dto.VersionNumber,
		"content":       dto.Content,
		"createdAt":     dto.CreatedAt,
	})
}

// GET /api/v1/plugins/{id}/versions
func (h *Handler) listPluginVersions(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	dtos, err := h.app.Queries.ListPluginVersions.Handle(r.Context(), id, userIDFromCtx(r))
	if err != nil {
		code, errCode := mapError(err)
		httpsrv.JSONError(w, code, errCode, err.Error())
		return
	}
	type versionItem struct {
		ID            string `json:"id"`
		PluginID      string `json:"pluginId"`
		VersionNumber int    `json:"versionNumber"`
		Content       string `json:"content"`
		CreatedAt     int64  `json:"createdAt"`
	}
	result := make([]versionItem, len(dtos))
	for i, dto := range dtos {
		result[i] = versionItem{
			ID:            dto.ID,
			PluginID:      dto.PluginID,
			VersionNumber: dto.VersionNumber,
			Content:       dto.Content,
			CreatedAt:     dto.CreatedAt,
		}
	}
	httpsrv.JSONList(w, result, int64(len(result)))
}
```

- [ ] **Step 2: Check what `ContextKeyUserID` is in httpsrv**

Read `internal/pkg/httpsrv/auth.go` and find the context key name used to store the user ID after JWT validation. The key is the unexported `contextKey` type with value `"user_id"` (or similar). Confirm the exact exported constant or key used. If `ContextKeyUserID` does not exist, add it to `internal/pkg/httpsrv/middleware.go`:

```go
// ContextKeyUserID is the context key under which the authenticated user ID is stored.
const ContextKeyUserID = contextKey("user_id")
```

Then adjust the `userIDFromCtx` function in `handler.go` to use the correct key.

- [ ] **Step 3: Verify build**

```bash
go build ./...
```

Expected: no compilation errors.

- [ ] **Step 4: Commit**

```bash
git add internal/plugin/interfaces/
git commit -m "feat(plugin): HTTP interface layer — 8 REST endpoints"
```

---

### Task 6: Module Assembly and Wire-up

**Files:**
- Create: `internal/plugin/plugin.go`
- Modify: `cmd/server/main.go`

- [ ] **Step 1: Verify what `ContextKeyUserID` constant the auth middleware uses**

Read `internal/pkg/httpsrv/auth.go`. Find the line where the user ID (JWT subject) is stored in context. It looks like:

```go
ctx = context.WithValue(ctx, contextKey("user_id"), claims["sub"])
```

The key is `contextKey("user_id")`. To expose this for use in other packages, add an exported constant to `internal/pkg/httpsrv/middleware.go` (the file where `contextKey` is defined):

```go
// ContextKeyUserID is the context key under which the JWT subject (user ID) is stored.
const ContextKeyUserID = contextKey("user_id")
```

If the constant already exists under a different name, use that name instead in the plugin HTTP handler.

- [ ] **Step 2: Create the plugin fx Module**

Create `internal/plugin/plugin.go`:

```go
package plugin

import (
	"go.uber.org/fx"

	"github.com/jacexh/fireman/internal/pkg/config"
	"github.com/jacexh/fireman/internal/pkg/httpsrv"
	"github.com/jacexh/fireman/internal/plugin/application"
	"github.com/jacexh/fireman/internal/plugin/infrastructure/persistence"
	pluginhttp "github.com/jacexh/fireman/internal/plugin/interfaces/http"
)

var Module = fx.Module(
	"domain.plugin",
	fx.Provide(persistence.NewRepository),
	fx.Provide(persistence.NewPluginVersionRepository),
	fx.Provide(persistence.NewQueryRepository),
	fx.Provide(application.NewApplication),
	fx.Provide(pluginhttp.NewHandler),
	fx.Invoke(func(h *pluginhttp.Handler, srv *httpsrv.Server, cfg *config.Config) {
		pluginhttp.RegisterRoutes(srv.Router, h, httpsrv.AuthRequired(&cfg.Auth))
	}),
)
```

- [ ] **Step 3: Wire plugin.Module into cmd/server/main.go**

Read `cmd/server/main.go` first to see the current fx.New() call. Add `plugin.Module` to the options:

```go
import (
    // existing imports ...
    "github.com/jacexh/fireman/internal/plugin"
)

// Inside fx.New():
plugin.Module,
```

The full options list should look like:
```go
fx.New(
    fx.Supply(cfg),
    database.NewEngine,     // from existing wiring
    httpsrv.NewServer,
    user.Module,
    envvar.Module,
    plugin.Module,          // add this
)
```

- [ ] **Step 4: Build**

```bash
go build ./...
```

Expected: no compilation errors.

- [ ] **Step 5: Run all tests**

```bash
go test ./...
```

Expected: all existing tests plus the new plugin domain and application tests pass (infrastructure tests require MySQL and are skipped).

- [ ] **Step 6: Commit**

```bash
git add internal/plugin/plugin.go cmd/server/main.go internal/pkg/httpsrv/
git commit -m "feat(plugin): module assembly — wire plugin bounded context into server"
```

---

### Task 7: Build Verification and Smoke Test

- [ ] **Step 1: Run full test suite**

```bash
go test ./...
```

Expected output (MySQL-dependent infra tests will not run without a DB — that is expected):
```
ok  github.com/jacexh/fireman/internal/envvar/domain
ok  github.com/jacexh/fireman/internal/envvar/infrastructure/crypto
ok  github.com/jacexh/fireman/internal/pkg/database
ok  github.com/jacexh/fireman/internal/plugin/domain
ok  github.com/jacexh/fireman/internal/plugin/application
ok  github.com/jacexh/fireman/internal/user/application
ok  github.com/jacexh/fireman/internal/user/domain
```

- [ ] **Step 2: Verify binary builds cleanly**

```bash
go build -o /tmp/fireman-server ./cmd/server/
```

Expected: binary produced with no errors.

- [ ] **Step 3: Smoke test (requires MySQL)**

Only run if MySQL is available. Create the database, run migrations 001–004, start the server, then:

```bash
# Register a user and get JWT
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"secret123"}' \
  | jq -r '.data.token')

# Create a plugin
PLUGIN_ID=$(curl -s -X POST http://localhost:8080/api/v1/plugins \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"my-skill","description":"A test skill","type":0}' \
  | jq -r '.data.id')

# Create a version
curl -s -X POST "http://localhost:8080/api/v1/plugins/$PLUGIN_ID/versions" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"content":"# My Skill\nUse this skill to do X."}'

# List plugins
curl -s http://localhost:8080/api/v1/plugins \
  -H "Authorization: Bearer $TOKEN" | jq .

# Get plugin
curl -s "http://localhost:8080/api/v1/plugins/$PLUGIN_ID" \
  -H "Authorization: Bearer $TOKEN" | jq .

# List versions
curl -s "http://localhost:8080/api/v1/plugins/$PLUGIN_ID/versions" \
  -H "Authorization: Bearer $TOKEN" | jq .

# Publish plugin
curl -s -X PUT "http://localhost:8080/api/v1/plugins/$PLUGIN_ID/visibility" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"visibility":1}'

# Delete plugin
curl -s -X DELETE "http://localhost:8080/api/v1/plugins/$PLUGIN_ID" \
  -H "Authorization: Bearer $TOKEN"
```

Expected: all requests return expected status codes (201, 200, 204). MySQL not available in dev environment — note this for manual verification.

- [ ] **Step 4: Final commit**

```bash
git add .
git commit -m "feat(plugin): complete Plan 2 — plugin management with versioning"
```
