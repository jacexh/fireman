package application

type CommandCreateEnvVar struct {
	UserID string
	Key    string
	Value  string
	Scope  int
}

type CommandUpdateEnvVar struct {
	UserID string
	ID     string
	Value  string
	Scope  int
}

type CommandDeleteEnvVar struct {
	UserID string
	ID     string
}
