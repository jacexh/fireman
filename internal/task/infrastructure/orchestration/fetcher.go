package orchestration

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"fmt"

	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/task/application"
)

var _ application.BootstrapFetcher = (*bootstrapFetcher)(nil)

type bootstrapFetcher struct {
	db            *xorm.Engine
	encryptionKey []byte
}

func NewBootstrapFetcher(db *xorm.Engine, encryptionKey string) application.BootstrapFetcher {
	return &bootstrapFetcher{db: db, encryptionKey: []byte(encryptionKey)}
}

func (f *bootstrapFetcher) FetchBootstrapData(
	ctx context.Context,
	userID, agentVersionID string,
	extraPluginVersionIDs []string,
) (*application.BootstrapData, error) {
	systemPrompt, err := f.fetchSystemPrompt(ctx, agentVersionID)
	if err != nil {
		return nil, fmt.Errorf("fetch system prompt: %w", err)
	}

	boundPVIDs, err := f.fetchAgentPluginVersionIDs(ctx, agentVersionID)
	if err != nil {
		return nil, fmt.Errorf("fetch agent plugin bindings: %w", err)
	}

	allPVIDs := dedup(append(boundPVIDs, extraPluginVersionIDs...))

	plugins, err := f.fetchPluginContents(ctx, allPVIDs)
	if err != nil {
		return nil, fmt.Errorf("fetch plugin contents: %w", err)
	}

	envVars, err := f.fetchEnvVars(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("fetch env vars: %w", err)
	}

	return &application.BootstrapData{
		SystemPrompt: systemPrompt,
		Plugins:      plugins,
		EnvVars:      envVars,
	}, nil
}

type agentVersionRow struct {
	SystemPrompt string `xorm:"system_prompt"`
}

func (f *bootstrapFetcher) fetchSystemPrompt(ctx context.Context, agentVersionID string) (string, error) {
	var row agentVersionRow
	has, err := f.db.Context(ctx).Table("agent_version").
		Where("id = ? AND deleted_at = 0", agentVersionID).
		Cols("system_prompt").
		Get(&row)
	if err != nil {
		return "", err
	}
	if !has {
		return "", fmt.Errorf("agent version %s not found", agentVersionID)
	}
	return row.SystemPrompt, nil
}

type agentVersionPluginRow struct {
	PluginVersionID string `xorm:"plugin_version_id"`
}

func (f *bootstrapFetcher) fetchAgentPluginVersionIDs(ctx context.Context, agentVersionID string) ([]string, error) {
	var rows []agentVersionPluginRow
	err := f.db.Context(ctx).Table("agent_version_plugin").
		Where("agent_version_id = ?", agentVersionID).
		Cols("plugin_version_id").
		Find(&rows)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.PluginVersionID
	}
	return ids, nil
}

func (f *bootstrapFetcher) fetchPluginContents(ctx context.Context, pvIDs []string) ([]application.PluginContent, error) {
	if len(pvIDs) == 0 {
		return nil, nil
	}

	typeNames := map[int8]string{0: "skill", 1: "hook", 2: "command", 3: "rule"}

	type pvRow struct {
		ID       string `xorm:"id"`
		PluginID string `xorm:"plugin_id"`
		Content  string `xorm:"content"`
	}
	var pvRows []pvRow
	err := f.db.Context(ctx).Table("plugin_version").
		In("id", pvIDs).
		Where("deleted_at = 0").
		Cols("id", "plugin_id", "content").
		Find(&pvRows)
	if err != nil {
		return nil, err
	}

	pluginIDs := make([]string, len(pvRows))
	for i, r := range pvRows {
		pluginIDs[i] = r.PluginID
	}

	type pRow struct {
		ID   string `xorm:"id"`
		Name string `xorm:"name"`
		Type int8   `xorm:"type"`
	}
	var pRows []pRow
	err = f.db.Context(ctx).Table("plugin").
		In("id", pluginIDs).
		Where("deleted_at = 0").
		Cols("id", "name", "type").
		Find(&pRows)
	if err != nil {
		return nil, err
	}

	pluginMap := make(map[string]pRow, len(pRows))
	for _, r := range pRows {
		pluginMap[r.ID] = r
	}

	plugins := make([]application.PluginContent, 0, len(pvRows))
	for _, pv := range pvRows {
		p, ok := pluginMap[pv.PluginID]
		if !ok {
			continue
		}
		typeName := typeNames[p.Type]
		if typeName == "" {
			typeName = "skill"
		}
		plugins = append(plugins, application.PluginContent{
			Name:    p.Name,
			Type:    typeName,
			Content: pv.Content,
		})
	}
	return plugins, nil
}

type envVarRow struct {
	KeyName        string `xorm:"key_name"`
	EncryptedValue string `xorm:"encrypted_value"`
}

func (f *bootstrapFetcher) fetchEnvVars(ctx context.Context, userID string) (map[string]string, error) {
	var rows []envVarRow
	err := f.db.Context(ctx).Table("env_variable").
		Where("user_id = ? AND deleted_at = 0", userID).
		Cols("key_name", "encrypted_value").
		Find(&rows)
	if err != nil {
		return nil, err
	}

	result := make(map[string]string, len(rows))
	for _, r := range rows {
		val, err := f.decrypt(r.EncryptedValue)
		if err != nil {
			return nil, fmt.Errorf("decrypt env var %s: %w", r.KeyName, err)
		}
		result[r.KeyName] = val
	}
	return result, nil
}

func (f *bootstrapFetcher) decrypt(encoded string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(f.encryptionKey)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("ciphertext too short")
	}
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

func dedup(ids []string) []string {
	seen := make(map[string]bool, len(ids))
	result := make([]string, 0, len(ids))
	for _, id := range ids {
		if id != "" && !seen[id] {
			seen[id] = true
			result = append(result, id)
		}
	}
	return result
}
