package httptransport

import (
	"context"
	"net/http"
	"strconv"

	"sub-aggregator/internal/ports/inbound"
	"sub-aggregator/pkg/logger"
)

type Server struct {
	addr   string
	router *http.ServeMux
	svc    inbound.SubscriptionService
	logger *logger.CustomLogger
	server *http.Server
}

func NewHTTPServer(svc inbound.SubscriptionService, port int, logger *logger.CustomLogger) *Server {
	router := newRouter(svc, logger)
	addr := ":" + strconv.Itoa(port)

	httpServer := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	return &Server{
		addr:   addr,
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
	mux := http.NewServeMux()
	mux.HandleFunc("")
}
