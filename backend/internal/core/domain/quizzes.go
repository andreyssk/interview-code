package domain

import (
	"time"
)

// QuizStage is one step of a quiz: a code snippet, the output (or behavior) it produces, and a short why.
type QuizStage struct {
	Code        string         `json:"code"`
	Answer      string         `json:"answer"`
	Explanation string         `json:"explanation"`
	FollowUps   []QuizFollowUp `json:"followUps,omitempty"`
}

type QuizFollowUp struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// Quiz is an ordered list of stages, each revealed by the user on demand.
type Quiz struct {
	ID        int64       `json:"id"`
	Title     string      `json:"title"` // optional prompt
	Language  string      `json:"language"`
	Stages    []QuizStage `json:"stages"`
	Companies []string    `json:"companies"`
	Sources   []string    `json:"sources"`
	UpdatedAt time.Time   `json:"updatedAt"`
}
