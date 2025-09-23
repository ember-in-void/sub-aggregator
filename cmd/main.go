// @title Subscription Aggregator API
// @version 1.0
// @description REST API для управления онлайн-подписками пользователей
// @host localhost:8080
// @BasePath /

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"sub-aggregator/internal/adapters/inbound/httptransport"
	"sub-aggregator/internal/adapters/outbound/postgre"
	"sub-aggregator/internal/app"
	"sub-aggregator/internal/configs"
	"sub-aggregator/pkg/logger"
)

func main() {
	logger, err := logger.NewCustomLogger()
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}

	logger.Info("Logger initialization succed")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dsn := configs.BuildPostgresDSN()
	port := configs.BuildHTTPServerAddress()
	mDB, err := postgre.NewPostgresDB(ctx, dsn)
	if err != nil {
		logger.Error("Failed to connect to PostgreSQL:", err)
		cancel()
		return
	}
	logger.Info("Connected to PostgreSQL")
	defer mDB.Close()

	svc := app.NewApp(mDB, logger)

	srv := httptransport.NewHTTPServer(svc, port, logger)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := srv.Serve(); err != nil {
			logger.Error(fmt.Sprintf("Не удалось запустить HTTP сервер: %v", err))
			cancel()
		}
	}()

	logger.Info("MarketFlow приложение запущено и готово к работе.")

	<-stop
	logger.Info("Получен сигнал завершения, останавливаем приложение...")

	cancel()

	ctxShutdown, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()
	if err := srv.Shutdown(ctxShutdown); err != nil {
		logger.Error(fmt.Sprintf("Ошибка при завершении HTTP сервера: %v", err))
	}

	logger.Info("Приложение остановлено корректно.")
}
