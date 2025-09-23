package app

import (
	"context"

	"sub-aggregator/internal/models"

	"github.com/google/uuid"
)

func (a *App) GetSubs(ctx context.Context) ([]models.Subscription, error) {
	return a.db.GetSubs(ctx)
}

func (a *App) GetSub(ctx context.Context, id uuid.UUID) (models.Subscription, error) {
	return a.db.GetSub(ctx, id)
}

func (a *App) CreateSub(ctx context.Context, sub models.Subscription) error {
	return a.db.CreateSub(ctx, sub)
}

func (a *App) UpdateSub(ctx context.Context, sub models.Subscription) error {
	return a.db.UpdateSub(ctx, sub)
}

func (a *App) DeleteSub(ctx context.Context, id uuid.UUID) error {
	return a.db.DeleteSub(ctx, id)
}

func (a *App) GetSubsTotalPrice(ctx context.Context, userID *string, serviceName *string, from, to *string) (int, error) {
	return a.db.GetSubsTotalPrice(ctx, userID, serviceName, from, to)
}
