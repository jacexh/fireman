package application

type MarketplacePluginDTO struct {
	ID           string
	AuthorID     string
	Name         string
	Description  string
	Type         int8
	InstallCount int64
	Installed    bool
	PublishedAt  int64
	CreatedAt    int64
}

type MarketplacePluginDetailDTO struct {
	ID                 string
	AuthorID           string
	Name               string
	Description        string
	Type               int8
	InstallCount       int64
	Installed          bool
	InstalledVersionID string
	Versions           []*PluginVersionSummaryDTO
	PublishedAt        int64
	CreatedAt          int64
}

type PluginVersionSummaryDTO struct {
	ID            string
	VersionNumber int
	CreatedAt     int64
}

type MarketplaceAgentDTO struct {
	ID           string
	AuthorID     string
	Name         string
	Description  string
	Icon         string
	InstallCount int64
	Installed    bool
	PublishedAt  int64
	CreatedAt    int64
}

type MarketplaceAgentDetailDTO struct {
	ID                 string
	AuthorID           string
	Name               string
	Description        string
	Icon               string
	InstallCount       int64
	Installed          bool
	InstalledVersionID string
	Versions           []*AgentVersionSummaryDTO
	PublishedAt        int64
	CreatedAt          int64
}

type AgentVersionSummaryDTO struct {
	ID            string
	VersionNumber int
	CreatedAt     int64
}
