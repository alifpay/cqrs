package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/alifpay/cqrs/internal/app/command"
	"github.com/alifpay/cqrs/internal/app/query"
	"github.com/alifpay/cqrs/internal/domain/customer"
	"github.com/alifpay/cqrs/internal/port"
	"github.com/google/uuid"
)

type CustomerHandler struct {
	cmdHandler *command.CustomerHandler
	queries    *query.CustomerQuery
}

func NewCustomerHandler(cmd *command.CustomerHandler, q *query.CustomerQuery) *CustomerHandler {
	return &CustomerHandler{cmdHandler: cmd, queries: q}
}

func (h *CustomerHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/customers", h.create)
	mux.HandleFunc("GET /api/customers", h.list)
	mux.HandleFunc("GET /api/customers/{id}", h.getByID)
}

type createCustomerRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
}

func (h *CustomerHandler) create(w http.ResponseWriter, r *http.Request) {
	var req createCustomerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	id, err := h.cmdHandler.Create(r.Context(), customer.CreateCustomer{
		FullName: req.FullName,
		Email:    req.Email,
		Phone:    req.Phone,
	})
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"id": id.String()})
}

func (h *CustomerHandler) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	view, err := h.queries.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "customer not found")
		return
	}

	writeJSON(w, http.StatusOK, view)
}

func (h *CustomerHandler) list(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	views, err := h.queries.List(r.Context(), limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if views == nil {
		views = []port.CustomerView{}
	}

	writeJSON(w, http.StatusOK, views)
}
