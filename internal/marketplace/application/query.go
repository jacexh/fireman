package application

type QueryListMarketplacePlugins struct {
	UserID string // requesting user (for "installed" badge)
	Search string // LIKE search on name/description
	Type   *int8  // filter by plugin type (nil = all types)
	Offset int
	Limit  int
}

type QueryListMarketplaceAgents struct {
	UserID string
	Search string
	Offset int
	Limit  int
}
