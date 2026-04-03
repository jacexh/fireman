package domain

import "context"

// Repository defines persistence operations for Installation aggregates.
type Repository interface {
	GetByUserAndResource(ctx context.Context, userID string, resourceType ResourceType, resourceID string) (*Installation, error)
	Save(ctx context.Context, inst *Installation) error
	Delete(ctx context.Context, id string) error
}
