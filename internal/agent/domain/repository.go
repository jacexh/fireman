package domain

import "context"

type Repository interface {
	Get(ctx context.Context, id string) (*Agent, error)
	Save(ctx context.Context, agent *Agent) error
	Delete(ctx context.Context, id string) error
}

type AgentVersionRepository interface {
	Save(ctx context.Context, av *AgentVersion) error
	CountByAgentID(ctx context.Context, agentID string) (int, error)
}
