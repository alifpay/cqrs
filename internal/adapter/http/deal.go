package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/alifpay/cqrs/internal/app/command"
	"github.com/alifpay/cqrs/internal/app/query"
	"github.com/alifpay/cqrs/internal/domain/deal"
	"github.com/alifpay/cqrs/internal/port"
	"github.com/google/uuid"
)

type DealHandler struct {
	cmdHandler *command.DealHandler
	queries    *query.DealQuery
}

func NewDealHandler(cmd *command.DealHandler, q *query.DealQuery) *DealHandler {
	return &DealHandler{cmdHandler: cmd, queries: q}
}

func (h *DealHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/deals", h.create)
	mux.HandleFunc("GET /api/deals", h.list)
	mux.HandleFunc("GET /api/deals/{id}", h.getByID)
	mux.HandleFunc("POST /api/deals/{id}/win", h.win)
	mux.HandleFunc("POST /api/deals/{id}/lose", h.lose)
}

type createDealRequest struct {
	CustomerID uuid.UUID `json:"customer_id"`
	Name       string    `json:"name"`
	Amount     float64   `json:"amount"`
}

func (h *DealHandler) create(w http.ResponseWriter, r *http.Request) {
	var req createDealRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	id, err := h.cmdHandler.Create(r.Context(), deal.CreateDeal{
		CustomerID: req.CustomerID,
		Name:       req.Name,
		Amount:     req.Amount,
	})
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"id": id.String()})
}

func (h *DealHandler) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	view, err := h.queries.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "deal not found")
		return
	}

	writeJSON(w, http.StatusOK, view)
}

func (h *DealHandler) list(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	views, err := h.queries.List(r.Context(), limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if views == nil {
		views = []port.DealView{}
	}

	writeJSON(w, http.StatusOK, views)
}

func (h *DealHandler) win(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err := h.cmdHandler.Win(r.Context(), deal.WinDeal{DealID: id}); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "won"})
}

type loseDealRequest struct {
	Reason string `json:"reason"`
}

func (h *DealHandler) lose(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var req loseDealRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.cmdHandler.Lose(r.Context(), deal.LoseDeal{DealID: id, Reason: req.Reason}); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "lost"})
}
