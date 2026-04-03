package application

import "context"

type QueryRepository interface {
	ListAgents(ctx context.Context, q *QueryListAgents) ([]*AgentListItemDTO, int64, error)
	GetAgent(ctx context.Context, id, userID string) (*AgentDTO, error)
	ListAgentVersions(ctx context.Context, agentID, userID string) ([]*AgentVersionDTO, error)
}
