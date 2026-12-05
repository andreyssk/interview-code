package domain

import (
	"time"
)

type Attempt struct {
	UserID     int64  `json:"-"`
	ID         int64  `json:"id"`
	TaskSlug   string `json:"taskSlug"`
	Code       string `json:"code"`
	Status     string `json:"status"` // passed | failed | compile | timeout | saved | manual
	Output     string `json:"output"`
	DurationMs int    `json:"durationMs"`
	Language   string `json:"language"` // go | java; what the code is written in
	// Time on the user's own stopwatch when a passing attempt was submitted; nil when not timed or discarded.
	SolveTimeMs *int64    `json:"solveTimeMs"`
	CreatedAt   time.Time `json:"createdAt"`
	// Set when the attempt was filed in the mistakes journal.
	Mistake *MistakeRef `json:"mistake"`
}

type TaskStats struct {
	TaskSlug      string    `json:"taskSlug"`
	Passed        int       `json:"passed"` // verified passes and manual solves
	Failed        int       `json:"failed"` // wrong answer, compile error, or timeout
	LastAttemptAt time.Time `json:"lastAttemptAt"`
}
