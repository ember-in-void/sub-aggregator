package app

import (
	"sub-aggregator/internal/ports/outbound"
	"sub-aggregator/pkg/logger"
)

type App struct {
	db     outbound.SubscriptionRepository
	logger *logger.CustomLogger
}

func NewApp(db outbound.SubscriptionRepository, logger *logger.CustomLogger) *App {
	return &App{
		db:     db,
		logger: logger,
	}
}
