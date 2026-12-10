package dto

import "praktika_backend/internal/domain"

type SubmitScoreRequest struct {
	Average  int `json:"average" validate:"required,gt=0,lte=60000"`
	Best     int `json:"best" validate:"required,gt=0,lte=60000,ltefield=Average"`
	Worst    int `json:"worst" validate:"required,gt=0,lte=60000,gtefield=Average"`
	Mistakes int `json:"mistakes" validate:"gte=0"`
}

func (r SubmitScoreRequest) ToDomain() domain.Score {
	return domain.Score{
		Average:  r.Average,
		Best:     r.Best,
		Worst:    r.Worst,
		Mistakes: r.Mistakes,
	}
}

type ScoreResponse struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Average   int    `json:"average"`
	Best      int    `json:"best"`
	Worst     int    `json:"worst"`
	Mistakes  int    `json:"mistakes"`
	CreatedAt string `json:"createdAt"`
}

func NewScoreResponse(s domain.Score) ScoreResponse {
	return ScoreResponse{
		ID:        s.ID,
		Name:      s.UserName,
		Average:   s.Average,
		Best:      s.Best,
		Worst:     s.Worst,
		Mistakes:  s.Mistakes,
		CreatedAt: s.CreatedAt,
	}
}

type LeaderboardFilter struct {
	Top  int    `query:"top" validate:"gte=0,lte=50"`
	User string `query:"user" validate:"omitempty,max=20,alpha"`
}

func (r LeaderboardFilter) ToDomain() domain.LeaderboardFilter {
	top := r.Top
	if top == 0 {
		top = 10
	}
	return domain.LeaderboardFilter{Top: top, User: r.User}
}

type LeaderboardResponse struct {
	Scores []ScoreResponse `json:"scores"`
}

func NewLeaderboardResponse(scores []domain.Score) LeaderboardResponse {
	resp := LeaderboardResponse{Scores: make([]ScoreResponse, 0, len(scores))}
	for _, s := range scores {
		resp.Scores = append(resp.Scores, NewScoreResponse(s))
	}
	return resp
}
