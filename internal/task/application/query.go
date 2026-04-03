package application

type QueryListTasks struct {
	UserID string
	Limit  int
	Cursor string
}
