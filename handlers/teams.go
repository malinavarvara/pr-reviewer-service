package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	db "pr-reviewer-service/db/sqlc"

	"github.com/gorilla/mux"
)

type TeamHandler struct {
	queries *db.Queries
	dbConn  *sql.DB
}

func NewTeamHandler(q *db.Queries, dbConn *sql.DB) *TeamHandler {
	return &TeamHandler{queries: q, dbConn: dbConn}
}

type TeamResponse struct {
	TeamID      string `json:"team_id"`
	Description string `json:"description"`
}

type createTeamRequest struct {
	ExternalID  string `json:"external_id"`
	Description string `json:"description"`
}

type updateTeamRequest struct {
	Description string `json:"description"`
}

// (POST /teams)
func (h *TeamHandler) AddTeam(w http.ResponseWriter, r *http.Request) {
	var req createTeamRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "INVALID_BODY", "Invalid request body format")
		return
	}

	if req.ExternalID == "" {
		respondWithError(w, http.StatusBadRequest, "MISSING_FIELD", "external_id is required")
		return
	}

	tx, err := h.dbConn.BeginTx(r.Context(), nil)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Failed to start transaction")
		return
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		} else if err != nil {
			tx.Rollback()
		} else {
			if commitErr := tx.Commit(); commitErr != nil {
				respondWithError(w, http.StatusInternalServerError, "DB_COMMIT_FAIL", "Transaction commit failed")
			}
		}
	}()

	qtx := h.queries.WithTx(tx)

	_, err = qtx.GetTeamByExternalID(r.Context(), req.ExternalID)
	if err == nil {
		err = errors.New("team exists")
		respondWithError(w, http.StatusConflict, "TEAM_EXISTS", "Team name already exists")
		return
	}

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusInternalServerError, "DB_READ_ERROR", "Database error when checking team existence")
		return
	}

	err = nil

	team, err := qtx.CreateTeam(r.Context(), db.CreateTeamParams{
		ExternalID:  req.ExternalID,
		Description: toNullString(req.Description),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_CREATE_TEAM_FAIL", "Failed to create team")
		return
	}

	respondWithJSON(w, http.StatusCreated, TeamResponse{
		TeamID:      team.ExternalID,
		Description: team.Description.String,
	})
}

// GET /teams/{id}
func (h *TeamHandler) GetTeam(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	teamExternalID := vars["id"]

	team, err := h.queries.GetTeamByExternalID(r.Context(), teamExternalID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "TEAM_NOT_FOUND", "Team not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Database error when getting team")
		return
	}

	respondWithJSON(w, http.StatusOK, TeamResponse{
		TeamID:      team.ExternalID,
		Description: team.Description.String,
	})
}

// GET /teams?limit=10&offset=0
func (h *TeamHandler) ListTeams(w http.ResponseWriter, r *http.Request) {
	limit := getIntQueryParam(r, "limit", 10)
	offset := getIntQueryParam(r, "offset", 0)

	teams, err := h.queries.ListTeams(r.Context(), db.ListTeamsParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Failed to get teams")
		return
	}

	var teamResponses []TeamResponse
	for _, team := range teams {
		teamResponses = append(teamResponses, TeamResponse{
			TeamID:      team.ExternalID,
			Description: team.Description.String,
		})
	}

	respondWithJSON(w, http.StatusOK, teamResponses)
}

// GET /teams/{id}/users/active
func (h *TeamHandler) ListActiveTeamUsers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	teamExternalID := vars["id"]

	team, err := h.queries.GetTeamByExternalID(r.Context(), teamExternalID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "TEAM_NOT_FOUND", "Team not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Database error")
		return
	}

	users, err := h.queries.ListActiveUsersByTeam(r.Context(), team.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Failed to get team users")
		return
	}

	var userResponses []UserResponse
	for _, user := range users {
		userResponses = append(userResponses, UserResponse{
			UserID:   user.ExternalID,
			Username: user.Username,
			TeamID:   team.ID,
			IsActive: user.IsActive.Bool,
		})
	}

	respondWithJSON(w, http.StatusOK, userResponses)
}

// GET /teams/{id}/users
func (h *TeamHandler) ListAllTeamUsers(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	teamExternalID := vars["id"]

	team, err := h.queries.GetTeamByExternalID(r.Context(), teamExternalID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "TEAM_NOT_FOUND", "Team not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Database error")
		return
	}

	users, err := h.queries.ListUsersByTeamID(r.Context(), team.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Failed to get team users")
		return
	}

	var userResponses []UserResponse
	for _, user := range users {
		userResponses = append(userResponses, UserResponse{
			UserID:   user.ExternalID,
			Username: user.Username,
			TeamID:   team.ID,
			IsActive: user.IsActive.Bool,
		})
	}

	respondWithJSON(w, http.StatusOK, userResponses)
}

// PUT /teams/{id}
func (h *TeamHandler) UpdateTeam(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	teamExternalID := vars["id"]

	var req updateTeamRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "INVALID_BODY", "Invalid request body format")
		return
	}

	updatedTeam, err := h.queries.UpdateTeam(r.Context(), db.UpdateTeamParams{
		ExternalID:  teamExternalID,
		Description: toNullString(req.Description),
	})
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "TEAM_NOT_FOUND", "Team not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_UPDATE_FAIL", "Failed to update team")
		return
	}

	respondWithJSON(w, http.StatusOK, TeamResponse{
		TeamID:      updatedTeam.ExternalID,
		Description: updatedTeam.Description.String,
	})
}

// DELETE /teams/{id}
func (h *TeamHandler) DeleteTeam(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	teamExternalID := vars["id"]

	_, err := h.queries.GetTeamByExternalID(r.Context(), teamExternalID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "TEAM_NOT_FOUND", "Team not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Database error")
		return
	}

	err = h.queries.DeleteTeam(r.Context(), teamExternalID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_DELETE_FAIL", "Failed to delete team")
		return
	}

	respondWithJSON(w, http.StatusNoContent, nil)
}

func toNullString(value string) sql.NullString {
	if value == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: value, Valid: true}
}
