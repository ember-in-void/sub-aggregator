package handler

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"

	"sub-aggregator/internal/models"
	"sub-aggregator/internal/ports/inbound"
	"sub-aggregator/pkg/logger"
)

func NewHandler(svc inbound.SubscriptionService, logger *logger.CustomLogger) (*Handler, error) {
	return &Handler{
		svc:    svc,
		logger: logger,
	}, nil
}

type Handler struct {
	svc    inbound.SubscriptionService
	logger *logger.CustomLogger
}

func (h *Handler) GetSubs(w http.ResponseWriter, r *http.Request) {
	subs, err := h.svc.GetSubs(r.Context())
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		h.logger.Error("GetSubs error: %v", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(subs)
}

func (h *Handler) CreateSub(w http.ResponseWriter, r *http.Request) {
	var sub models.Subscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		h.logger.Error("Failed to decode body: %v", err)
		return
	}

	sub.ID = uuid.New()

	if err := h.svc.CreateSub(r.Context(), sub); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		h.logger.Error("Failed to create sub: %v", err)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(sub)
}

func (h *Handler) UpdateSub(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		h.logger.Error("Invalid id: %v", err)
		return
	}
	var sub models.Subscription
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		h.logger.Error("Failed to decode body: %v", err)
		return
	}
	sub.ID = id
	if err := h.svc.UpdateSub(r.Context(), sub); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		h.logger.Error("Failed to update sub: %v", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteSub(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		h.logger.Error("Invalid id: %v", err)
		return
	}
	if err := h.svc.DeleteSub(r.Context(), id); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		h.logger.Error("Failed to delete sub: %v", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetSub(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		h.logger.Error("Invalid id: %v", err)
		return
	}
	sub, err := h.svc.GetSub(r.Context(), id)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		h.logger.Error("Not found: %v", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sub)
}

func (h *Handler) GetSubsTotalPrice(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	serviceName := r.URL.Query().Get("service_name")
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")

	var userIDPtr, serviceNamePtr, fromPtr, toPtr *string
	if userID != "" {
		userIDPtr = &userID
	}
	if serviceName != "" {
		serviceNamePtr = &serviceName
	}
	if from != "" {
		fromPtr = &from
	}
	if to != "" {
		toPtr = &to
	}

	total, err := h.svc.GetSubsTotalPrice(r.Context(), userIDPtr, serviceNamePtr, fromPtr, toPtr)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		h.logger.Error("Failed to get total price: %v", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"total": total})
}
