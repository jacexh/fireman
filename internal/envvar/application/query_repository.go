package application

import "context"

type QueryRepository interface {
	ListByUserID(ctx context.Context, userID string) ([]*EnvVarDTO, error)
	ExistsByUserIDAndKey(ctx context.Context, userID, key string) (bool, error)
}
