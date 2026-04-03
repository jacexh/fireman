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

type mockOrchestrator struct{}

func (m *mockOrchestrator) Provision(ctx context.Context, taskID string, envVars map[string]string) (string, string, error) {
	return "pod-" + taskID, "pvc-" + taskID, nil
}
func (m *mockOrchestrator) Deprovision(ctx context.Context, taskID string) error { return nil }
func (m *mockOrchestrator) Reprovision(ctx context.Context, taskID, volumeName string, envVars map[string]string) (string, error) {
	return "pod-new-" + taskID, nil
}
func (m *mockOrchestrator) Cleanup(ctx context.Context, taskID string) error { return nil }
func (m *mockOrchestrator) GetRunnerAddr(ctx context.Context, podName string) (string, error) {
	return podName + ":50051", nil
}

type mockBootstrapFetcher struct{}

func (m *mockBootstrapFetcher) FetchBootstrapData(ctx context.Context, userID, agentVersionID string, extraPluginVersionIDs []string) (*application.BootstrapData, error) {
	return &application.BootstrapData{
		SystemPrompt: "You are helpful.",
		EnvVars:      map[string]string{},
	}, nil
}

func makeApp() *application.Application {
	return application.NewApplication(
		&mockTaskRepo{},
		&mockMsgRepo{},
		&mockQueryRepo{},
		24*time.Hour,
		&mockOrchestrator{},
		&mockBootstrapFetcher{},
	)
}

func makeAppWithRepo(repo *mockTaskRepo) *application.Application {
	return application.NewApplication(repo, &mockMsgRepo{}, &mockQueryRepo{}, 7*24*time.Hour, &mockOrchestrator{}, &mockBootstrapFetcher{})
}

func TestCreateTask_Success(t *testing.T) {
	app := makeApp()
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
	app := makeApp()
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
	app := makeAppWithRepo(&mockTaskRepo{task: existing})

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
	app := makeAppWithRepo(&mockTaskRepo{task: existing})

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
	app := makeAppWithRepo(repo)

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
	app := makeAppWithRepo(&mockTaskRepo{task: existing})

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
	app := makeAppWithRepo(repo)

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
	app := makeAppWithRepo(repo)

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
	app := makeAppWithRepo(repo)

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
	app := makeAppWithRepo(&mockTaskRepo{task: existing})

	err := app.Commands.StopTask.Handle(context.Background(), &application.CommandStopTask{
		ID:     existing.ID,
		UserID: "other-user",
	})
	if !errors.Is(err, domain.ErrNotOwner) {
		t.Errorf("err = %v, want ErrNotOwner", err)
	}
}

func TestStartTask(t *testing.T) {
	app := makeApp()
	dto, err := app.Commands.CreateTask.Handle(context.Background(), &application.CommandCreateTask{
		UserID:         "user-1",
		AgentVersionID: "av-1",
		Name:           "test",
	})
	if err != nil {
		t.Fatal(err)
	}

	err = app.Commands.StartTask.Handle(context.Background(), &application.CommandStartTask{
		ID:     dto.ID,
		UserID: "user-1",
	})
	if err != nil {
		t.Fatal(err)
	}
}
