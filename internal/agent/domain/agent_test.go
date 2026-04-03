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
