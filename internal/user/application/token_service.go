package application

type TokenService interface {
	Generate(userID string) (string, error)
}
