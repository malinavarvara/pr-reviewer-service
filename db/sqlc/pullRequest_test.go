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

func TestCreatePullRequest(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	now := time.Now()

	tests := []struct {
		name        string
		arg         CreatePullRequestParams
		mock        func()
		expected    PullRequest
		expectedErr bool
	}{
		{
			name: "Success with status",
			arg: CreatePullRequestParams{
				ExternalID: "PR-1",
				Title:      "Test Pull Request",
				AuthorID:   1,
				Status:     sql.NullString{String: "OPEN", Valid: true},
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "title", "author_id", "status", "created_at", "updated_at", "merged_at"}).
					AddRow(1, "PR-1", "Test Pull Request", 1, "OPEN", now, now, nil)
				mock.ExpectQuery("INSERT INTO pull_requests").
					WithArgs("PR-1", "Test Pull Request", int64(1), "OPEN").
					WillReturnRows(rows)
			},
			expected: PullRequest{
				ID:         1,
				ExternalID: "PR-1",
				Title:      "Test Pull Request",
				AuthorID:   1,
				Status:     sql.NullString{String: "OPEN", Valid: true},
				CreatedAt:  now,
				UpdatedAt:  now,
				MergedAt:   sql.NullTime{Valid: false},
			},
			expectedErr: false,
		},
		{
			name: "Success with null status",
			arg: CreatePullRequestParams{
				ExternalID: "PR-2",
				Title:      "Another PR",
				AuthorID:   2,
				Status:     sql.NullString{Valid: false},
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "title", "author_id", "status", "created_at", "updated_at", "merged_at"}).
					AddRow(2, "PR-2", "Another PR", 2, nil, now, now, nil)
				mock.ExpectQuery("INSERT INTO pull_requests").
					WithArgs("PR-2", "Another PR", int64(2), nil).
					WillReturnRows(rows)
			},
			expected: PullRequest{
				ID:         2,
				ExternalID: "PR-2",
				Title:      "Another PR",
				AuthorID:   2,
				Status:     sql.NullString{Valid: false},
				CreatedAt:  now,
				UpdatedAt:  now,
				MergedAt:   sql.NullTime{Valid: false},
			},
			expectedErr: false,
		},
		{
			name: "Success with merged PR",
			arg: CreatePullRequestParams{
				ExternalID: "PR-3",
				Title:      "Merged PR",
				AuthorID:   3,
				Status:     sql.NullString{String: "MERGED", Valid: true},
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "title", "author_id", "status", "created_at", "updated_at", "merged_at"}).
					AddRow(3, "PR-3", "Merged PR", 3, "MERGED", now, now, now)
				mock.ExpectQuery("INSERT INTO pull_requests").
					WithArgs("PR-3", "Merged PR", int64(3), "MERGED").
					WillReturnRows(rows)
			},
			expected: PullRequest{
				ID:         3,
				ExternalID: "PR-3",
				Title:      "Merged PR",
				AuthorID:   3,
				Status:     sql.NullString{String: "MERGED", Valid: true},
				CreatedAt:  now,
				UpdatedAt:  now,
				MergedAt:   sql.NullTime{Time: now, Valid: true},
			},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.CreatePullRequest(context.Background(), tt.arg)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected.ID, result.ID)
				assert.Equal(t, tt.expected.ExternalID, result.ExternalID)
				assert.Equal(t, tt.expected.Title, result.Title)
				assert.Equal(t, tt.expected.AuthorID, result.AuthorID)
				assert.Equal(t, tt.expected.Status, result.Status)
				assert.WithinDuration(t, tt.expected.CreatedAt, result.CreatedAt, time.Second)
				assert.WithinDuration(t, tt.expected.UpdatedAt, result.UpdatedAt, time.Second)
				if tt.expected.MergedAt.Valid {
					assert.True(t, result.MergedAt.Valid)
					assert.WithinDuration(t, tt.expected.MergedAt.Time, result.MergedAt.Time, time.Second)
				} else {
					assert.False(t, result.MergedAt.Valid)
				}
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetPullRequestByExternalID(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	now := time.Now()

	tests := []struct {
		name        string
		externalID  string
		mock        func()
		expected    PullRequest
		expectedErr bool
	}{
		{
			name:       "Success",
			externalID: "PR-1",
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "title", "author_id", "status", "created_at", "updated_at", "merged_at"}).
					AddRow(1, "PR-1", "Test PR", 1, "OPEN", now, now, nil)
				mock.ExpectQuery("SELECT id, external_id, title, author_id, status, created_at, updated_at, merged_at FROM pull_requests").
					WithArgs("PR-1").
					WillReturnRows(rows)
			},
			expected: PullRequest{
				ID:         1,
				ExternalID: "PR-1",
				Title:      "Test PR",
				AuthorID:   1,
				Status:     sql.NullString{String: "OPEN", Valid: true},
				CreatedAt:  now,
				UpdatedAt:  now,
				MergedAt:   sql.NullTime{Valid: false},
			},
			expectedErr: false,
		},
		{
			name:       "Not found",
			externalID: "NON-EXISTENT",
			mock: func() {
				mock.ExpectQuery("SELECT id, external_id, title, author_id, status, created_at, updated_at, merged_at FROM pull_requests").
					WithArgs("NON-EXISTENT").
					WillReturnError(sql.ErrNoRows)
			},
			expected:    PullRequest{},
			expectedErr: true,
		},
		{
			name:       "Success with merged PR",
			externalID: "PR-MERGED",
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "title", "author_id", "status", "created_at", "updated_at", "merged_at"}).
					AddRow(2, "PR-MERGED", "Merged PR", 2, "MERGED", now, now, now)
				mock.ExpectQuery("SELECT id, external_id, title, author_id, status, created_at, updated_at, merged_at FROM pull_requests").
					WithArgs("PR-MERGED").
					WillReturnRows(rows)
			},
			expected: PullRequest{
				ID:         2,
				ExternalID: "PR-MERGED",
				Title:      "Merged PR",
				AuthorID:   2,
				Status:     sql.NullString{String: "MERGED", Valid: true},
				CreatedAt:  now,
				UpdatedAt:  now,
				MergedAt:   sql.NullTime{Time: now, Valid: true},
			},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.GetPullRequestByExternalID(context.Background(), tt.externalID)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected.ID, result.ID)
				assert.Equal(t, tt.expected.ExternalID, result.ExternalID)
				assert.Equal(t, tt.expected.Title, result.Title)
				assert.Equal(t, tt.expected.AuthorID, result.AuthorID)
				assert.Equal(t, tt.expected.Status, result.Status)
				assert.WithinDuration(t, tt.expected.CreatedAt, result.CreatedAt, time.Second)
				assert.WithinDuration(t, tt.expected.UpdatedAt, result.UpdatedAt, time.Second)
				if tt.expected.MergedAt.Valid {
					assert.True(t, result.MergedAt.Valid)
					assert.WithinDuration(t, tt.expected.MergedAt.Time, result.MergedAt.Time, time.Second)
				} else {
					assert.False(t, result.MergedAt.Valid)
				}
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestListPullRequests(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	now := time.Now()

	tests := []struct {
		name        string
		arg         ListPullRequestsParams
		mock        func()
		expected    []PullRequest
		expectedErr bool
	}{
		{
			name: "Success with multiple PRs",
			arg: ListPullRequestsParams{
				Limit:  10,
				Offset: 0,
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "title", "author_id", "status", "created_at", "updated_at", "merged_at"}).
					AddRow(1, "PR-1", "First PR", 1, "OPEN", now, now, nil).
					AddRow(2, "PR-2", "Second PR", 2, "CLOSED", now.Add(-time.Hour), now.Add(-time.Hour), nil).
					AddRow(3, "PR-3", "Merged PR", 3, "MERGED", now.Add(-2*time.Hour), now.Add(-2*time.Hour), now.Add(-time.Hour))
				mock.ExpectQuery("SELECT id, external_id, title, author_id, status, created_at, updated_at, merged_at FROM pull_requests").
					WithArgs(int32(10), int32(0)).
					WillReturnRows(rows)
			},
			expected: []PullRequest{
				{
					ID:         1,
					ExternalID: "PR-1",
					Title:      "First PR",
					AuthorID:   1,
					Status:     sql.NullString{String: "OPEN", Valid: true},
					CreatedAt:  now,
					UpdatedAt:  now,
					MergedAt:   sql.NullTime{Valid: false},
				},
				{
					ID:         2,
					ExternalID: "PR-2",
					Title:      "Second PR",
					AuthorID:   2,
					Status:     sql.NullString{String: "CLOSED", Valid: true},
					CreatedAt:  now.Add(-time.Hour),
					UpdatedAt:  now.Add(-time.Hour),
					MergedAt:   sql.NullTime{Valid: false},
				},
				{
					ID:         3,
					ExternalID: "PR-3",
					Title:      "Merged PR",
					AuthorID:   3,
					Status:     sql.NullString{String: "MERGED", Valid: true},
					CreatedAt:  now.Add(-2 * time.Hour),
					UpdatedAt:  now.Add(-2 * time.Hour),
					MergedAt:   sql.NullTime{Time: now.Add(-time.Hour), Valid: true},
				},
			},
			expectedErr: false,
		},
		{
			name: "Empty result",
			arg: ListPullRequestsParams{
				Limit:  10,
				Offset: 100,
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "title", "author_id", "status", "created_at", "updated_at", "merged_at"})
				mock.ExpectQuery("SELECT id, external_id, title, author_id, status, created_at, updated_at, merged_at FROM pull_requests").
					WithArgs(int32(10), int32(100)).
					WillReturnRows(rows)
			},
			expected:    []PullRequest{},
			expectedErr: false,
		},
		{
			name: "Success with null status",
			arg: ListPullRequestsParams{
				Limit:  5,
				Offset: 5,
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "title", "author_id", "status", "created_at", "updated_at", "merged_at"}).
					AddRow(4, "PR-4", "PR with null status", 4, nil, now, now, nil)
				mock.ExpectQuery("SELECT id, external_id, title, author_id, status, created_at, updated_at, merged_at FROM pull_requests").
					WithArgs(int32(5), int32(5)).
					WillReturnRows(rows)
			},
			expected: []PullRequest{
				{
					ID:         4,
					ExternalID: "PR-4",
					Title:      "PR with null status",
					AuthorID:   4,
					Status:     sql.NullString{Valid: false},
					CreatedAt:  now,
					UpdatedAt:  now,
					MergedAt:   sql.NullTime{Valid: false},
				},
			},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.ListPullRequests(context.Background(), tt.arg)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, len(tt.expected), len(result))
				for i, expectedPR := range tt.expected {
					assert.Equal(t, expectedPR.ID, result[i].ID)
					assert.Equal(t, expectedPR.ExternalID, result[i].ExternalID)
					assert.Equal(t, expectedPR.Title, result[i].Title)
					assert.Equal(t, expectedPR.AuthorID, result[i].AuthorID)
					assert.Equal(t, expectedPR.Status, result[i].Status)
					assert.WithinDuration(t, expectedPR.CreatedAt, result[i].CreatedAt, time.Second)
					assert.WithinDuration(t, expectedPR.UpdatedAt, result[i].UpdatedAt, time.Second)
					if expectedPR.MergedAt.Valid {
						assert.True(t, result[i].MergedAt.Valid)
						assert.WithinDuration(t, expectedPR.MergedAt.Time, result[i].MergedAt.Time, time.Second)
					} else {
						assert.False(t, result[i].MergedAt.Valid)
					}
				}
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestUpdatePullRequestStatus(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	now := time.Now()

	tests := []struct {
		name        string
		arg         UpdatePullRequestStatusParams
		mock        func()
		expected    PullRequest
		expectedErr bool
	}{
		{
			name: "Success - update to OPEN",
			arg: UpdatePullRequestStatusParams{
				ExternalID: "PR-1",
				Status:     sql.NullString{String: "OPEN", Valid: true},
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "title", "author_id", "status", "created_at", "updated_at", "merged_at"}).
					AddRow(1, "PR-1", "Test PR", 1, "OPEN", now, now, nil)
				mock.ExpectQuery("UPDATE pull_requests").
					WithArgs("PR-1", "OPEN").
					WillReturnRows(rows)
			},
			expected: PullRequest{
				ID:         1,
				ExternalID: "PR-1",
				Title:      "Test PR",
				AuthorID:   1,
				Status:     sql.NullString{String: "OPEN", Valid: true},
				CreatedAt:  now,
				UpdatedAt:  now,
				MergedAt:   sql.NullTime{Valid: false},
			},
			expectedErr: false,
		},
		{
			name: "Success - update to MERGED (should set merged_at)",
			arg: UpdatePullRequestStatusParams{
				ExternalID: "PR-2",
				Status:     sql.NullString{String: "MERGED", Valid: true},
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "title", "author_id", "status", "created_at", "updated_at", "merged_at"}).
					AddRow(2, "PR-2", "Merged PR", 2, "MERGED", now, now, now)
				mock.ExpectQuery("UPDATE pull_requests").
					WithArgs("PR-2", "MERGED").
					WillReturnRows(rows)
			},
			expected: PullRequest{
				ID:         2,
				ExternalID: "PR-2",
				Title:      "Merged PR",
				AuthorID:   2,
				Status:     sql.NullString{String: "MERGED", Valid: true},
				CreatedAt:  now,
				UpdatedAt:  now,
				MergedAt:   sql.NullTime{Time: now, Valid: true},
			},
			expectedErr: false,
		},
		{
			name: "Success - update to null status",
			arg: UpdatePullRequestStatusParams{
				ExternalID: "PR-3",
				Status:     sql.NullString{Valid: false},
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "title", "author_id", "status", "created_at", "updated_at", "merged_at"}).
					AddRow(3, "PR-3", "PR with null status", 3, nil, now, now, nil)
				mock.ExpectQuery("UPDATE pull_requests").
					WithArgs("PR-3", nil).
					WillReturnRows(rows)
			},
			expected: PullRequest{
				ID:         3,
				ExternalID: "PR-3",
				Title:      "PR with null status",
				AuthorID:   3,
				Status:     sql.NullString{Valid: false},
				CreatedAt:  now,
				UpdatedAt:  now,
				MergedAt:   sql.NullTime{Valid: false},
			},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.UpdatePullRequestStatus(context.Background(), tt.arg)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected.ID, result.ID)
				assert.Equal(t, tt.expected.ExternalID, result.ExternalID)
				assert.Equal(t, tt.expected.Title, result.Title)
				assert.Equal(t, tt.expected.AuthorID, result.AuthorID)
				assert.Equal(t, tt.expected.Status, result.Status)
				assert.WithinDuration(t, tt.expected.CreatedAt, result.CreatedAt, time.Second)
				assert.WithinDuration(t, tt.expected.UpdatedAt, result.UpdatedAt, time.Second)
				if tt.expected.MergedAt.Valid {
					assert.True(t, result.MergedAt.Valid)
					assert.WithinDuration(t, tt.expected.MergedAt.Time, result.MergedAt.Time, time.Second)
				} else {
					assert.False(t, result.MergedAt.Valid)
				}
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDeletePullRequest(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	tests := []struct {
		name        string
		externalID  string
		mock        func()
		expectedErr bool
	}{
		{
			name:       "Success",
			externalID: "PR-1",
			mock: func() {
				mock.ExpectExec("DELETE FROM pull_requests").
					WithArgs("PR-1").
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
			expectedErr: false,
		},
		{
			name:       "Non-existent PR",
			externalID: "NON-EXISTENT",
			mock: func() {
				mock.ExpectExec("DELETE FROM pull_requests").
					WithArgs("NON-EXISTENT").
					WillReturnResult(sqlmock.NewResult(0, 0))
			},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			err := q.DeletePullRequest(context.Background(), tt.externalID)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
