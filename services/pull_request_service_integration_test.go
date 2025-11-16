package services_test

import (
	"context"
	"database/sql"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	db "pr-reviewer-service/db/sqlc"
	"pr-reviewer-service/services"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

var (
	testDB    *sql.DB
	container *postgres.PostgresContainer
)

func TestMain(m *testing.M) {
	ctx := context.Background()
	pgContainer, err := postgres.Run(ctx, "postgres:12-alpine",
		postgres.WithDatabase("pr_reviewer"),
		postgres.WithUsername("reviewer"),
		postgres.WithPassword("secret"),
	)
	if err != nil {
		panic(err)
	}
	container = pgContainer

	connStr, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		panic(err)
	}
	testDB, err = sql.Open("postgres", connStr)
	if err != nil {
		panic(err)
	}

	if err := waitForDB(ctx, testDB); err != nil {
		panic(err)
	}
	if err := runMigrations(testDB); err != nil {
		panic(err)
	}

	code := m.Run()

	if testDB != nil {
		testDB.Close()
	}
	if container != nil {
		container.Terminate(ctx)
	}
	os.Exit(code)
}

func waitForDB(ctx context.Context, dbConn *sql.DB) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	for {
		if err := dbConn.PingContext(ctx); err == nil {
			return nil
		} else if ctx.Err() != nil {
			return err
		}
		time.Sleep(250 * time.Millisecond)
	}
}

func runMigrations(dbConn *sql.DB) error {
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

func resetDatabase(t *testing.T) {
	t.Helper()
	_, err := testDB.Exec(`TRUNCATE TABLE pull_request_reviewers, pull_requests, users, teams RESTART IDENTITY CASCADE`)
	require.NoError(t, err)
}

func TestPullRequestServiceIntegration(t *testing.T) {
	ctx := context.Background()
	store := db.NewStore(testDB)
	service := services.NewPullRequestService(store)
	service.SetRandSource(randSource())
	queries := db.New(testDB)

	t.Run("auto assign up to two reviewers", func(t *testing.T) {
		resetDatabase(t)
		teamID := createTeam(t, queries, "team-core")
		author := createUser(t, queries, "u-author", teamID)
		reviewer1 := createUser(t, queries, "u-bob", teamID)
		reviewer2 := createUser(t, queries, "u-carol", teamID)
		createUser(t, queries, "u-david", teamID) // лишний участник, которого не должны назначить

		pr, err := service.CreatePullRequest(ctx, services.CreatePullRequestParams{
			ExternalID: "pr-001",
			Title:      "Feature X",
			AuthorID:   author,
		})
		require.NoError(t, err)

		assignments, err := queries.ListReviewerAssignmentsByPullRequest(ctx, pr.ID)
		require.NoError(t, err)
		require.Len(t, assignments, 2)

		assigned := []int64{assignments[0].ReviewerID, assignments[1].ReviewerID}
		require.ElementsMatch(t, []int64{reviewer1, reviewer2}, assigned)
	})

	t.Run("auto assign single reviewer when only one teammate", func(t *testing.T) {
		resetDatabase(t)
		teamID := createTeam(t, queries, "team-duo")
		author := createUser(t, queries, "u-author", teamID)
		reviewer := createUser(t, queries, "u-bob", teamID)

		pr, err := service.CreatePullRequest(ctx, services.CreatePullRequestParams{
			ExternalID: "pr-002",
			Title:      "Feature Duo",
			AuthorID:   author,
		})
		require.NoError(t, err)

		assignments, err := queries.ListReviewerAssignmentsByPullRequest(ctx, pr.ID)
		require.NoError(t, err)
		require.Len(t, assignments, 1)
		require.Equal(t, reviewer, assignments[0].ReviewerID)
	})

	t.Run("no reviewers when author is alone", func(t *testing.T) {
		resetDatabase(t)
		teamID := createTeam(t, queries, "team-solo")
		author := createUser(t, queries, "u-author", teamID)

		pr, err := service.CreatePullRequest(ctx, services.CreatePullRequestParams{
			ExternalID: "pr-003",
			Title:      "Solo",
			AuthorID:   author,
		})
		require.NoError(t, err)

		assignments, err := queries.ListReviewerAssignmentsByPullRequest(ctx, pr.ID)
		require.NoError(t, err)
		require.Len(t, assignments, 0)
	})

	t.Run("reassign reviewer picks teammate replacement", func(t *testing.T) {
		resetDatabase(t)
		teamID := createTeam(t, queries, "team-core")
		author := createUser(t, queries, "u-author", teamID)
		toReplace := createUser(t, queries, "u-bob", teamID)
		_ = createUser(t, queries, "u-carol", teamID)
		newReviewer := createUser(t, queries, "u-erin", teamID)

		pr, err := service.CreatePullRequest(ctx, services.CreatePullRequestParams{
			ExternalID: "pr-004",
			Title:      "Reassign me",
			AuthorID:   author,
		})
		require.NoError(t, err)

		err = service.ReassignReviewer(ctx, services.ReassignReviewerParams{
			PullRequestID:       pr.ID,
			ReviewerToReplaceID: toReplace,
		})
		require.NoError(t, err)

		assignments, err := queries.ListReviewerAssignmentsByPullRequest(ctx, pr.ID)
		require.NoError(t, err)

		foundNew := false
		for _, a := range assignments {
			require.NotEqual(t, toReplace, a.ReviewerID)
			if a.ReviewerID == newReviewer {
				foundNew = true
			}
		}
		require.True(t, foundNew, "expected new reviewer to be assigned")
	})

	t.Run("reassign reviewer fails for merged PR", func(t *testing.T) {
		resetDatabase(t)
		teamID := createTeam(t, queries, "team-core")
		author := createUser(t, queries, "u-author", teamID)
		reviewer := createUser(t, queries, "u-bob", teamID)
		createUser(t, queries, "u-erin", teamID)

		pr, err := service.CreatePullRequest(ctx, services.CreatePullRequestParams{
			ExternalID: "pr-005",
			Title:      "Merged PR",
			AuthorID:   author,
		})
		require.NoError(t, err)

		_, err = queries.UpdatePullRequestStatusSimple(ctx, db.UpdatePullRequestStatusSimpleParams{
			ExternalID: pr.ExternalID,
			Status:     "MERGED",
		})
		require.NoError(t, err)

		err = service.ReassignReviewer(ctx, services.ReassignReviewerParams{
			PullRequestID:       pr.ID,
			ReviewerToReplaceID: reviewer,
		})
		require.Error(t, err)
		var svcErr *services.ServiceError
		require.ErrorAs(t, err, &svcErr)
		require.Equal(t, "CONFLICT", svcErr.Code)
	})
}

func createTeam(t *testing.T, queries *db.Queries, externalID string) int64 {
	t.Helper()
	team, err := queries.CreateTeam(context.Background(), db.CreateTeamParams{
		ExternalID:  externalID,
		Description: sql.NullString{String: externalID, Valid: true},
	})
	require.NoError(t, err)
	return team.ID
}

func createUser(t *testing.T, queries *db.Queries, externalID string, teamID int64) int64 {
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

func randSource() *rand.Rand {
	return rand.New(rand.NewSource(42))
}
