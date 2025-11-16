package db

import (
	"context"
)

func (q *Queries) GetCandidateReviewers(ctx context.Context, authorID int64) ([]User, error) {
	author, err := q.GetUserByID(ctx, authorID)
	if err != nil {
		return nil, err
	}

	teamMembers, err := q.ListActiveUsersByTeam(ctx, author.TeamID)
	if err != nil {
		return nil, err
	}

	candidates := make([]User, 0, len(teamMembers))
	for _, member := range teamMembers {
		if member.ID == authorID {
			continue
		}
		candidates = append(candidates, member)
	}

	return candidates, nil
}
