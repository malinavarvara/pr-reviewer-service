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

func TestCreateTeam(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	tests := []struct {
		name        string
		arg         CreateTeamParams
		mock        func()
		expected    Team
		expectedErr bool
	}{
		{
			name: "Success",
			arg: CreateTeamParams{
				ExternalID:  "team-123",
				Description: sql.NullString{String: "Test team", Valid: true},
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "description", "created_at"}).
					AddRow(1, "team-123", "Test team", time.Now())
				mock.ExpectQuery("INSERT INTO teams").
					WithArgs("team-123", "Test team").
					WillReturnRows(rows)
			},
			expected: Team{
				ID:          1,
				ExternalID:  "team-123",
				Description: sql.NullString{String: "Test team", Valid: true},
			},
			expectedErr: false,
		},
		{
			name: "With null description",
			arg: CreateTeamParams{
				ExternalID:  "team-124",
				Description: sql.NullString{Valid: false},
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "description", "created_at"}).
					AddRow(2, "team-124", nil, time.Now())
				mock.ExpectQuery("INSERT INTO teams").
					WithArgs("team-124", nil).
					WillReturnRows(rows)
			},
			expected: Team{
				ID:          2,
				ExternalID:  "team-124",
				Description: sql.NullString{Valid: false},
			},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.CreateTeam(context.Background(), tt.arg)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected.ID, result.ID)
				assert.Equal(t, tt.expected.ExternalID, result.ExternalID)
				assert.Equal(t, tt.expected.Description, result.Description)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetTeamByExternalID(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	tests := []struct {
		name        string
		externalID  string
		mock        func()
		expected    Team
		expectedErr bool
	}{
		{
			name:       "Success",
			externalID: "team-123",
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "description", "created_at"}).
					AddRow(1, "team-123", "Test team", time.Now())
				mock.ExpectQuery("SELECT id, external_id, description, created_at FROM teams").
					WithArgs("team-123").
					WillReturnRows(rows)
			},
			expected: Team{
				ID:          1,
				ExternalID:  "team-123",
				Description: sql.NullString{String: "Test team", Valid: true},
			},
			expectedErr: false,
		},
		{
			name:       "Not found",
			externalID: "non-existent",
			mock: func() {
				mock.ExpectQuery("SELECT id, external_id, description, created_at FROM teams").
					WithArgs("non-existent").
					WillReturnError(sql.ErrNoRows)
			},
			expected:    Team{},
			expectedErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.GetTeamByExternalID(context.Background(), tt.externalID)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected.ID, result.ID)
				assert.Equal(t, tt.expected.ExternalID, result.ExternalID)
				assert.Equal(t, tt.expected.Description, result.Description)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetTeamByID(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	tests := []struct {
		name        string
		id          int64
		mock        func()
		expected    Team
		expectedErr bool
	}{
		{
			name: "Success",
			id:   1,
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "description", "created_at"}).
					AddRow(1, "team-123", "Test team", time.Now())
				mock.ExpectQuery("SELECT id, external_id, description, created_at FROM teams").
					WithArgs(int64(1)).
					WillReturnRows(rows)
			},
			expected: Team{
				ID:          1,
				ExternalID:  "team-123",
				Description: sql.NullString{String: "Test team", Valid: true},
			},
			expectedErr: false,
		},
		{
			name: "Not found",
			id:   999,
			mock: func() {
				mock.ExpectQuery("SELECT id, external_id, description, created_at FROM teams").
					WithArgs(int64(999)).
					WillReturnError(sql.ErrNoRows)
			},
			expected:    Team{},
			expectedErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.GetTeamByID(context.Background(), tt.id)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected.ID, result.ID)
				assert.Equal(t, tt.expected.ExternalID, result.ExternalID)
				assert.Equal(t, tt.expected.Description, result.Description)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestListTeams(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	now := time.Now()

	tests := []struct {
		name        string
		arg         ListTeamsParams
		mock        func()
		expected    []Team
		expectedErr bool
	}{
		{
			name: "Success with multiple teams",
			arg: ListTeamsParams{
				Limit:  10,
				Offset: 0,
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "description", "created_at"}).
					AddRow(1, "team-1", "Team 1", now).
					AddRow(2, "team-2", "Team 2", now.Add(time.Hour))
				mock.ExpectQuery("SELECT id, external_id, description, created_at FROM teams").
					WithArgs(int32(10), int32(0)).
					WillReturnRows(rows)
			},
			expected: []Team{
				{
					ID:          1,
					ExternalID:  "team-1",
					Description: sql.NullString{String: "Team 1", Valid: true},
				},
				{
					ID:          2,
					ExternalID:  "team-2",
					Description: sql.NullString{String: "Team 2", Valid: true},
				},
			},
			expectedErr: false,
		},
		{
			name: "Empty result",
			arg: ListTeamsParams{
				Limit:  10,
				Offset: 100,
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "description", "created_at"})
				mock.ExpectQuery("SELECT id, external_id, description, created_at FROM teams").
					WithArgs(int32(10), int32(100)).
					WillReturnRows(rows)
			},
			expected:    []Team{},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.ListTeams(context.Background(), tt.arg)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, len(tt.expected), len(result))
				for i, expectedTeam := range tt.expected {
					assert.Equal(t, expectedTeam.ID, result[i].ID)
					assert.Equal(t, expectedTeam.ExternalID, result[i].ExternalID)
					assert.Equal(t, expectedTeam.Description, result[i].Description)
				}
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestUpdateTeam(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	tests := []struct {
		name        string
		arg         UpdateTeamParams
		mock        func()
		expected    Team
		expectedErr bool
	}{
		{
			name: "Success",
			arg: UpdateTeamParams{
				ExternalID:  "team-123",
				Description: sql.NullString{String: "Updated description", Valid: true},
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "description", "created_at"}).
					AddRow(1, "team-123", "Updated description", time.Now())
				mock.ExpectQuery("UPDATE teams").
					WithArgs("team-123", "Updated description").
					WillReturnRows(rows)
			},
			expected: Team{
				ID:          1,
				ExternalID:  "team-123",
				Description: sql.NullString{String: "Updated description", Valid: true},
			},
			expectedErr: false,
		},
		{
			name: "Clear description",
			arg: UpdateTeamParams{
				ExternalID:  "team-123",
				Description: sql.NullString{Valid: false},
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "description", "created_at"}).
					AddRow(1, "team-123", nil, time.Now())
				mock.ExpectQuery("UPDATE teams").
					WithArgs("team-123", nil).
					WillReturnRows(rows)
			},
			expected: Team{
				ID:          1,
				ExternalID:  "team-123",
				Description: sql.NullString{Valid: false},
			},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.UpdateTeam(context.Background(), tt.arg)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected.ID, result.ID)
				assert.Equal(t, tt.expected.ExternalID, result.ExternalID)
				assert.Equal(t, tt.expected.Description, result.Description)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDeleteTeam(t *testing.T) {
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
			externalID: "team-123",
			mock: func() {
				mock.ExpectExec("DELETE FROM teams").
					WithArgs("team-123").
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
			expectedErr: false,
		},
		{
			name:       "Non-existent team",
			externalID: "non-existent",
			mock: func() {
				mock.ExpectExec("DELETE FROM teams").
					WithArgs("non-existent").
					WillReturnResult(sqlmock.NewResult(0, 0))
			},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			err := q.DeleteTeam(context.Background(), tt.externalID)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
