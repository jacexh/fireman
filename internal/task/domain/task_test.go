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
	err := task.Resume("pod-resumed")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if task.Status != domain.StatusRunning {
		t.Errorf("Status = %d, want StatusRunning", task.Status)
	}
	if task.PodName != "pod-resumed" {
		t.Errorf("PodName = %q, want %q", task.PodName, "pod-resumed")
	}
	if task.VolumeName != "vol" {
		t.Errorf("VolumeName = %q, want %q (preserved across pause/resume)", task.VolumeName, "vol")
	}
}

func TestTask_Resume_InvalidFromPending(t *testing.T) {
	task, _ := domain.NewTask("user-1", "av-1", "name", nil, time.Hour)
	err := task.Resume("any-pod")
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
