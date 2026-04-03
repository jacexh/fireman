package application

import "context"

// PluginContent holds plugin file data for injection into runner pods.
type PluginContent struct {
	Name    string
	Type    string // "skill", "hook", "command", "rule"
	Content string
}

// BootstrapData holds all data needed to start a task session.
type BootstrapData struct {
	SystemPrompt string
	Plugins      []PluginContent
	EnvVars      map[string]string
}

// BootstrapFetcher fetches cross-context data needed to start a task.
// Implemented in infrastructure layer — queries plugin, agent, and envvar tables directly.
type BootstrapFetcher interface {
	FetchBootstrapData(ctx context.Context, userID, agentVersionID string, extraPluginVersionIDs []string) (*BootstrapData, error)
}

// Orchestrator manages the K8s pod lifecycle for tasks.
type Orchestrator interface {
	// Provision creates a PVC and Pod for a task. Returns podName and volumeName.
	// Blocks until the Pod is Ready.
	Provision(ctx context.Context, taskID string, envVars map[string]string) (podName string, volumeName string, err error)

	// Deprovision deletes the Pod for a task. PVC is retained.
	Deprovision(ctx context.Context, taskID string) error

	// Reprovision creates a new Pod for a paused task (PVC already exists). Returns new podName.
	Reprovision(ctx context.Context, taskID, volumeName string, envVars map[string]string) (podName string, err error)

	// Cleanup deletes both Pod and PVC for a task.
	Cleanup(ctx context.Context, taskID string) error

	// GetRunnerAddr returns the gRPC address of a running task's Runner.
	GetRunnerAddr(ctx context.Context, podName string) (string, error)
}
