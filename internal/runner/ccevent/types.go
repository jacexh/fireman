package ccevent

const (
	TypeAssistant         = "assistant"
	TypeToolUse           = "tool_use"
	TypeToolResult        = "tool_result"
	TypePermissionRequest = "permission_request"
	TypeFileChanged       = "file_changed"
	TypeSystemError       = "system_error"
)

type Event struct {
	Type      string `json:"type"`
	SubType   string `json:"subtype,omitempty"`
	Text      string `json:"text,omitempty"`
	Streaming bool   `json:"streaming,omitempty"`
	Tool      string `json:"tool,omitempty"`
	Input     string `json:"input,omitempty"`
	Output    string `json:"output,omitempty"`
	Status    string `json:"status,omitempty"`
	RequestID string `json:"request_id,omitempty"`
	Command   string `json:"command,omitempty"`
	Path      string `json:"path,omitempty"`
	Action    string `json:"action,omitempty"`
	Message   string `json:"message,omitempty"`
}
