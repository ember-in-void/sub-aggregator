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

type Handler struct {
	svc    inbound.SubscriptionService
	logger *logger.CustomLogger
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
	h, err := NewHandler(svc, logger)
	if err != nil {
		logger.Error("failed to create handler:", err)
	}

	logger.Info("Registering routes...")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /subscriptions", h.getSubs)
	mux.HandleFunc("POST /subscriptions", h.createSub)
	mux.HandleFunc("PUT /subscriptions", h.updateSub)
	mux.HandleFunc("DELETE /subscriptions", h.deleteSub)

	logger.Info("Routes registered.")
}

func NewHandler(svc inbound.SubscriptionService, logger *logger.CustomLogger) (*Handler, error) {
	return &Handler{
		svc:    svc,
		logger: logger,
	}, nil
}

func (h *Handler) getSubs(w http.ResponseWriter, r *http.Request) {
}

func (h *Handler) createSub(w http.ResponseWriter, r *http.Request) {
}

func (h *Handler) updateSub(w http.ResponseWriter, r *http.Request) {
}

func (h *Handler) deleteSub(w http.ResponseWriter, r *http.Request) {
}
