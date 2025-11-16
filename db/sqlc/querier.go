package db

import (
	"context"
)

type Querier interface {
	AssignReviewer(ctx context.Context, arg AssignReviewerParams) (PullRequestReviewer, error)
	CreatePullRequest(ctx context.Context, arg CreatePullRequestParams) (PullRequest, error)
	CreateTeam(ctx context.Context, arg CreateTeamParams) (Team, error)
	CreateUser(ctx context.Context, arg CreateUserParams) (User, error)
	DeletePullRequest(ctx context.Context, externalID string) error
	DeleteTeam(ctx context.Context, externalID string) error
	DeleteUser(ctx context.Context, externalID string) error
	GetAssignedPullRequestsByUser(ctx context.Context, arg GetAssignedPullRequestsByUserParams) ([]GetAssignedPullRequestsByUserRow, error)
	GetCandidateReviewers(ctx context.Context, authorID int64) ([]User, error)
	GetPullRequestByExternalID(ctx context.Context, externalID string) (PullRequest, error)
	GetPullRequestByID(ctx context.Context, id int64) (PullRequest, error)
	GetReviewersByPullRequest(ctx context.Context, pullRequestID int64) ([]GetReviewersByPullRequestRow, error)
	ListReviewerAssignmentsByPullRequest(ctx context.Context, pullRequestID int64) ([]PullRequestReviewer, error)
	GetTeamByExternalID(ctx context.Context, externalID string) (Team, error)
	GetTeamByID(ctx context.Context, id int64) (Team, error)
	GetUserByExternalID(ctx context.Context, externalID string) (User, error)
	GetUserByID(ctx context.Context, id int64) (User, error)
	ListActiveUsersByTeam(ctx context.Context, teamID int64) ([]User, error)
	ListPullRequests(ctx context.Context, arg ListPullRequestsParams) ([]PullRequest, error)
	ListTeams(ctx context.Context, arg ListTeamsParams) ([]Team, error)
	ListUsers(ctx context.Context, arg ListUsersParams) ([]User, error)
	ListUsersByTeamID(ctx context.Context, teamID int64) ([]User, error)
	RemoveReviewer(ctx context.Context, arg RemoveReviewerParams) error
	UpdatePullRequestStatus(ctx context.Context, arg UpdatePullRequestStatusParams) (PullRequest, error)
	UpdateTeam(ctx context.Context, arg UpdateTeamParams) (Team, error)
	UpdateUser(ctx context.Context, arg UpdateUserParams) (User, error)
	UpdateUserActiveStatus(ctx context.Context, arg UpdateUserActiveStatusParams) (User, error)
	UpdateUserTeam(ctx context.Context, arg UpdateUserTeamParams) (User, error)
}

var _ Querier = (*Queries)(nil)
