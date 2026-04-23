package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/alifpay/cqrs/internal/app/command"
	"github.com/alifpay/cqrs/internal/app/query"
	"github.com/alifpay/cqrs/internal/domain/lead"
	"github.com/alifpay/cqrs/internal/port"
	"github.com/google/uuid"
)

type LeadHandler struct {
	cmdHandler *command.LeadHandler
	queries    *query.LeadQuery
}

func NewLeadHandler(cmd *command.LeadHandler, q *query.LeadQuery) *LeadHandler {
	return &LeadHandler{cmdHandler: cmd, queries: q}
}

func (h *LeadHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/leads", h.capture)
	mux.HandleFunc("GET /api/leads", h.list)
	mux.HandleFunc("GET /api/leads/{id}", h.getByID)
	mux.HandleFunc("POST /api/leads/{id}/qualify", h.qualify)
	mux.HandleFunc("POST /api/leads/{id}/convert", h.convert)
	mux.HandleFunc("POST /api/leads/{id}/disqualify", h.disqualify)
}

type captureLeadRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Source   string `json:"source"`
}

func (h *LeadHandler) capture(w http.ResponseWriter, r *http.Request) {
	var req captureLeadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	id, err := h.cmdHandler.Capture(r.Context(), lead.CaptureLead{
		FullName: req.FullName,
		Email:    req.Email,
		Phone:    req.Phone,
		Source:   req.Source,
	})
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"id": id.String()})
}

func (h *LeadHandler) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	view, err := h.queries.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "lead not found")
		return
	}

	writeJSON(w, http.StatusOK, view)
}

func (h *LeadHandler) list(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	views, err := h.queries.List(r.Context(), limit, offset)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if views == nil {
		views = []port.LeadView{}
	}

	writeJSON(w, http.StatusOK, views)
}

func (h *LeadHandler) qualify(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	if err := h.cmdHandler.Qualify(r.Context(), lead.QualifyLead{LeadID: id}); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "qualified"})
}

type convertLeadRequest struct {
	CustomerID uuid.UUID `json:"customer_id"`
}

func (h *LeadHandler) convert(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var req convertLeadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.cmdHandler.Convert(r.Context(), lead.ConvertLead{LeadID: id, CustomerID: req.CustomerID}); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "converted"})
}

type disqualifyLeadRequest struct {
	Reason string `json:"reason"`
}

func (h *LeadHandler) disqualify(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var req disqualifyLeadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.cmdHandler.Disqualify(r.Context(), lead.DisqualifyLead{LeadID: id, Reason: req.Reason}); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "disqualified"})
}
