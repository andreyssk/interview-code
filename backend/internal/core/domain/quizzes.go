package domain

import (
	"time"
)

// QuizStage is one step of a quiz: a code snippet, the output (or behavior) it produces, and a short why.
type QuizStage struct {
	Code        string `json:"code"`
	Answer      string `json:"answer"`
	Explanation string `json:"explanation"`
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
