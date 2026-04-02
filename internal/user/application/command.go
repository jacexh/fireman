package application

type CommandRegisterUser struct {
	Username string
	Email    string
	Password string
}

type CommandLogin struct {
	Email    string
	Password string
}
