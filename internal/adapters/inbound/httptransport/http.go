package httptransport

import (
	"context"
	"net/http"

	"sub-aggregator/internal/adapters/inbound/handler"
	"sub-aggregator/internal/ports/inbound"
	"sub-aggregator/pkg/logger"

	_ "sub-aggregator/internal/docs"

	httpSwagger "github.com/swaggo/http-swagger"
)

type Server struct {
	addr   string
	router *http.ServeMux
	svc    inbound.SubscriptionService
	logger *logger.CustomLogger
	server *http.Server
}

func NewHTTPServer(svc inbound.SubscriptionService, port string, logger *logger.CustomLogger) *Server {
	router := newRouter(svc, logger)

	httpServer := &http.Server{
		Addr:    port,
		Handler: router,
	}

	return &Server{
		addr:   port,
		router: router,
		svc:    svc,
		logger: logger,
		server: httpServer,
	}
}

func newRouter(svc inbound.SubscriptionService, logger *logger.CustomLogger) *http.ServeMux {
	router := http.NewServeMux()
	RegisterRouters(svc, router, logger)
	return router
}

func (s *Server) Serve() error {
	return s.server.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

func RegisterRouters(svc inbound.SubscriptionService, router *http.ServeMux, logger *logger.CustomLogger) {
	h, err := handler.NewHandler(svc, logger)
	if err != nil {
		logger.Error("failed to create handler:", err)
	}

	logger.Info("Registering routes...")
	router.Handle("/swagger/", httpSwagger.WrapHandler)
	router.HandleFunc("GET /subscriptions", h.GetSubs)
	router.HandleFunc("GET /subscriptions/{id}", h.GetSub)
	router.HandleFunc("POST /subscriptions", h.CreateSub)
	router.HandleFunc("PUT /subscriptions/{id}", h.UpdateSub)
	router.HandleFunc("DELETE /subscriptions/{id}", h.DeleteSub)
	router.HandleFunc("DELETE /subscriptions/total", h.GetSubsTotalPrice)

	logger.Info("Routes registered.")
}
