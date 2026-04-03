package persistence

import (
	"context"
	"fmt"
	"strings"

	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/marketplace/application"
	"github.com/jacexh/fireman/internal/marketplace/domain"
)

var _ application.QueryRepository = (*marketplaceQueryRepository)(nil)
var _ application.ResourceValidator = (*resourceValidator)(nil)

type marketplaceQueryRepository struct {
	db *xorm.Engine
}

func NewQueryRepository(db *xorm.Engine) application.QueryRepository {
	return &marketplaceQueryRepository{db: db}
}

type resourceValidator struct {
	db *xorm.Engine
}

func NewResourceValidator(db *xorm.Engine) application.ResourceValidator {
	return &resourceValidator{db: db}
}

// toString converts a QueryInterface value to string.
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

// toInt64 converts a QueryInterface value to int64.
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

// ListMarketplacePlugins lists publicly visible plugins with install count and installed flag.
func (r *marketplaceQueryRepository) ListMarketplacePlugins(ctx context.Context, q *application.QueryListMarketplacePlugins) ([]*application.MarketplacePluginDTO, int64, error) {
	baseWhere := "p.visibility = 1 AND p.deleted_at = 0"
	var baseArgs []any

	if q.Search != "" {
		baseWhere += " AND (p.name LIKE ? OR p.description LIKE ?)"
		baseArgs = append(baseArgs, "%"+q.Search+"%", "%"+q.Search+"%")
	}
	if q.Type != nil {
		baseWhere += " AND p.type = ?"
		baseArgs = append(baseArgs, *q.Type)
	}

	// Count total
	countSQL := "SELECT COUNT(*) FROM plugin p WHERE " + baseWhere
	countResults, err := r.db.Context(ctx).QueryInterface(append([]any{countSQL}, baseArgs...)...)
	if err != nil {
		return nil, 0, oops.Wrap(err)
	}
	var total int64
	if len(countResults) > 0 {
		for _, v := range countResults[0] {
			total = toInt64(v)
			break
		}
	}

	limit := q.Limit
	if limit <= 0 {
		limit = 20
	}

	querySQL := strings.Join([]string{
		"SELECT p.id, p.user_id, p.name, p.description, p.type, p.published_at, p.created_at,",
		"    COALESCE(ic.cnt, 0) AS install_count,",
		"    CASE WHEN ui.id IS NOT NULL THEN 1 ELSE 0 END AS installed",
		"FROM plugin p",
		"LEFT JOIN (",
		"    SELECT resource_id, COUNT(*) AS cnt",
		"    FROM installation",
		"    WHERE resource_type = 0 AND deleted_at = 0",
		"    GROUP BY resource_id",
		") ic ON ic.resource_id = p.id",
		"LEFT JOIN installation ui ON ui.resource_type = 0 AND ui.resource_id = p.id AND ui.user_id = ? AND ui.deleted_at = 0",
		"WHERE " + baseWhere,
		"ORDER BY install_count DESC, p.created_at DESC",
		"LIMIT ? OFFSET ?",
	}, "\n")

	queryArgs := append([]any{querySQL, q.UserID}, baseArgs...)
	queryArgs = append(queryArgs, limit, q.Offset)

	rows, err := r.db.Context(ctx).QueryInterface(queryArgs...)
	if err != nil {
		return nil, 0, oops.Wrap(err)
	}

	plugins := make([]*application.MarketplacePluginDTO, 0, len(rows))
	for _, row := range rows {
		plugins = append(plugins, &application.MarketplacePluginDTO{
			ID:           toString(row["id"]),
			AuthorID:     toString(row["user_id"]),
			Name:         toString(row["name"]),
			Description:  toString(row["description"]),
			Type:         int8(toInt64(row["type"])),
			InstallCount: toInt64(row["install_count"]),
			Installed:    toInt64(row["installed"]) == 1,
			PublishedAt:  toInt64(row["published_at"]),
			CreatedAt:    toInt64(row["created_at"]),
		})
	}
	return plugins, total, nil
}

// GetMarketplacePlugin fetches a single plugin detail including versions.
func (r *marketplaceQueryRepository) GetMarketplacePlugin(ctx context.Context, pluginID, userID string) (*application.MarketplacePluginDetailDTO, error) {
	querySQL := strings.Join([]string{
		"SELECT p.id, p.user_id, p.name, p.description, p.type, p.published_at, p.created_at,",
		"    COALESCE(ic.cnt, 0) AS install_count,",
		"    CASE WHEN ui.id IS NOT NULL THEN 1 ELSE 0 END AS installed,",
		"    COALESCE(ui.version_id, '') AS installed_version_id",
		"FROM plugin p",
		"LEFT JOIN (SELECT resource_id, COUNT(*) AS cnt FROM installation WHERE resource_type = 0 AND deleted_at = 0 GROUP BY resource_id) ic ON ic.resource_id = p.id",
		"LEFT JOIN installation ui ON ui.resource_type = 0 AND ui.resource_id = p.id AND ui.user_id = ? AND ui.deleted_at = 0",
		"WHERE p.id = ? AND p.visibility = 1 AND p.deleted_at = 0",
	}, "\n")

	rows, err := r.db.Context(ctx).QueryInterface(querySQL, userID, pluginID)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if len(rows) == 0 {
		return nil, domain.ErrResourceNotFound
	}

	row := rows[0]
	dto := &application.MarketplacePluginDetailDTO{
		ID:                 toString(row["id"]),
		AuthorID:           toString(row["user_id"]),
		Name:               toString(row["name"]),
		Description:        toString(row["description"]),
		Type:               int8(toInt64(row["type"])),
		InstallCount:       toInt64(row["install_count"]),
		Installed:          toInt64(row["installed"]) == 1,
		InstalledVersionID: toString(row["installed_version_id"]),
		PublishedAt:        toInt64(row["published_at"]),
		CreatedAt:          toInt64(row["created_at"]),
	}

	// Fetch versions
	versionSQL := "SELECT id, version_number, created_at FROM plugin_version WHERE plugin_id = ? AND deleted_at = 0 ORDER BY version_number ASC"
	versionRows, err := r.db.Context(ctx).QueryInterface(versionSQL, pluginID)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	versions := make([]*application.PluginVersionSummaryDTO, 0, len(versionRows))
	for _, vr := range versionRows {
		versions = append(versions, &application.PluginVersionSummaryDTO{
			ID:            toString(vr["id"]),
			VersionNumber: int(toInt64(vr["version_number"])),
			CreatedAt:     toInt64(vr["created_at"]),
		})
	}
	dto.Versions = versions
	return dto, nil
}

// ListMarketplaceAgents lists publicly visible agents with install count and installed flag.
func (r *marketplaceQueryRepository) ListMarketplaceAgents(ctx context.Context, q *application.QueryListMarketplaceAgents) ([]*application.MarketplaceAgentDTO, int64, error) {
	baseWhere := "a.visibility = 1 AND a.deleted_at = 0"
	var baseArgs []any

	if q.Search != "" {
		baseWhere += " AND (a.name LIKE ? OR a.description LIKE ?)"
		baseArgs = append(baseArgs, "%"+q.Search+"%", "%"+q.Search+"%")
	}

	// Count total
	countSQL := "SELECT COUNT(*) FROM agent a WHERE " + baseWhere
	countResults, err := r.db.Context(ctx).QueryInterface(append([]any{countSQL}, baseArgs...)...)
	if err != nil {
		return nil, 0, oops.Wrap(err)
	}
	var total int64
	if len(countResults) > 0 {
		for _, v := range countResults[0] {
			total = toInt64(v)
			break
		}
	}

	limit := q.Limit
	if limit <= 0 {
		limit = 20
	}

	querySQL := strings.Join([]string{
		"SELECT a.id, a.user_id, a.name, a.description, a.icon, a.published_at, a.created_at,",
		"    COALESCE(ic.cnt, 0) AS install_count,",
		"    CASE WHEN ui.id IS NOT NULL THEN 1 ELSE 0 END AS installed",
		"FROM agent a",
		"LEFT JOIN (",
		"    SELECT resource_id, COUNT(*) AS cnt",
		"    FROM installation",
		"    WHERE resource_type = 1 AND deleted_at = 0",
		"    GROUP BY resource_id",
		") ic ON ic.resource_id = a.id",
		"LEFT JOIN installation ui ON ui.resource_type = 1 AND ui.resource_id = a.id AND ui.user_id = ? AND ui.deleted_at = 0",
		"WHERE " + baseWhere,
		"ORDER BY install_count DESC, a.created_at DESC",
		"LIMIT ? OFFSET ?",
	}, "\n")

	queryArgs := append([]any{querySQL, q.UserID}, baseArgs...)
	queryArgs = append(queryArgs, limit, q.Offset)

	rows, err := r.db.Context(ctx).QueryInterface(queryArgs...)
	if err != nil {
		return nil, 0, oops.Wrap(err)
	}

	agents := make([]*application.MarketplaceAgentDTO, 0, len(rows))
	for _, row := range rows {
		agents = append(agents, &application.MarketplaceAgentDTO{
			ID:           toString(row["id"]),
			AuthorID:     toString(row["user_id"]),
			Name:         toString(row["name"]),
			Description:  toString(row["description"]),
			Icon:         toString(row["icon"]),
			InstallCount: toInt64(row["install_count"]),
			Installed:    toInt64(row["installed"]) == 1,
			PublishedAt:  toInt64(row["published_at"]),
			CreatedAt:    toInt64(row["created_at"]),
		})
	}
	return agents, total, nil
}

// GetMarketplaceAgent fetches a single agent detail including versions.
func (r *marketplaceQueryRepository) GetMarketplaceAgent(ctx context.Context, agentID, userID string) (*application.MarketplaceAgentDetailDTO, error) {
	querySQL := strings.Join([]string{
		"SELECT a.id, a.user_id, a.name, a.description, a.icon, a.published_at, a.created_at,",
		"    COALESCE(ic.cnt, 0) AS install_count,",
		"    CASE WHEN ui.id IS NOT NULL THEN 1 ELSE 0 END AS installed,",
		"    COALESCE(ui.version_id, '') AS installed_version_id",
		"FROM agent a",
		"LEFT JOIN (SELECT resource_id, COUNT(*) AS cnt FROM installation WHERE resource_type = 1 AND deleted_at = 0 GROUP BY resource_id) ic ON ic.resource_id = a.id",
		"LEFT JOIN installation ui ON ui.resource_type = 1 AND ui.resource_id = a.id AND ui.user_id = ? AND ui.deleted_at = 0",
		"WHERE a.id = ? AND a.visibility = 1 AND a.deleted_at = 0",
	}, "\n")

	rows, err := r.db.Context(ctx).QueryInterface(querySQL, userID, agentID)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if len(rows) == 0 {
		return nil, domain.ErrResourceNotFound
	}

	row := rows[0]
	dto := &application.MarketplaceAgentDetailDTO{
		ID:                 toString(row["id"]),
		AuthorID:           toString(row["user_id"]),
		Name:               toString(row["name"]),
		Description:        toString(row["description"]),
		Icon:               toString(row["icon"]),
		InstallCount:       toInt64(row["install_count"]),
		Installed:          toInt64(row["installed"]) == 1,
		InstalledVersionID: toString(row["installed_version_id"]),
		PublishedAt:        toInt64(row["published_at"]),
		CreatedAt:          toInt64(row["created_at"]),
	}

	// Fetch versions
	versionSQL := "SELECT id, version_number, created_at FROM agent_version WHERE agent_id = ? AND deleted_at = 0 ORDER BY version_number ASC"
	versionRows, err := r.db.Context(ctx).QueryInterface(versionSQL, agentID)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	versions := make([]*application.AgentVersionSummaryDTO, 0, len(versionRows))
	for _, vr := range versionRows {
		versions = append(versions, &application.AgentVersionSummaryDTO{
			ID:            toString(vr["id"]),
			VersionNumber: int(toInt64(vr["version_number"])),
			CreatedAt:     toInt64(vr["created_at"]),
		})
	}
	dto.Versions = versions
	return dto, nil
}

// ValidatePluginInstall checks that the plugin is public and the version exists.
func (v *resourceValidator) ValidatePluginInstall(ctx context.Context, pluginID, versionID string) error {
	pluginExists, err := v.db.Context(ctx).Table("plugin").
		Where("id = ? AND visibility = 1 AND deleted_at = 0", pluginID).
		Exist()
	if err != nil {
		return oops.Wrap(err)
	}
	if !pluginExists {
		return domain.ErrResourceNotFound
	}

	versionExists, err := v.db.Context(ctx).Table("plugin_version").
		Where("id = ? AND plugin_id = ? AND deleted_at = 0", versionID, pluginID).
		Exist()
	if err != nil {
		return oops.Wrap(err)
	}
	if !versionExists {
		return domain.ErrVersionNotFound
	}
	return nil
}

// ValidateAgentInstall checks that the agent is public and the version exists.
func (v *resourceValidator) ValidateAgentInstall(ctx context.Context, agentID, versionID string) error {
	agentExists, err := v.db.Context(ctx).Table("agent").
		Where("id = ? AND visibility = 1 AND deleted_at = 0", agentID).
		Exist()
	if err != nil {
		return oops.Wrap(err)
	}
	if !agentExists {
		return domain.ErrResourceNotFound
	}

	versionExists, err := v.db.Context(ctx).Table("agent_version").
		Where("id = ? AND agent_id = ? AND deleted_at = 0", versionID, agentID).
		Exist()
	if err != nil {
		return oops.Wrap(err)
	}
	if !versionExists {
		return domain.ErrVersionNotFound
	}
	return nil
}
