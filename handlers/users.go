package handlers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	db "pr-reviewer-service/db/sqlc"

	"github.com/gorilla/mux"
)

type UserHandler struct {
	queries *db.Queries
}

func NewUserHandler(q *db.Queries) *UserHandler {
	return &UserHandler{queries: q}
}

type UserResponse struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	TeamID   int64  `json:"team_id"`
	IsActive bool   `json:"is_active"`
}

// GET /users/{id}
func (h *UserHandler) GetUserByExternalID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userExternalID := vars["id"]

	user, err := h.queries.GetUserByExternalID(r.Context(), userExternalID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Database error when getting user")
		return
	}

	respondWithJSON(w, http.StatusOK, UserResponse{
		UserID:   user.ExternalID,
		Username: user.Username,
		TeamID:   user.TeamID,
		IsActive: user.IsActive.Bool,
	})
}

// GET /users?limit=10&offset=0
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	limit := getIntQueryParam(r, "limit", 10)
	offset := getIntQueryParam(r, "offset", 0)

	users, err := h.queries.ListUsers(r.Context(), db.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Failed to get users")
		return
	}

	var userResponses []UserResponse
	for _, user := range users {
		userResponses = append(userResponses, UserResponse{
			UserID:   user.ExternalID,
			Username: user.Username,
			TeamID:   user.TeamID,
			IsActive: user.IsActive.Bool,
		})
	}

	respondWithJSON(w, http.StatusOK, userResponses)
}

// POST /users
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req db.CreateUserParams
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "INVALID_BODY", "Invalid request body format")
		return
	}

	if req.ExternalID == "" || req.Username == "" || req.TeamID == 0 {
		respondWithError(w, http.StatusBadRequest, "MISSING_FIELDS", "All fields are required")
		return
	}

	_, err := h.queries.GetTeamByID(r.Context(), req.TeamID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "TEAM_NOT_FOUND", "Team not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Database error")
		return
	}

	newUser, err := h.queries.CreateUser(r.Context(), db.CreateUserParams{
		ExternalID: req.ExternalID,
		Username:   req.Username,
		IsActive:   sql.NullBool{Bool: true, Valid: true},
		TeamID:     req.TeamID,
	})

	if err != nil {
		if strings.Contains(err.Error(), "unique constraint") {
			respondWithError(w, http.StatusConflict, "USER_EXISTS", "User with this external_id already exists")
			return
		}
		respondWithError(w, http.StatusInternalServerError, "DB_CREATE_FAIL", "Failed to create user")
		return
	}

	respondWithJSON(w, http.StatusCreated, UserResponse{
		UserID:   newUser.ExternalID,
		Username: newUser.Username,
		TeamID:   newUser.TeamID,
		IsActive: newUser.IsActive.Bool,
	})
}

// PATCH /users/{id}/active
func (h *UserHandler) SetUserActive(w http.ResponseWriter, r *http.Request) {
	// 1. Извлекаем ID пользователя из path parameters
	vars := mux.Vars(r)
	userExternalID := vars["id"]

	var req db.UpdateUserActiveStatusParams
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "INVALID_BODY", "Invalid request body format")
		return
	}

	updatedUser, err := h.queries.UpdateUserActiveStatus(r.Context(), db.UpdateUserActiveStatusParams{
		ExternalID: userExternalID,
		IsActive:   sql.NullBool{Bool: req.IsActive.Bool, Valid: true},
	})
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "NOT_FOUND", "User not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_UPDATE_FAIL", "Failed to update user status")
		return
	}

	respondWithJSON(w, http.StatusOK, UserResponse{
		UserID:   updatedUser.ExternalID,
		Username: updatedUser.Username,
		TeamID:   updatedUser.TeamID,
		IsActive: updatedUser.IsActive.Bool,
	})
}

// PATCH /users/{id}/team
func (h *UserHandler) UpdateUserTeam(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userExternalID := vars["id"]

	var req db.UpdateUserTeamParams

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "INVALID_BODY", "Invalid request body")
		return
	}

	if req.TeamID == 0 {
		respondWithError(w, http.StatusBadRequest, "MISSING_FIELD", "team_id is required")
		return
	}

	_, err := h.queries.GetTeamByID(r.Context(), req.TeamID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "TEAM_NOT_FOUND", "Team not found")
		return
	}

	updatedUser, err := h.queries.UpdateUserTeam(r.Context(), db.UpdateUserTeamParams{
		ExternalID: userExternalID,
		TeamID:     req.TeamID,
	})
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
		return
	}

	respondWithJSON(w, http.StatusOK, UserResponse{
		UserID:   updatedUser.ExternalID,
		Username: updatedUser.Username,
		TeamID:   updatedUser.TeamID,
		IsActive: updatedUser.IsActive.Bool,
	})
}

// PUT /users/{id}
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userExternalID := vars["id"]

	var req db.UpdateUserParams
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "INVALID_BODY", "Invalid request body format")
		return
	}

	if req.Username == "" || req.TeamID == 0 {
		respondWithError(w, http.StatusBadRequest, "MISSING_FIELDS", "username and team_id are required")
		return
	}

	_, err := h.queries.GetUserByExternalID(r.Context(), userExternalID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
		return
	}

	_, err = h.queries.GetTeamByID(r.Context(), req.TeamID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "TEAM_NOT_FOUND", "Team not found")
		return
	}

	req.ExternalID = userExternalID
	updatedUser, err := h.queries.UpdateUser(r.Context(), req)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_UPDATE_FAIL", "Failed to update user")
		return
	}

	respondWithJSON(w, http.StatusOK, UserResponse{
		UserID:   updatedUser.ExternalID,
		Username: updatedUser.Username,
		TeamID:   updatedUser.TeamID,
		IsActive: updatedUser.IsActive.Bool,
	})
}

// DELETE /users/{id}
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userExternalID := vars["id"]

	_, err := h.queries.GetUserByExternalID(r.Context(), userExternalID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_ERROR", "Database error")
		return
	}

	err = h.queries.DeleteUser(r.Context(), userExternalID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "DB_DELETE_FAIL", "Failed to delete user")
		return
	}

	respondWithJSON(w, http.StatusNoContent, nil)
}
