package domain

type Scope int

const (
	ScopeGlobal  Scope = 0
	ScopePerTask Scope = 1
)

func NewScope(v int) (Scope, error) {
	switch Scope(v) {
	case ScopeGlobal, ScopePerTask:
		return Scope(v), nil
	default:
		return 0, ErrInvalidScope
	}
}

func (s Scope) String() string {
	switch s {
	case ScopeGlobal:
		return "global"
	case ScopePerTask:
		return "per-task"
	default:
		return "unknown"
	}
}
