package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	db "pr-reviewer-service/db/sqlc"
	"pr-reviewer-service/services"

	"github.com/gorilla/mux"
)

// POST /pull-requests/{id}/reviewers
func (h *PullRequestHandler) AssignReviewer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	prExternalID := vars["id"]

	var req struct {
		ReviewerID int64 `json:"reviewer_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "INVALID_BODY", "Invalid request body format")
		return
	}

	if req.ReviewerID == 0 {
		respondWithError(w, http.StatusBadRequest, "MISSING_FIELD", "reviewer_id is required")
		return
	}

	pr, err := h.queries.GetPullRequestByExternalID(r.Context(), prExternalID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "PR_NOT_FOUND", "Pull request not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Database error when getting pull request")
		return
	}

	if strings.EqualFold(pr.Status.String, "MERGED") {
		respondWithError(w, http.StatusConflict, "PR_ALREADY_MERGED", "Cannot modify reviewers for a merged pull request")
		return
	}

	assignments, err := h.queries.ListReviewerAssignmentsByPullRequest(r.Context(), pr.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Failed to load current reviewers")
		return
	}

	if len(assignments) >= 2 {
		respondWithError(w, http.StatusConflict, "REVIEWER_LIMIT_REACHED", "Pull request already has maximum number of reviewers")
		return
	}

	for _, assignment := range assignments {
		if assignment.ReviewerID == req.ReviewerID {
			respondWithError(w, http.StatusConflict, "REVIEWER_ALREADY_ASSIGNED", "Reviewer already assigned to this pull request")
			return
		}
	}

	_, err = h.queries.GetUserByID(r.Context(), req.ReviewerID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "REVIEWER_NOT_FOUND", "Reviewer not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Database error when checking reviewer")
		return
	}

	assignment, err := h.queries.AssignReviewer(r.Context(), db.AssignReviewerParams{
		PullRequestID: pr.ID,
		ReviewerID:    req.ReviewerID,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ASSIGN_FAIL", "Failed to assign reviewer")
		return
	}

	respondWithJSON(w, http.StatusCreated, map[string]interface{}{
		"assignment_id":   assignment.ID,
		"pull_request_id": prExternalID,
		"reviewer_id":     req.ReviewerID,
		"assigned_at":     assignment.AssignedAt,
	})
}

// GET /pull-requests/{id}/reviewers
func (h *PullRequestHandler) GetReviewersByPullRequest(w http.ResponseWriter, r *http.Request) {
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

	reviewers, err := h.queries.GetReviewersByPullRequest(r.Context(), pr.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Failed to get reviewers")
		return
	}

	var reviewerResponses []map[string]interface{}
	for _, reviewer := range reviewers {
		reviewerResponses = append(reviewerResponses, map[string]interface{}{
			"assignment_id":      reviewer.ID,
			"assigned_at":        reviewer.AssignedAt,
			"reviewer_id":        reviewer.ReviewerExternalID,
			"reviewer_username":  reviewer.ReviewerUsername,
			"reviewer_is_active": reviewer.ReviewerIsActive.Bool,
			"reviewer_team_id":   reviewer.ReviewerTeamID,
		})
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"pull_request_id": prExternalID,
		"reviewers":       reviewerResponses,
	})
}

// GET /users/{id}/assigned-pull-requests?limit=10&offset=0
func (h *UserHandler) GetAssignedPullRequests(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userExternalID := vars["id"]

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

	user, err := h.queries.GetUserByExternalID(r.Context(), userExternalID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Database error when getting user")
		return
	}

	assignedPRs, err := h.queries.GetAssignedPullRequestsByUser(r.Context(), db.GetAssignedPullRequestsByUserParams{
		ReviewerID: user.ID,
		Limit:      limit,
		Offset:     offset,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Failed to get assigned pull requests")
		return
	}

	var prResponses []map[string]interface{}
	for _, pr := range assignedPRs {
		prResponses = append(prResponses, map[string]interface{}{
			"external_id": pr.ExternalID,
			"title":       pr.Title,
			"status":      pr.Status.String,
			"created_at":  pr.CreatedAt,
		})
	}

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"user_id":                userExternalID,
		"assigned_pull_requests": prResponses,
	})
}

// DELETE /pull-requests/{pr_id}/reviewers/{reviewer_id}
func (h *PullRequestHandler) RemoveReviewer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	prExternalID := vars["pr_id"]
	reviewerExternalID := vars["reviewer_id"]

	pr, err := h.queries.GetPullRequestByExternalID(r.Context(), prExternalID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "PR_NOT_FOUND", "Pull request not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Database error when getting pull request")
		return
	}

	if strings.EqualFold(pr.Status.String, "MERGED") {
		respondWithError(w, http.StatusConflict, "PR_ALREADY_MERGED", "Cannot modify reviewers for a merged pull request")
		return
	}

	reviewer, err := h.queries.GetUserByExternalID(r.Context(), reviewerExternalID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "REVIEWER_NOT_FOUND", "Reviewer not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Database error when getting reviewer")
		return
	}

	assignments, err := h.queries.ListReviewerAssignmentsByPullRequest(r.Context(), pr.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Database error when checking reviewers")
		return
	}

	found := false
	for _, assignment := range assignments {
		if assignment.ReviewerID == reviewer.ID {
			found = true
			break
		}
	}

	if !found {
		respondWithError(w, http.StatusNotFound, "REVIEWER_NOT_ASSIGNED", "Reviewer is not assigned to this pull request")
		return
	}

	err = h.queries.RemoveReviewer(r.Context(), db.RemoveReviewerParams{
		PullRequestID: pr.ID,
		ReviewerID:    reviewer.ID,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_REMOVE_FAIL", "Failed to remove reviewer")
		return
	}

	respondWithJSON(w, http.StatusNoContent, nil)
}

// PATCH /pull-requests/{pr_id}/reviewers/{reviewer_id}
func (h *PullRequestHandler) ReassignReviewer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	prExternalID := vars["pr_id"]
	reviewerExternalID := vars["reviewer_id"]

	pr, err := h.queries.GetPullRequestByExternalID(r.Context(), prExternalID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "PR_NOT_FOUND", "Pull request not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Failed to load pull request")
		return
	}

	reviewer, err := h.queries.GetUserByExternalID(r.Context(), reviewerExternalID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "REVIEWER_NOT_FOUND", "Reviewer not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Failed to load reviewer")
		return
	}

	err = h.service.ReassignReviewer(r.Context(), services.ReassignReviewerParams{
		PullRequestID:       pr.ID,
		ReviewerToReplaceID: reviewer.ID,
	})
	if err != nil {
		if respondWithServiceError(w, err) {
			return
		}
		respondWithError(w, http.StatusInternalServerError, "UNEXPECTED_ERROR", "Failed to reassign reviewer")
		return
	}

	respondWithJSON(w, http.StatusNoContent, nil)
}
