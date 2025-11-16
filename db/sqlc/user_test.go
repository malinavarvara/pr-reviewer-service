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

func TestCreateUser(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	tests := []struct {
		name        string
		arg         CreateUserParams
		mock        func()
		expected    User
		expectedErr bool
	}{
		{
			name: "Success with active user",
			arg: CreateUserParams{
				ExternalID: "user-123",
				Username:   "john_doe",
				IsActive:   sql.NullBool{Bool: true, Valid: true},
				TeamID:     1,
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "username", "is_active", "team_id", "created_at", "updated_at"}).
					AddRow(1, "user-123", "john_doe", true, 1, time.Now(), time.Now())
				mock.ExpectQuery("INSERT INTO users").
					WithArgs("user-123", "john_doe", true, int64(1)).
					WillReturnRows(rows)
			},
			expected: User{
				ID:         1,
				ExternalID: "user-123",
				Username:   "john_doe",
				IsActive:   sql.NullBool{Bool: true, Valid: true},
				TeamID:     1,
			},
			expectedErr: false,
		},
		{
			name: "Success with inactive user",
			arg: CreateUserParams{
				ExternalID: "user-124",
				Username:   "jane_doe",
				IsActive:   sql.NullBool{Bool: false, Valid: true},
				TeamID:     2,
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "username", "is_active", "team_id", "created_at", "updated_at"}).
					AddRow(2, "user-124", "jane_doe", false, 2, time.Now(), time.Now())
				mock.ExpectQuery("INSERT INTO users").
					WithArgs("user-124", "jane_doe", false, int64(2)).
					WillReturnRows(rows)
			},
			expected: User{
				ID:         2,
				ExternalID: "user-124",
				Username:   "jane_doe",
				IsActive:   sql.NullBool{Bool: false, Valid: true},
				TeamID:     2,
			},
			expectedErr: false,
		},
		{
			name: "Success with null is_active",
			arg: CreateUserParams{
				ExternalID: "user-125",
				Username:   "bob_smith",
				IsActive:   sql.NullBool{Valid: false},
				TeamID:     3,
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "username", "is_active", "team_id", "created_at", "updated_at"}).
					AddRow(3, "user-125", "bob_smith", nil, 3, time.Now(), time.Now())
				mock.ExpectQuery("INSERT INTO users").
					WithArgs("user-125", "bob_smith", nil, int64(3)).
					WillReturnRows(rows)
			},
			expected: User{
				ID:         3,
				ExternalID: "user-125",
				Username:   "bob_smith",
				IsActive:   sql.NullBool{Valid: false},
				TeamID:     3,
			},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.CreateUser(context.Background(), tt.arg)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected.ID, result.ID)
				assert.Equal(t, tt.expected.ExternalID, result.ExternalID)
				assert.Equal(t, tt.expected.Username, result.Username)
				assert.Equal(t, tt.expected.IsActive, result.IsActive)
				assert.Equal(t, tt.expected.TeamID, result.TeamID)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetUserByExternalID(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	tests := []struct {
		name        string
		externalID  string
		mock        func()
		expected    User
		expectedErr bool
	}{
		{
			name:       "Success",
			externalID: "user-123",
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "username", "is_active", "team_id", "created_at", "updated_at"}).
					AddRow(1, "user-123", "john_doe", true, 1, time.Now(), time.Now())
				mock.ExpectQuery("SELECT id, external_id, username, is_active, team_id, created_at, updated_at FROM users").
					WithArgs("user-123").
					WillReturnRows(rows)
			},
			expected: User{
				ID:         1,
				ExternalID: "user-123",
				Username:   "john_doe",
				IsActive:   sql.NullBool{Bool: true, Valid: true},
				TeamID:     1,
			},
			expectedErr: false,
		},
		{
			name:       "Not found",
			externalID: "non-existent",
			mock: func() {
				mock.ExpectQuery("SELECT id, external_id, username, is_active, team_id, created_at, updated_at FROM users").
					WithArgs("non-existent").
					WillReturnError(sql.ErrNoRows)
			},
			expected:    User{},
			expectedErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.GetUserByExternalID(context.Background(), tt.externalID)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected.ID, result.ID)
				assert.Equal(t, tt.expected.ExternalID, result.ExternalID)
				assert.Equal(t, tt.expected.Username, result.Username)
				assert.Equal(t, tt.expected.IsActive, result.IsActive)
				assert.Equal(t, tt.expected.TeamID, result.TeamID)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestGetUserByID(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	tests := []struct {
		name        string
		id          int64
		mock        func()
		expected    User
		expectedErr bool
	}{
		{
			name: "Success",
			id:   1,
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "username", "is_active", "team_id", "created_at", "updated_at"}).
					AddRow(1, "user-123", "john_doe", true, 1, time.Now(), time.Now())
				mock.ExpectQuery("SELECT id, external_id, username, is_active, team_id, created_at, updated_at FROM users").
					WithArgs(int64(1)).
					WillReturnRows(rows)
			},
			expected: User{
				ID:         1,
				ExternalID: "user-123",
				Username:   "john_doe",
				IsActive:   sql.NullBool{Bool: true, Valid: true},
				TeamID:     1,
			},
			expectedErr: false,
		},
		{
			name: "Not found",
			id:   999,
			mock: func() {
				mock.ExpectQuery("SELECT id, external_id, username, is_active, team_id, created_at, updated_at FROM users").
					WithArgs(int64(999)).
					WillReturnError(sql.ErrNoRows)
			},
			expected:    User{},
			expectedErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.GetUserByID(context.Background(), tt.id)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected.ID, result.ID)
				assert.Equal(t, tt.expected.ExternalID, result.ExternalID)
				assert.Equal(t, tt.expected.Username, result.Username)
				assert.Equal(t, tt.expected.IsActive, result.IsActive)
				assert.Equal(t, tt.expected.TeamID, result.TeamID)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestListUsers(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	now := time.Now()

	tests := []struct {
		name        string
		arg         ListUsersParams
		mock        func()
		expected    []User
		expectedErr bool
	}{
		{
			name: "Success with multiple users",
			arg: ListUsersParams{
				Limit:  10,
				Offset: 0,
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "username", "is_active", "team_id", "created_at", "updated_at"}).
					AddRow(1, "user-1", "john_doe", true, 1, now, now).
					AddRow(2, "user-2", "jane_doe", false, 2, now.Add(time.Hour), now.Add(time.Hour))
				mock.ExpectQuery("SELECT id, external_id, username, is_active, team_id, created_at, updated_at FROM users").
					WithArgs(int32(10), int32(0)).
					WillReturnRows(rows)
			},
			expected: []User{
				{
					ID:         1,
					ExternalID: "user-1",
					Username:   "john_doe",
					IsActive:   sql.NullBool{Bool: true, Valid: true},
					TeamID:     1,
				},
				{
					ID:         2,
					ExternalID: "user-2",
					Username:   "jane_doe",
					IsActive:   sql.NullBool{Bool: false, Valid: true},
					TeamID:     2,
				},
			},
			expectedErr: false,
		},
		{
			name: "Empty result",
			arg: ListUsersParams{
				Limit:  10,
				Offset: 100,
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "username", "is_active", "team_id", "created_at", "updated_at"})
				mock.ExpectQuery("SELECT id, external_id, username, is_active, team_id, created_at, updated_at FROM users").
					WithArgs(int32(10), int32(100)).
					WillReturnRows(rows)
			},
			expected:    []User{},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.ListUsers(context.Background(), tt.arg)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, len(tt.expected), len(result))
				for i, expectedUser := range tt.expected {
					assert.Equal(t, expectedUser.ID, result[i].ID)
					assert.Equal(t, expectedUser.ExternalID, result[i].ExternalID)
					assert.Equal(t, expectedUser.Username, result[i].Username)
					assert.Equal(t, expectedUser.IsActive, result[i].IsActive)
					assert.Equal(t, expectedUser.TeamID, result[i].TeamID)
				}
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestListUsersByTeamID(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	tests := []struct {
		name        string
		teamID      int64
		mock        func()
		expected    []User
		expectedErr bool
	}{
		{
			name:   "Success with users in team",
			teamID: 1,
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "username", "is_active", "team_id", "created_at", "updated_at"}).
					AddRow(1, "user-1", "john_doe", true, 1, time.Now(), time.Now()).
					AddRow(2, "user-2", "jane_doe", true, 1, time.Now(), time.Now())
				mock.ExpectQuery("SELECT id, external_id, username, is_active, team_id, created_at, updated_at FROM users").
					WithArgs(int64(1)).
					WillReturnRows(rows)
			},
			expected: []User{
				{
					ID:         1,
					ExternalID: "user-1",
					Username:   "john_doe",
					IsActive:   sql.NullBool{Bool: true, Valid: true},
					TeamID:     1,
				},
				{
					ID:         2,
					ExternalID: "user-2",
					Username:   "jane_doe",
					IsActive:   sql.NullBool{Bool: true, Valid: true},
					TeamID:     1,
				},
			},
			expectedErr: false,
		},
		{
			name:   "Empty team",
			teamID: 999,
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "username", "is_active", "team_id", "created_at", "updated_at"})
				mock.ExpectQuery("SELECT id, external_id, username, is_active, team_id, created_at, updated_at FROM users").
					WithArgs(int64(999)).
					WillReturnRows(rows)
			},
			expected:    []User{},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.ListUsersByTeamID(context.Background(), tt.teamID)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, len(tt.expected), len(result))
				for i, expectedUser := range tt.expected {
					assert.Equal(t, expectedUser.ID, result[i].ID)
					assert.Equal(t, expectedUser.ExternalID, result[i].ExternalID)
					assert.Equal(t, expectedUser.Username, result[i].Username)
					assert.Equal(t, expectedUser.IsActive, result[i].IsActive)
					assert.Equal(t, expectedUser.TeamID, result[i].TeamID)
				}
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestListActiveUsersByTeam(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	tests := []struct {
		name        string
		teamID      int64
		mock        func()
		expected    []User
		expectedErr bool
	}{
		{
			name:   "Success with active users",
			teamID: 1,
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "username", "is_active", "team_id", "created_at", "updated_at"}).
					AddRow(1, "user-1", "john_doe", true, 1, time.Now(), time.Now()).
					AddRow(2, "user-2", "jane_doe", true, 1, time.Now(), time.Now())
				mock.ExpectQuery("SELECT id, external_id, username, is_active, team_id, created_at, updated_at FROM users").
					WithArgs(int64(1)).
					WillReturnRows(rows)
			},
			expected: []User{
				{
					ID:         1,
					ExternalID: "user-1",
					Username:   "john_doe",
					IsActive:   sql.NullBool{Bool: true, Valid: true},
					TeamID:     1,
				},
				{
					ID:         2,
					ExternalID: "user-2",
					Username:   "jane_doe",
					IsActive:   sql.NullBool{Bool: true, Valid: true},
					TeamID:     1,
				},
			},
			expectedErr: false,
		},
		{
			name:   "No active users in team",
			teamID: 2,
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "username", "is_active", "team_id", "created_at", "updated_at"})
				mock.ExpectQuery("SELECT id, external_id, username, is_active, team_id, created_at, updated_at FROM users").
					WithArgs(int64(2)).
					WillReturnRows(rows)
			},
			expected:    []User{},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.ListActiveUsersByTeam(context.Background(), tt.teamID)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, len(tt.expected), len(result))
				for i, expectedUser := range tt.expected {
					assert.Equal(t, expectedUser.ID, result[i].ID)
					assert.Equal(t, expectedUser.ExternalID, result[i].ExternalID)
					assert.Equal(t, expectedUser.Username, result[i].Username)
					assert.Equal(t, expectedUser.IsActive, result[i].IsActive)
					assert.Equal(t, expectedUser.TeamID, result[i].TeamID)
				}
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestUpdateUser(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	tests := []struct {
		name        string
		arg         UpdateUserParams
		mock        func()
		expected    User
		expectedErr bool
	}{
		{
			name: "Success - update all fields",
			arg: UpdateUserParams{
				ExternalID: "user-123",
				Username:   "john_updated",
				IsActive:   sql.NullBool{Bool: false, Valid: true},
				TeamID:     2,
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "username", "is_active", "team_id", "created_at", "updated_at"}).
					AddRow(1, "user-123", "john_updated", false, 2, time.Now(), time.Now())
				mock.ExpectQuery("UPDATE users").
					WithArgs("user-123", "john_updated", false, int64(2)).
					WillReturnRows(rows)
			},
			expected: User{
				ID:         1,
				ExternalID: "user-123",
				Username:   "john_updated",
				IsActive:   sql.NullBool{Bool: false, Valid: true},
				TeamID:     2,
			},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.UpdateUser(context.Background(), tt.arg)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected.ID, result.ID)
				assert.Equal(t, tt.expected.ExternalID, result.ExternalID)
				assert.Equal(t, tt.expected.Username, result.Username)
				assert.Equal(t, tt.expected.IsActive, result.IsActive)
				assert.Equal(t, tt.expected.TeamID, result.TeamID)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestUpdateUserActiveStatus(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	tests := []struct {
		name        string
		arg         UpdateUserActiveStatusParams
		mock        func()
		expected    User
		expectedErr bool
	}{
		{
			name: "Success - activate user",
			arg: UpdateUserActiveStatusParams{
				ExternalID: "user-123",
				IsActive:   sql.NullBool{Bool: true, Valid: true},
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "username", "is_active", "team_id", "created_at", "updated_at"}).
					AddRow(1, "user-123", "john_doe", true, 1, time.Now(), time.Now())
				mock.ExpectQuery("UPDATE users").
					WithArgs("user-123", true).
					WillReturnRows(rows)
			},
			expected: User{
				ID:         1,
				ExternalID: "user-123",
				Username:   "john_doe",
				IsActive:   sql.NullBool{Bool: true, Valid: true},
				TeamID:     1,
			},
			expectedErr: false,
		},
		{
			name: "Success - deactivate user",
			arg: UpdateUserActiveStatusParams{
				ExternalID: "user-123",
				IsActive:   sql.NullBool{Bool: false, Valid: true},
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "username", "is_active", "team_id", "created_at", "updated_at"}).
					AddRow(1, "user-123", "john_doe", false, 1, time.Now(), time.Now())
				mock.ExpectQuery("UPDATE users").
					WithArgs("user-123", false).
					WillReturnRows(rows)
			},
			expected: User{
				ID:         1,
				ExternalID: "user-123",
				Username:   "john_doe",
				IsActive:   sql.NullBool{Bool: false, Valid: true},
				TeamID:     1,
			},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.UpdateUserActiveStatus(context.Background(), tt.arg)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected.ID, result.ID)
				assert.Equal(t, tt.expected.ExternalID, result.ExternalID)
				assert.Equal(t, tt.expected.Username, result.Username)
				assert.Equal(t, tt.expected.IsActive, result.IsActive)
				assert.Equal(t, tt.expected.TeamID, result.TeamID)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestUpdateUserTeam(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	q := New(db)

	tests := []struct {
		name        string
		arg         UpdateUserTeamParams
		mock        func()
		expected    User
		expectedErr bool
	}{
		{
			name: "Success - change user team",
			arg: UpdateUserTeamParams{
				ExternalID: "user-123",
				TeamID:     3,
			},
			mock: func() {
				rows := sqlmock.NewRows([]string{"id", "external_id", "username", "is_active", "team_id", "created_at", "updated_at"}).
					AddRow(1, "user-123", "john_doe", true, 3, time.Now(), time.Now())
				mock.ExpectQuery("UPDATE users").
					WithArgs("user-123", int64(3)).
					WillReturnRows(rows)
			},
			expected: User{
				ID:         1,
				ExternalID: "user-123",
				Username:   "john_doe",
				IsActive:   sql.NullBool{Bool: true, Valid: true},
				TeamID:     3,
			},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			result, err := q.UpdateUserTeam(context.Background(), tt.arg)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expected.ID, result.ID)
				assert.Equal(t, tt.expected.ExternalID, result.ExternalID)
				assert.Equal(t, tt.expected.Username, result.Username)
				assert.Equal(t, tt.expected.IsActive, result.IsActive)
				assert.Equal(t, tt.expected.TeamID, result.TeamID)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestDeleteUser(t *testing.T) {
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
			externalID: "user-123",
			mock: func() {
				mock.ExpectExec("DELETE FROM users").
					WithArgs("user-123").
					WillReturnResult(sqlmock.NewResult(0, 1))
			},
			expectedErr: false,
		},
		{
			name:       "Non-existent user",
			externalID: "non-existent",
			mock: func() {
				mock.ExpectExec("DELETE FROM users").
					WithArgs("non-existent").
					WillReturnResult(sqlmock.NewResult(0, 0))
			},
			expectedErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock()

			err := q.DeleteUser(context.Background(), tt.externalID)

			if tt.expectedErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
