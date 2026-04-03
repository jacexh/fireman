package application_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/jacexh/fireman/internal/marketplace/application"
	"github.com/jacexh/fireman/internal/marketplace/domain"
)

// ─── Mock Repository ───

type mockRepository struct {
	// keyed by "userID:resourceType:resourceID"
	store       map[string]*domain.Installation
	lastSaved   *domain.Installation
	lastDeleted string
}

func newMockRepository() *mockRepository {
	return &mockRepository{store: make(map[string]*domain.Installation)}
}

func (m *mockRepository) key(userID string, rt domain.ResourceType, resourceID string) string {
	return fmt.Sprintf("%s:%d:%s", userID, rt, resourceID)
}

func (m *mockRepository) GetByUserAndResource(ctx context.Context, userID string, rt domain.ResourceType, resourceID string) (*domain.Installation, error) {
	inst, ok := m.store[m.key(userID, rt, resourceID)]
	if !ok {
		return nil, domain.ErrInstallationNotFound
	}
	return inst, nil
}

func (m *mockRepository) Save(ctx context.Context, inst *domain.Installation) error {
	m.store[m.key(inst.UserID, inst.ResourceType, inst.ResourceID)] = inst
	m.lastSaved = inst
	return nil
}

func (m *mockRepository) Delete(ctx context.Context, id string) error {
	for k, v := range m.store {
		if v.ID == id {
			delete(m.store, k)
			m.lastDeleted = id
			return nil
		}
	}
	return domain.ErrInstallationNotFound
}

// ─── Mock ResourceValidator ───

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

// ─── Mock QueryRepository ───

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

// ─── Helper ───

func makeApp(repo domain.Repository, validator application.ResourceValidator) *application.Application {
	return application.NewApplication(repo, &mockQueryRepository{}, validator)
}

// ─── Tests ───

func TestInstallPlugin_NewInstallation(t *testing.T) {
	repo := newMockRepository()
	app := makeApp(repo, &mockResourceValidator{})

	cmd := &application.CommandInstallPlugin{
		UserID:          "user-1",
		PluginID:        "plugin-1",
		PluginVersionID: "version-1",
	}
	if err := app.Commands.InstallPlugin.Handle(context.Background(), cmd); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.lastSaved == nil {
		t.Fatal("expected Save to be called")
	}
	if repo.lastSaved.ResourceID != "plugin-1" {
		t.Errorf("expected ResourceID=plugin-1, got %s", repo.lastSaved.ResourceID)
	}
	if repo.lastSaved.VersionID != "version-1" {
		t.Errorf("expected VersionID=version-1, got %s", repo.lastSaved.VersionID)
	}
}

func TestInstallPlugin_Upgrade(t *testing.T) {
	repo := newMockRepository()

	// Seed an existing installation at version-1
	existing, _ := domain.NewInstallation("user-1", domain.ResourceTypePlugin, "plugin-1", "version-1")
	_ = repo.Save(context.Background(), existing)

	app := makeApp(repo, &mockResourceValidator{})

	cmd := &application.CommandInstallPlugin{
		UserID:          "user-1",
		PluginID:        "plugin-1",
		PluginVersionID: "version-2",
	}
	if err := app.Commands.InstallPlugin.Handle(context.Background(), cmd); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.lastSaved.VersionID != "version-2" {
		t.Errorf("expected VersionID=version-2 after upgrade, got %s", repo.lastSaved.VersionID)
	}
}

func TestInstallPlugin_ValidationFails(t *testing.T) {
	repo := newMockRepository()
	app := makeApp(repo, &mockResourceValidator{failPlugin: true})

	cmd := &application.CommandInstallPlugin{
		UserID:          "user-1",
		PluginID:        "plugin-bad",
		PluginVersionID: "version-1",
	}
	err := app.Commands.InstallPlugin.Handle(context.Background(), cmd)
	if !errors.Is(err, domain.ErrResourceNotFound) {
		t.Errorf("expected ErrResourceNotFound, got %v", err)
	}
}

func TestUninstallPlugin(t *testing.T) {
	repo := newMockRepository()

	inst, _ := domain.NewInstallation("user-1", domain.ResourceTypePlugin, "plugin-1", "version-1")
	_ = repo.Save(context.Background(), inst)
	wantID := inst.ID

	app := makeApp(repo, &mockResourceValidator{})

	cmd := &application.CommandUninstallPlugin{UserID: "user-1", PluginID: "plugin-1"}
	if err := app.Commands.UninstallPlugin.Handle(context.Background(), cmd); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.lastDeleted != wantID {
		t.Errorf("expected Delete called with %s, got %s", wantID, repo.lastDeleted)
	}
}

func TestUninstallPlugin_NotInstalled(t *testing.T) {
	repo := newMockRepository()
	app := makeApp(repo, &mockResourceValidator{})

	cmd := &application.CommandUninstallPlugin{UserID: "user-1", PluginID: "plugin-x"}
	err := app.Commands.UninstallPlugin.Handle(context.Background(), cmd)
	if !errors.Is(err, domain.ErrInstallationNotFound) {
		t.Errorf("expected ErrInstallationNotFound, got %v", err)
	}
}

func TestInstallAgent_NewInstallation(t *testing.T) {
	repo := newMockRepository()
	app := makeApp(repo, &mockResourceValidator{})

	cmd := &application.CommandInstallAgent{
		UserID:         "user-1",
		AgentID:        "agent-1",
		AgentVersionID: "version-1",
	}
	if err := app.Commands.InstallAgent.Handle(context.Background(), cmd); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.lastSaved == nil {
		t.Fatal("expected Save to be called")
	}
	if repo.lastSaved.ResourceType != domain.ResourceTypeAgent {
		t.Errorf("expected ResourceType=ResourceTypeAgent, got %v", repo.lastSaved.ResourceType)
	}
	if repo.lastSaved.ResourceID != "agent-1" {
		t.Errorf("expected ResourceID=agent-1, got %s", repo.lastSaved.ResourceID)
	}
}

func TestUninstallAgent(t *testing.T) {
	repo := newMockRepository()

	inst, _ := domain.NewInstallation("user-1", domain.ResourceTypeAgent, "agent-1", "version-1")
	_ = repo.Save(context.Background(), inst)
	wantID := inst.ID

	app := makeApp(repo, &mockResourceValidator{})

	cmd := &application.CommandUninstallAgent{UserID: "user-1", AgentID: "agent-1"}
	if err := app.Commands.UninstallAgent.Handle(context.Background(), cmd); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.lastDeleted != wantID {
		t.Errorf("expected Delete called with %s, got %s", wantID, repo.lastDeleted)
	}
}

func TestInstallAgent_Upgrade(t *testing.T) {
	repo := newMockRepository()

	// Seed an existing installation at av-1
	existing, _ := domain.NewInstallation("user-1", domain.ResourceTypeAgent, "agent-1", "av-1")
	_ = repo.Save(context.Background(), existing)

	app := makeApp(repo, &mockResourceValidator{})

	cmd := &application.CommandInstallAgent{
		UserID:         "user-1",
		AgentID:        "agent-1",
		AgentVersionID: "av-2",
	}
	if err := app.Commands.InstallAgent.Handle(context.Background(), cmd); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.lastSaved.VersionID != "av-2" {
		t.Errorf("expected VersionID=av-2 after upgrade, got %s", repo.lastSaved.VersionID)
	}
}

func TestInstallAgent_ValidationFails(t *testing.T) {
	repo := newMockRepository()
	app := makeApp(repo, &mockResourceValidator{failAgent: true})

	cmd := &application.CommandInstallAgent{
		UserID:         "user-1",
		AgentID:        "agent-bad",
		AgentVersionID: "version-1",
	}
	err := app.Commands.InstallAgent.Handle(context.Background(), cmd)
	if !errors.Is(err, domain.ErrResourceNotFound) {
		t.Errorf("expected ErrResourceNotFound, got %v", err)
	}
}
