package handlers_test

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/stretchr/testify/require"

	db "pr-reviewer-service/db/sqlc"
	"pr-reviewer-service/handlers"
)

func TestPullRequestHandler_UpdateStatus_NotFound(t *testing.T) {
	h, mock, cleanup := newMockPullRequestHandler(t)
	defer cleanup()

	query := regexp.QuoteMeta(`SELECT id, external_id, title, author_id, status, created_at, updated_at, merged_at FROM pull_requests WHERE external_id = $1 LIMIT 1`)
	mock.ExpectQuery(query).
		WithArgs("pr-missing").
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPatch, "/pull-requests/pr-missing/status", bytes.NewBufferString(`{"status":"MERGED"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "pr-missing"})
	rec := httptest.NewRecorder()

	h.UpdatePullRequestStatus(rec, req)

	require.Equal(t, http.StatusNotFound, rec.Code)
	require.Contains(t, rec.Body.String(), "PR_NOT_FOUND")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPullRequestHandler_UpdateStatus_InvalidBody(t *testing.T) {
	h, mock, cleanup := newMockPullRequestHandler(t)
	defer cleanup()

	query := regexp.QuoteMeta(`SELECT id, external_id, title, author_id, status, created_at, updated_at, merged_at FROM pull_requests WHERE external_id = $1 LIMIT 1`)
	rows := sqlmock.NewRows([]string{
		"id", "external_id", "title", "author_id", "status", "created_at", "updated_at", "merged_at",
	}).AddRow(1, "pr", "title", 1, "OPEN", time.Now(), time.Now(), nil)
	mock.ExpectQuery(query).WithArgs("pr").WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodPatch, "/pull-requests/pr/status", bytes.NewBufferString(`invalid`))
	req = mux.SetURLVars(req, map[string]string{"id": "pr"})
	rec := httptest.NewRecorder()
	h.UpdatePullRequestStatus(rec, req)

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPullRequestHandler_AssignReviewer_MergedPR(t *testing.T) {
	h, mock, cleanup := newMockPullRequestHandler(t)
	defer cleanup()

	now := time.Now()
	prRows := sqlmock.NewRows([]string{
		"id", "external_id", "title", "author_id", "status", "created_at", "updated_at", "merged_at",
	}).AddRow(1, "pr-merged", "Merged", 10, "MERGED", now, now, now)

	query := regexp.QuoteMeta(`SELECT id, external_id, title, author_id, status, created_at, updated_at, merged_at FROM pull_requests WHERE external_id = $1 LIMIT 1`)
	mock.ExpectQuery(query).WithArgs("pr-merged").WillReturnRows(prRows)

	req := httptest.NewRequest(http.MethodPost, "/pull-requests/pr-merged/reviewers", bytes.NewBufferString(`{"reviewer_id":2}`))
	req = mux.SetURLVars(req, map[string]string{"id": "pr-merged"})
	rec := httptest.NewRecorder()

	h.AssignReviewer(rec, req)

	require.Equal(t, http.StatusConflict, rec.Code)
	require.Contains(t, rec.Body.String(), "PR_ALREADY_MERGED")
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestPullRequestHandler_AssignReviewer_Success(t *testing.T) {
	h, mock, cleanup := newMockPullRequestHandler(t)
	defer cleanup()

	now := time.Now()
	prRows := sqlmock.NewRows([]string{
		"id", "external_id", "title", "author_id", "status", "created_at", "updated_at", "merged_at",
	}).AddRow(5, "pr-open", "Open PR", 1, "OPEN", now, now, nil)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, external_id, title, author_id, status, created_at, updated_at, merged_at FROM pull_requests WHERE external_id = $1 LIMIT 1`)).
		WithArgs("pr-open").
		WillReturnRows(prRows)

	assignmentsRows := sqlmock.NewRows([]string{"id", "pull_request_id", "reviewer_id", "assigned_at"})
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, pull_request_id, reviewer_id, assigned_at FROM pull_request_reviewers WHERE pull_request_id = $1 ORDER BY assigned_at`)).
		WithArgs(int64(5)).
		WillReturnRows(assignmentsRows)

	userRows := sqlmock.NewRows([]string{
		"id", "external_id", "username", "is_active", "team_id", "created_at", "updated_at",
	}).AddRow(2, "u-bob", "Bob", true, 1, now, now)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT id, external_id, username, is_active, team_id, created_at, updated_at FROM users WHERE id = $1 LIMIT 1`)).
		WithArgs(int64(2)).
		WillReturnRows(userRows)

	assignRows := sqlmock.NewRows([]string{
		"id", "pull_request_id", "reviewer_id", "assigned_at",
	}).AddRow(10, 5, 2, now)
	mock.ExpectQuery(`INSERT INTO pull_request_reviewers`).
		WithArgs(int64(5), int64(2)).
		WillReturnRows(assignRows)

	req := httptest.NewRequest(http.MethodPost, "/pull-requests/pr-open/reviewers", bytes.NewBufferString(`{"reviewer_id":2}`))
	req = mux.SetURLVars(req, map[string]string{"id": "pr-open"})
	rec := httptest.NewRecorder()

	h.AssignReviewer(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	require.Contains(t, rec.Body.String(), `"assignment_id":10`)
	require.NoError(t, mock.ExpectationsWereMet())
}

func newMockPullRequestHandler(t *testing.T) (*handlers.PullRequestHandler, sqlmock.Sqlmock, func()) {
	t.Helper()
	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)

	queries := db.New(mockDB)
	handler := handlers.NewPullRequestHandler(queries, nil)

	return handler, mock, func() {
		mockDB.Close()
	}
}
