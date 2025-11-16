package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	db "pr-reviewer-service/db/sqlc"
	"pr-reviewer-service/services"

	"github.com/gorilla/mux"
)

type PullRequestHandler struct {
	queries *db.Queries
	service *services.PullRequestService
}

type PullRequestResponse struct {
	ExternalID string    `json:"external_id"`
	Title      string    `json:"title"`
	AuthorID   int64     `json:"author_id"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	MergedAt   time.Time `json:"merged_at,omitempty"`
}

type createPullRequestRequest struct {
	ExternalID string `json:"external_id"`
	Title      string `json:"title"`
	AuthorID   int64  `json:"author_id"`
	Status     string `json:"status"`
}

type updatePullRequestStatusRequest struct {
	Status string `json:"status"`
}

func NewPullRequestHandler(q *db.Queries, svc *services.PullRequestService) *PullRequestHandler {
	return &PullRequestHandler{
		queries: q,
		service: svc,
	}
}

// POST /pull-requests
func (h *PullRequestHandler) CreatePullRequest(w http.ResponseWriter, r *http.Request) {
	var req createPullRequestRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "INVALID_BODY", "Invalid request body format")
		return
	}

	if req.ExternalID == "" {
		respondWithError(w, http.StatusBadRequest, "MISSING_FIELD", "external_id is required")
		return
	}
	if req.Title == "" {
		respondWithError(w, http.StatusBadRequest, "MISSING_FIELD", "title is required")
		return
	}
	if req.AuthorID == 0 {
		respondWithError(w, http.StatusBadRequest, "MISSING_FIELD", "author_id is required")
		return
	}

	pr, err := h.service.CreatePullRequest(r.Context(), services.CreatePullRequestParams{
		ExternalID: req.ExternalID,
		Title:      req.Title,
		AuthorID:   req.AuthorID,
		Status:     req.Status,
	})
	if err != nil {
		if respondWithServiceError(w, err) {
			return
		}
		respondWithError(w, http.StatusInternalServerError, "UNEXPECTED_ERROR", "Failed to create pull request")
		return
	}

	respondWithJSON(w, http.StatusCreated, toPullRequestResponse(pr))
}

// GET /pull-requests/{id}
func (h *PullRequestHandler) GetPullRequest(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	prExternalID := vars["id"]

	pr, err := h.queries.GetPullRequestByExternalID(r.Context(), prExternalID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "PR_NOT_FOUND", "Pull request not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Database error when getting pull request")
		return
	}

	respondWithJSON(w, http.StatusOK, toPullRequestResponse(pr))
}

// GET /pull-requests?limit=10&offset=0
func (h *PullRequestHandler) ListPullRequests(w http.ResponseWriter, r *http.Request) {
	limit := getIntQueryParam(r, "limit", 10)
	offset := getIntQueryParam(r, "offset", 0)

	if limit <= 0 || limit > 100 {
		respondWithError(w, http.StatusBadRequest, "INVALID_LIMIT", "limit must be between 1 and 100")
		return
	}
	if offset < 0 {
		respondWithError(w, http.StatusBadRequest, "INVALID_OFFSET", "offset must be positive")
		return
	}

	prs, err := h.queries.ListPullRequests(r.Context(), db.ListPullRequestsParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Failed to get pull requests")
		return
	}

	var prResponses []PullRequestResponse
	for _, pr := range prs {
		prResponses = append(prResponses, toPullRequestResponse(pr))
	}

	respondWithJSON(w, http.StatusOK, prResponses)
}

// PATCH /pull-requests/{id}/status
func (h *PullRequestHandler) UpdatePullRequestStatus(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	prExternalID := vars["id"]

	pr, err := h.queries.GetPullRequestByExternalID(r.Context(), prExternalID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "PR_NOT_FOUND", "Pull request not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Database error when getting pull request")
		return
	}

	var req updatePullRequestStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "INVALID_BODY", "Invalid request body format")
		return
	}

	status := strings.ToUpper(strings.TrimSpace(req.Status))
	if status == "" {
		respondWithError(w, http.StatusBadRequest, "INVALID_STATUS", "status cannot be empty")
		return
	}

	if strings.EqualFold(pr.Status.String, "MERGED") && status == "MERGED" {
		respondWithError(w, http.StatusConflict, "PR_ALREADY_MERGED", "Pull request is already merged")
		return
	}

	updatedPR, err := h.queries.UpdatePullRequestStatusSimple(r.Context(), db.UpdatePullRequestStatusSimpleParams{
		ExternalID: prExternalID,
		Status:     status,
	})
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "PR_NOT_FOUND", "Pull request not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_UPDATE_FAIL", "Failed to update pull request status")
		return
	}

	respondWithJSON(w, http.StatusOK, toPullRequestResponse(updatedPR))
}

// DELETE /pull-requests/{id}
func (h *PullRequestHandler) DeletePullRequest(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	prExternalID := vars["id"]

	_, err := h.queries.GetPullRequestByExternalID(r.Context(), prExternalID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "PR_NOT_FOUND", "Pull request not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Database error")
		return
	}

	err = h.queries.DeletePullRequest(r.Context(), prExternalID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_DELETE_FAIL", "Failed to delete pull request")
		return
	}

	respondWithJSON(w, http.StatusNoContent, nil)
}

func toPullRequestResponse(pr db.PullRequest) PullRequestResponse {
	var mergedAt time.Time
	if pr.MergedAt.Valid {
		mergedAt = pr.MergedAt.Time
	}

	return PullRequestResponse{
		ExternalID: pr.ExternalID,
		Title:      pr.Title,
		AuthorID:   pr.AuthorID,
		Status:     pr.Status.String,
		CreatedAt:  pr.CreatedAt,
		UpdatedAt:  pr.UpdatedAt,
		MergedAt:   mergedAt,
	}
}
