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
