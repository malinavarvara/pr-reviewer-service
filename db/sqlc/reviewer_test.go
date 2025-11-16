package db

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAssignReviewer(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	now := time.Now()

	tests := []struct {
		name        string
		arg         AssignReviewerParams
		mock        func()
		expected    PullRequestReviewer
		expectedErr bool
	}{
		{
			name: "Success",
			arg: AssignReviewerParams{
				PullRequestID: 1,
				ReviewerID:    2,
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "pull_request_id", "reviewer_id", "assigned_at"}).
					AddRow(1, 1, 2, now)
				mock.ExpectQuery("INSERT INTO pull_request_reviewers").
					WithArgs(int64(1), int64(2)).
					WillReturnRows(rows)
			},
			expected: PullRequestReviewer{
				ID:            1,
				PullRequestID: 1,
				ReviewerID:    2,
				AssignedAt:    now,
			},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.AssignReviewer(context.Background(), tt.arg)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected.ID, result.ID)
				assert.Equal(t, tt.expected.PullRequestID, result.PullRequestID)
				assert.Equal(t, tt.expected.ReviewerID, result.ReviewerID)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestCountAssignedPullRequestsByUser(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	tests := []struct {
		name        string
		reviewerID  int64
		mock        func()
		expected    int64
		expectedErr bool
	}{
		{
			name:       "Success with count",
			reviewerID: 1,
			mock: func() {
				rows := sqlmock.NewRows([]string{"count"}).
					AddRow(5)
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM pull_request_reviewers").
					WithArgs(int64(1)).
					WillReturnRows(rows)
			},
			expected:    5,
			expectedErr: false,
		},
		{
			name:       "Zero count",
			reviewerID: 999,
			mock: func() {
				rows := sqlmock.NewRows([]string{"count"}).
					AddRow(0)
				mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM pull_request_reviewers").
					WithArgs(int64(999)).
					WillReturnRows(rows)
			},
			expected:    0,
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.CountAssignedPullRequestsByUser(context.Background(), tt.reviewerID)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetAssignedPullRequestsByUser(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	now := time.Now()

	tests := []struct {
		name        string
		arg         GetAssignedPullRequestsByUserParams
		mock        func()
		expected    []GetAssignedPullRequestsByUserRow
		expectedErr bool
	}{
		{
			name: "Success with multiple pull requests",
			arg: GetAssignedPullRequestsByUserParams{
				ReviewerID: 1,
				Limit:      10,
				Offset:     0,
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"external_id", "title", "status", "created_at"}).
					AddRow("PR-1", "First PR", "open", now).
					AddRow("PR-2", "Second PR", "closed", now.Add(-time.Hour))
				mock.ExpectQuery("SELECT pr.external_id, pr.title, pr.status, pr.created_at FROM pull_request_reviewers r").
					WithArgs(int64(1), int32(10), int32(0)).
					WillReturnRows(rows)
			},
			expected: []GetAssignedPullRequestsByUserRow{
				{
					ExternalID: "PR-1",
					Title:      "First PR",
					Status:     sql.NullString{String: "open", Valid: true},
					CreatedAt:  now,
				},
				{
					ExternalID: "PR-2",
					Title:      "Second PR",
					Status:     sql.NullString{String: "closed", Valid: true},
					CreatedAt:  now.Add(-time.Hour),
				},
			},
			expectedErr: false,
		},
		{
			name: "Success with null status",
			arg: GetAssignedPullRequestsByUserParams{
				ReviewerID: 2,
				Limit:      5,
				Offset:     10,
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"external_id", "title", "status", "created_at"}).
					AddRow("PR-3", "Third PR", nil, now)
				mock.ExpectQuery("SELECT pr.external_id, pr.title, pr.status, pr.created_at FROM pull_request_reviewers r").
					WithArgs(int64(2), int32(5), int32(10)).
					WillReturnRows(rows)
			},
			expected: []GetAssignedPullRequestsByUserRow{
				{
					ExternalID: "PR-3",
					Title:      "Third PR",
					Status:     sql.NullString{Valid: false},
					CreatedAt:  now,
				},
			},
			expectedErr: false,
		},
		{
			name: "Empty result",
			arg: GetAssignedPullRequestsByUserParams{
				ReviewerID: 999,
				Limit:      10,
				Offset:     0,
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"external_id", "title", "status", "created_at"})
				mock.ExpectQuery("SELECT pr.external_id, pr.title, pr.status, pr.created_at FROM pull_request_reviewers r").
					WithArgs(int64(999), int32(10), int32(0)).
					WillReturnRows(rows)
			},
			expected:    []GetAssignedPullRequestsByUserRow{},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.GetAssignedPullRequestsByUser(context.Background(), tt.arg)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, len(tt.expected), len(result))
				for i, expectedRow := range tt.expected {
					assert.Equal(t, expectedRow.ExternalID, result[i].ExternalID)
					assert.Equal(t, expectedRow.Title, result[i].Title)
					assert.Equal(t, expectedRow.Status, result[i].Status)
					assert.WithinDuration(t, expectedRow.CreatedAt, result[i].CreatedAt, time.Second)
				}
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetReviewersByPullRequest(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	now := time.Now()

	tests := []struct {
		name          string
		pullRequestID int64
		mock          func()
		expected      []GetReviewersByPullRequestRow
		expectedErr   bool
	}{
		{
			name:          "Success with multiple reviewers",
			pullRequestID: 1,
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "assigned_at", "reviewer_external_id", "reviewer_username", "reviewer_is_active", "reviewer_team_id"}).
					AddRow(1, now, "user-1", "john_doe", true, 1).
					AddRow(2, now.Add(time.Hour), "user-2", "jane_doe", false, 2)
				mock.ExpectQuery("SELECT r.id, r.assigned_at, u.external_id AS reviewer_external_id, u.username AS reviewer_username, u.is_active AS reviewer_is_active, u.team_id AS reviewer_team_id FROM pull_request_reviewers r").
					WithArgs(int64(1)).
					WillReturnRows(rows)
			},
			expected: []GetReviewersByPullRequestRow{
				{
					ID:                 1,
					AssignedAt:         now,
					ReviewerExternalID: "user-1",
					ReviewerUsername:   "john_doe",
					ReviewerIsActive:   sql.NullBool{Bool: true, Valid: true},
					ReviewerTeamID:     1,
				},
				{
					ID:                 2,
					AssignedAt:         now.Add(time.Hour),
					ReviewerExternalID: "user-2",
					ReviewerUsername:   "jane_doe",
					ReviewerIsActive:   sql.NullBool{Bool: false, Valid: true},
					ReviewerTeamID:     2,
				},
			},
			expectedErr: false,
		},
		{
			name:          "Success with null is_active",
			pullRequestID: 2,
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "assigned_at", "reviewer_external_id", "reviewer_username", "reviewer_is_active", "reviewer_team_id"}).
					AddRow(3, now, "user-3", "bob_smith", nil, 3)
				mock.ExpectQuery("SELECT r.id, r.assigned_at, u.external_id AS reviewer_external_id, u.username AS reviewer_username, u.is_active AS reviewer_is_active, u.team_id AS reviewer_team_id FROM pull_request_reviewers r").
					WithArgs(int64(2)).
					WillReturnRows(rows)
			},
			expected: []GetReviewersByPullRequestRow{
				{
					ID:                 3,
					AssignedAt:         now,
					ReviewerExternalID: "user-3",
					ReviewerUsername:   "bob_smith",
					ReviewerIsActive:   sql.NullBool{Valid: false},
					ReviewerTeamID:     3,
				},
			},
			expectedErr: false,
		},
		{
			name:          "Empty result - no reviewers",
			pullRequestID: 999,
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "assigned_at", "reviewer_external_id", "reviewer_username", "reviewer_is_active", "reviewer_team_id"})
				mock.ExpectQuery("SELECT r.id, r.assigned_at, u.external_id AS reviewer_external_id, u.username AS reviewer_username, u.is_active AS reviewer_is_active, u.team_id AS reviewer_team_id FROM pull_request_reviewers r").
					WithArgs(int64(999)).
					WillReturnRows(rows)
			},
			expected:    []GetReviewersByPullRequestRow{},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.GetReviewersByPullRequest(context.Background(), tt.pullRequestID)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, len(tt.expected), len(result))
				for i, expectedRow := range tt.expected {
					assert.Equal(t, expectedRow.ID, result[i].ID)
					assert.WithinDuration(t, expectedRow.AssignedAt, result[i].AssignedAt, time.Second)
					assert.Equal(t, expectedRow.ReviewerExternalID, result[i].ReviewerExternalID)
					assert.Equal(t, expectedRow.ReviewerUsername, result[i].ReviewerUsername)
					assert.Equal(t, expectedRow.ReviewerIsActive, result[i].ReviewerIsActive)
					assert.Equal(t, expectedRow.ReviewerTeamID, result[i].ReviewerTeamID)
				}
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestRemoveReviewer(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	tests := []struct {
		name        string
		arg         RemoveReviewerParams
		mock        func()
		expectedErr bool
	}{
		{
			name: "Success",
			arg: RemoveReviewerParams{
				PullRequestID: 1,
				ReviewerID:    2,
			},
			mock: func() {
				mock.ExpectExec("DELETE FROM pull_request_reviewers").
					WithArgs(int64(1), int64(2)).
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
			expectedErr: false,
		},
		{
			name: "Success - no rows affected",
			arg: RemoveReviewerParams{
				PullRequestID: 999,
				ReviewerID:    999,
			},
			mock: func() {
				mock.ExpectExec("DELETE FROM pull_request_reviewers").
					WithArgs(int64(999), int64(999)).
					WillReturnResult(sqlmock.NewResult(0, 0))
			},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			err := q.RemoveReviewer(context.Background(), tt.arg)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
