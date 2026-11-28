package order

import (
	"errors"
	"net/http"
	"strconv"

	"stockflow/backend/internal/httpx"
)

type Handler struct {
	repo *Repo
}

func NewHandler(repo *Repo) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/orders", h.create)
	mux.HandleFunc("GET /api/orders/{id}", h.get)
	mux.HandleFunc("POST /api/orders/{id}/cancel", h.cancel)
}

func badRequest(w http.ResponseWriter, msg string) {
	httpx.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", msg, nil)
}

func writeErr(w http.ResponseWriter, err error) {
	var ve *ValidationError
	var ise *InsufficientStockError
	switch {
	case errors.As(err, &ve):
		badRequest(w, ve.Msg)
	case errors.As(err, &ise):
		httpx.WriteError(w, http.StatusConflict, "INSUFFICIENT_STOCK", "insufficient stock", map[string]any{
			"sku":       ise.SKU,
			"available": ise.Available,
			"requested": ise.Requested,
		})
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "NOT_FOUND", "order not found", nil)
	case errors.Is(err, ErrAlreadyCancelled):
		httpx.WriteError(w, http.StatusConflict, "ORDER_ALREADY_CANCELLED", "order is already cancelled", nil)
	default:
		httpx.ServerError(w, err)
	}
}

func pathID(r *http.Request) (int, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	return int(id), err == nil && id > 0
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in CreateInput
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		badRequest(w, "invalid JSON body (qty must be an integer)")
		return
	}
	if msg := in.Validate(); msg != "" {
		badRequest(w, msg)
		return
	}

	id, err := h.repo.Create(r.Context(), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	o, err := h.repo.Get(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, o)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		badRequest(w, "invalid order id")
		return
	}
	o, err := h.repo.Get(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, o)
}