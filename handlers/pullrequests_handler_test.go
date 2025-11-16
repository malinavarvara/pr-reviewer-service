package handlers_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	db "pr-reviewer-service/db/sqlc"
	"pr-reviewer-service/handlers"
	"pr-reviewer-service/services"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

var (
	handlerDB        *sql.DB
	handlerContainer *postgres.PostgresContainer
)

func TestMain(m *testing.M) {
	ctx := context.Background()
	container, err := postgres.Run(ctx, "postgres:12-alpine",
		postgres.WithDatabase("pr_reviewer"),
		postgres.WithUsername("reviewer"),
		postgres.WithPassword("secret"),
	)
	if err != nil {
		panic(err)
	}
	handlerContainer = container

	connStr, err := handlerContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		panic(err)
	}
	handlerDB, err = sql.Open("postgres", connStr)
	if err != nil {
		panic(err)
	}
	if err := waitForHandlerDB(ctx, handlerDB); err != nil {
		panic(err)
	}
	if err := runHandlerMigrations(handlerDB); err != nil {
		panic(err)
	}

	code := m.Run()

	if handlerDB != nil {
		handlerDB.Close()
	}
	if handlerContainer != nil {
		handlerContainer.Terminate(ctx)
	}
	os.Exit(code)
}

func waitForHandlerDB(ctx context.Context, dbConn *sql.DB) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	for {
		if err := dbConn.PingContext(ctx); err == nil {
			return nil
		} else if ctx.Err() != nil {
			return err
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func runHandlerMigrations(dbConn *sql.DB) error {
	path := filepath.Join("..", "db", "migration", "000001_init_schema.up.sql")
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	statements := strings.Split(string(content), ";")
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" {
			continue
		}
		if _, err := dbConn.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func resetHandlerDB(t *testing.T) {
	t.Helper()
	_, err := handlerDB.Exec(`TRUNCATE TABLE pull_request_reviewers, pull_requests, users, teams RESTART IDENTITY CASCADE`)
	require.NoError(t, err)
}

func TestPullRequestHandler_CreateAndUpdate(t *testing.T) {
	ctx := context.Background()
	store := db.NewStore(handlerDB)
	service := services.NewPullRequestService(store)
	service.SetRandSource(rand.New(rand.NewSource(1)))
	queries := db.New(handlerDB)
	handler := handlers.NewPullRequestHandler(queries, service)

	resetHandlerDB(t)

	teamID := createHandlerTeam(t, queries, "team-core")
	author := createHandlerUser(t, queries, "u-author", teamID)
	createHandlerUser(t, queries, "u-bob", teamID)
	createHandlerUser(t, queries, "u-carol", teamID)

	body := `{"external_id":"pr-handler","title":"Handler PR","author_id":` + fmt.Sprint(author) + `}`
	req := httptest.NewRequest(http.MethodPost, "/pull-requests", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()

	handler.CreatePullRequest(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code)

	var resp handlers.PullRequestResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Equal(t, "pr-handler", resp.ExternalID)
	require.Equal(t, "OPEN", resp.Status)

	statusReq := httptest.NewRequest(http.MethodPatch, "/pull-requests/pr-handler/status", bytes.NewBufferString(`{"status":"MERGED"}`))
	statusReq = mux.SetURLVars(statusReq, map[string]string{"id": "pr-handler"})
	statusRec := httptest.NewRecorder()
	handler.UpdatePullRequestStatus(statusRec, statusReq)
	require.Equal(t, http.StatusOK, statusRec.Code)

	statusReq2 := httptest.NewRequest(http.MethodPatch, "/pull-requests/pr-handler/status", bytes.NewBufferString(`{"status":"MERGED"}`))
	statusReq2 = mux.SetURLVars(statusReq2, map[string]string{"id": "pr-handler"})
	statusRec2 := httptest.NewRecorder()
	handler.UpdatePullRequestStatus(statusRec2, statusReq2)
	require.Equal(t, http.StatusConflict, statusRec2.Code)

	assignments, err := queries.ListReviewerAssignmentsByPullRequest(ctx, getPullRequestID(t, queries, "pr-handler"))
	require.NoError(t, err)
	require.Len(t, assignments, 2, "expected two auto-assigned reviewers")
}

func TestPullRequestHandler_AssignReviewerLimitReached(t *testing.T) {
	ctx := context.Background()
	resetHandlerDB(t)
	queries := db.New(handlerDB)
	service := services.NewPullRequestService(db.NewStore(handlerDB))
	service.SetRandSource(rand.New(rand.NewSource(2)))
	handler := handlers.NewPullRequestHandler(queries, service)

	teamID := createHandlerTeam(t, queries, "team-core")
	author := createHandlerUser(t, queries, "u-author", teamID)
	createHandlerUser(t, queries, "u-bob", teamID)
	createHandlerUser(t, queries, "u-carol", teamID)
	reviewerExtra := createHandlerUser(t, queries, "u-david", teamID)

	_, err := service.CreatePullRequest(ctx, services.CreatePullRequestParams{
		ExternalID: "pr-limit",
		Title:      "Limit",
		AuthorID:   author,
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/pull-requests/pr-limit/reviewers", bytes.NewBufferString(fmt.Sprintf(`{"reviewer_id":%d}`, reviewerExtra)))
	req = mux.SetURLVars(req, map[string]string{"id": "pr-limit"})
	rec := httptest.NewRecorder()
	handler.AssignReviewer(rec, req)

	require.Equal(t, http.StatusConflict, rec.Code)
	require.Contains(t, rec.Body.String(), "REVIEWER_LIMIT_REACHED")
}

func TestPullRequestHandler_ReassignReviewer_NoCandidate(t *testing.T) {
	ctx := context.Background()
	resetHandlerDB(t)
	queries := db.New(handlerDB)
	service := services.NewPullRequestService(db.NewStore(handlerDB))
	service.SetRandSource(rand.New(rand.NewSource(3)))
	handler := handlers.NewPullRequestHandler(queries, service)

	teamID := createHandlerTeam(t, queries, "team-core")
	author := createHandlerUser(t, queries, "u-author", teamID)
	reviewer1 := createHandlerUser(t, queries, "u-bob", teamID)
	reviewer2 := createHandlerUser(t, queries, "u-carol", teamID)

	pr, err := service.CreatePullRequest(ctx, services.CreatePullRequestParams{
		ExternalID: "pr-reassign",
		Title:      "Reassign",
		AuthorID:   author,
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPatch, "/pull-requests/pr-reassign/reviewers/u-bob", nil)
	req = mux.SetURLVars(req, map[string]string{
		"pr_id":       "pr-reassign",
		"reviewer_id": "u-bob",
	})
	rec := httptest.NewRecorder()
	handler.ReassignReviewer(rec, req)

	require.Equal(t, http.StatusConflict, rec.Code)
	require.Contains(t, rec.Body.String(), "NO_REVIEWER_AVAILABLE")

	assignments, err := queries.ListReviewerAssignmentsByPullRequest(ctx, pr.ID)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{reviewer1, reviewer2}, []int64{assignments[0].ReviewerID, assignments[1].ReviewerID})
}

func createHandlerTeam(t *testing.T, queries *db.Queries, externalID string) int64 {
	t.Helper()
	team, err := queries.CreateTeam(context.Background(), db.CreateTeamParams{
		ExternalID:  externalID,
		Description: sql.NullString{String: externalID, Valid: true},
	})
	require.NoError(t, err)
	return team.ID
}

func createHandlerUser(t *testing.T, queries *db.Queries, externalID string, teamID int64) int64 {
	t.Helper()
	user, err := queries.CreateUser(context.Background(), db.CreateUserParams{
		ExternalID: externalID,
		Username:   externalID,
		IsActive:   sql.NullBool{Bool: true, Valid: true},
		TeamID:     teamID,
	})
	require.NoError(t, err)
	return user.ID
}

func getPullRequestID(t *testing.T, queries *db.Queries, externalID string) int64 {
	t.Helper()
	pr, err := queries.GetPullRequestByExternalID(context.Background(), externalID)
	require.NoError(t, err)
	return pr.ID
}
