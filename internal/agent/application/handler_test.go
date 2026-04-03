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
