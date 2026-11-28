package product

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"stockflow/backend/internal/httpx"
)

type Handler struct {
	repo *Repo
}

func NewHandler(repo *Repo) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/products", h.list)
	mux.HandleFunc("POST /api/products", h.create)
	mux.HandleFunc("PUT /api/products/{id}", h.update)
	mux.HandleFunc("DELETE /api/products/{id}", h.delete)
	mux.HandleFunc("POST /api/products/{id}/stock", h.adjustStock)
	mux.HandleFunc("GET /api/products/{id}/movements", h.movements)
}

func badRequest(w http.ResponseWriter, msg string) {
	httpx.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", msg, nil)
}

func writeErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "NOT_FOUND", "product not found", nil)
	case errors.Is(err, ErrSKUExists):
		httpx.WriteError(w, http.StatusConflict, "SKU_ALREADY_EXISTS", "sku already exists", nil)
	case errors.Is(err, ErrSKUInUse):
		httpx.WriteError(w, http.StatusConflict, "SKU_IN_USE", "sku is used by existing orders and cannot be changed", nil)
	case errors.Is(err, ErrHasHistory):
		httpx.WriteError(w, http.StatusConflict, "PRODUCT_HAS_HISTORY", "product has stock history and cannot be deleted", nil)
	default:
		httpx.ServerError(w, err)
	}
}

func pathID(r *http.Request) (int, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	return int(id), err == nil && id > 0
}

func parsePositive(s string, def int) (int, bool) {
	if s == "" {
		return def, true
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 {
		return 0, false
	}
	return n, true
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	page, ok := parsePositive(q.Get("page"), 1)
	if !ok {
		badRequest(w, "page must be a positive integer")
		return
	}
	limit, ok := parsePositive(q.Get("limit"), 10)
	if !ok {
		badRequest(w, "limit must be a positive integer")
		return
	}
	if limit > 100 {
		limit = 100
	}

	status := q.Get("status")
	switch status {
	case "", "all", "active", "inactive", "low":
	default:
		badRequest(w, "status must be one of: all, active, inactive, low")
		return
	}

	products, total, err := h.repo.List(r.Context(), strings.TrimSpace(q.Get("search")), status, page, limit)
	if err != nil {
		httpx.ServerError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, ListResponse{Data: products, Page: page, Limit: limit, Total: total})
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	var in Input
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		badRequest(w, "invalid JSON body (price must be an integer)")
		return
	}
	if msg := in.Validate(); msg != "" {
		badRequest(w, msg)
		return
	}
	p, err := h.repo.Create(r.Context(), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, p)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		badRequest(w, "invalid product id")
		return
	}
	var in Input
	if err := httpx.DecodeJSON(w, r, &in); err != nil {
		badRequest(w, "invalid JSON body (price must be an integer)")
		return
	}
	if msg := in.Validate(); msg != "" {
		badRequest(w, msg)
		return
	}
	p, err := h.repo.Update(r.Context(), id, in)
	if err != nil {
		writeErr(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, p)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(r)
	if !ok {
		badRequest(w, "invalid product id")
		return
	}
	if err := h.repo.Delete(r.Context(), id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}