package model

import "time"

type TeamMember struct {
	UserID   string `json:"user_id" binding:"required"`
	Username string `json:"username" binding:"required"`
	IsActive bool   `json:"is_active" binding:"required"`
}

type Team struct {
	Name    string       `json:"team_name" binding:"required"`
	Members []TeamMember `json:"members" binding:"required"`
}

type User struct {
	ID       string `json:"user_id"`
	Username string `json:"username"`
	TeamName string `json:"team_name"`
	IsActive bool   `json:"is_active"`
}

type PullRequest struct {
	ID                string     `json:"pull_request_id" binding:"required"`
	Name              string     `json:"pull_request_name" binding:"required"`
	AuthorID          string     `json:"author_id" binding:"required"`
	Status            string     `json:"status" binding:"required"`
	AssignedReviewers []string   `json:"assigned_reviewers" binding:"required"`
	CreatedAt         time.Time  `json:"createdAt,omitempty"`
	MergedAt          *time.Time `json:"mergedAt,omitempty"`
}

type PullRequestShort struct {
	ID       string `json:"pull_request_id"`
	Name     string `json:"pull_request_name"`
	AuthorID string `json:"author_id"`
	Status   string `json:"status"`
}

type ErrorResponse struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}
