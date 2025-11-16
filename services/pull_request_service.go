package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"time"

	db "pr-reviewer-service/db/sqlc"
)

type ServiceError struct {
	Code    string
	Message string
	Err     error
}

func (e *ServiceError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s (%v)", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *ServiceError) Unwrap() error {
	return e.Err
}

func newServiceError(code, message string, err error) *ServiceError {
	return &ServiceError{Code: code, Message: message, Err: err}
}

type PullRequestService struct {
	store db.Store

	randSrc *rand.Rand
	randMu  sync.Mutex
}

func NewPullRequestService(store db.Store) *PullRequestService {
	return &PullRequestService{
		store:   store,
		randSrc: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (s *PullRequestService) SetRandSource(r *rand.Rand) {
	s.randMu.Lock()
	defer s.randMu.Unlock()
	s.randSrc = r
}

type CreatePullRequestParams struct {
	ExternalID string
	Title      string
	AuthorID   int64
	Status     string
}

func (s *PullRequestService) CreatePullRequest(ctx context.Context, arg CreatePullRequestParams) (db.PullRequest, error) {
	status := strings.ToUpper(strings.TrimSpace(arg.Status))
	if status == "" {
		status = "OPEN"
	}
	if status != "OPEN" {
		return db.PullRequest{}, newServiceError("INVALID_STATUS", "Only OPEN status is allowed when creating a pull request", nil)
	}

	var pullRequest db.PullRequest

	err := s.store.ExecTx(ctx, func(q *db.Queries) error {
		var err error

		prParams := db.CreatePullRequestParams{
			ExternalID: arg.ExternalID,
			Title:      arg.Title,
			AuthorID:   arg.AuthorID,
			Status: sql.NullString{
				String: status,
				Valid:  true,
			},
		}
		pullRequest, err = q.CreatePullRequest(ctx, prParams)
		if err != nil {
			return newServiceError("DB_ERROR", "Failed to create pull request", err)
		}

		candidates, err := q.GetCandidateReviewers(ctx, arg.AuthorID)
		if err != nil {
			return newServiceError("DB_ERROR", "Failed to get candidate reviewers", err)
		}

		selectedReviewers := s.selectInitialReviewers(candidates, 2)
		for _, reviewer := range selectedReviewers {
			if _, err := q.AssignReviewer(ctx, db.AssignReviewerParams{
				PullRequestID: pullRequest.ID,
				ReviewerID:    reviewer.ID,
			}); err != nil {
				return newServiceError("DB_ERROR", "Failed to assign reviewer", err)
			}
		}

		return nil
	})

	if err != nil {
		return db.PullRequest{}, err
	}

	return pullRequest, nil
}

type ReassignReviewerParams struct {
	PullRequestID       int64
	ReviewerToReplaceID int64
}

func (s *PullRequestService) ReassignReviewer(ctx context.Context, arg ReassignReviewerParams) error {
	return s.store.ExecTx(ctx, func(q *db.Queries) error {
		pr, err := q.GetPullRequestByID(ctx, arg.PullRequestID)
		if errors.Is(err, sql.ErrNoRows) {
			return newServiceError("NOT_FOUND", "Pull request not found", err)
		}
		if err != nil {
			return newServiceError("DB_ERROR", "Failed to load pull request", err)
		}

		if strings.EqualFold(pr.Status.String, "MERGED") {
			return newServiceError("CONFLICT", "Cannot change reviewers for a merged pull request", nil)
		}

		assignments, err := q.ListReviewerAssignmentsByPullRequest(ctx, arg.PullRequestID)
		if err != nil {
			return newServiceError("DB_ERROR", "Failed to load current reviewers", err)
		}

		assignedReviewerIDs := make(map[int64]struct{}, len(assignments))
		reviewerAssigned := false
		for _, assignment := range assignments {
			assignedReviewerIDs[assignment.ReviewerID] = struct{}{}
			if assignment.ReviewerID == arg.ReviewerToReplaceID {
				reviewerAssigned = true
			}
		}

		if !reviewerAssigned {
			return newServiceError("REVIEWER_NOT_ASSIGNED", "Reviewer is not assigned to this pull request", nil)
		}

		reviewerToReplace, err := q.GetUserByID(ctx, arg.ReviewerToReplaceID)
		if errors.Is(err, sql.ErrNoRows) {
			return newServiceError("NOT_FOUND", "Reviewer to replace not found", err)
		}
		if err != nil {
			return newServiceError("DB_ERROR", "Failed to load reviewer", err)
		}

		teamMembers, err := q.ListActiveUsersByTeam(ctx, reviewerToReplace.TeamID)
		if err != nil {
			return newServiceError("DB_ERROR", "Failed to load team members", err)
		}

		excluded := make(map[int64]struct{}, len(assignedReviewerIDs)+2)
		for id := range assignedReviewerIDs {
			excluded[id] = struct{}{}
		}
		excluded[arg.ReviewerToReplaceID] = struct{}{}
		excluded[pr.AuthorID] = struct{}{}

		var candidates []db.User
		for _, member := range teamMembers {
			if _, skip := excluded[member.ID]; skip {
				continue
			}
			candidates = append(candidates, member)
		}

		if len(candidates) == 0 {
			return newServiceError("NO_REVIEWER_AVAILABLE", "No eligible reviewer found for reassignment", nil)
		}

		newReviewer := s.pickRandomCandidate(candidates)

		if err := q.RemoveReviewer(ctx, db.RemoveReviewerParams{
			PullRequestID: arg.PullRequestID,
			ReviewerID:    arg.ReviewerToReplaceID,
		}); err != nil {
			return newServiceError("DB_ERROR", "Failed to remove existing reviewer", err)
		}

		if _, err := q.AssignReviewer(ctx, db.AssignReviewerParams{
			PullRequestID: arg.PullRequestID,
			ReviewerID:    newReviewer.ID,
		}); err != nil {
			return newServiceError("DB_ERROR", "Failed to assign new reviewer", err)
		}

		return nil
	})
}

func (s *PullRequestService) pickRandomCandidate(users []db.User) db.User {
	if len(users) == 1 {
		return users[0]
	}

	s.randMu.Lock()
	defer s.randMu.Unlock()

	idx := s.randSrc.Intn(len(users))
	return users[idx]
}

func (s *PullRequestService) selectInitialReviewers(candidates []db.User, limit int) []db.User {
	if len(candidates) <= limit {
		return candidates
	}

	s.randMu.Lock()
	perm := s.randSrc.Perm(len(candidates))
	s.randMu.Unlock()

	selected := make([]db.User, 0, limit)
	for i := 0; i < limit && i < len(perm); i++ {
		selected = append(selected, candidates[perm[i]])
	}
	return selected
}
