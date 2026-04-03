package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jacexh/fireman/internal/plugin/application"
	"github.com/jacexh/fireman/internal/plugin/domain"
)

var errNotFound = errors.New("not found")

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
