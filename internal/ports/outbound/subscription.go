package outbound

import (
	"context"

	"sub-aggregator/internal/models"

	"github.com/google/uuid"
)

type SubscriptionRepository interface {
	GetSubs(ctx context.Context) ([]models.Subscription, error)
	GetSub(ctx context.Context, id uuid.UUID) (models.Subscription, error)
	CreateSub(ctx context.Context, sub models.Subscription) error
	UpdateSub(ctx context.Context, sub models.Subscription) error
	DeleteSub(ctx context.Context, id uuid.UUID) error
	GetSubsTotalPrice(ctx context.Context, userID *string, serviceName *string, from, to *string) (int, error)
}
