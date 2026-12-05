package domain

import (
	"errors"
	"time"
)

// SessionParams describes a session to start. Count is a wish: a smaller pool gives fewer items.
type SessionParams struct {
	Kind       string // question | quiz
	Mode       string // random | srs
	Count      int
	Categories []string // questions only; empty = all
	Companies  []string // questions only; empty = all, otherwise questions tagged with any of them
}

type SessionItem struct {
	Position int        `json:"position"`
	ItemID   int64      `json:"itemId"`
	Title    string     `json:"title"`
	Rating   *int       `json:"rating"`
	RatedAt  *time.Time `json:"ratedAt"`
}

// Session is one study session. Items are only filled in by GetSession.
type Session struct {
	ID         int64         `json:"id"`
	Kind       string        `json:"kind"`
	Mode       string        `json:"mode"`
	Categories []string      `json:"categories"`
	CreatedAt  time.Time     `json:"createdAt"`
	FinishedAt *time.Time    `json:"finishedAt"`
	Total      int           `json:"total"`
	Counts     [4]int        `json:"counts"` // items per rating, indexed by rating
	Items      []SessionItem `json:"items,omitempty"`
}

// ErrEmptyPool means nothing matches the requested session, so it cannot start.
var ErrEmptyPool = errors.New("no items to play")

// UncategorizedSlug stands for "questions without a category" in a session's category filter.
const UncategorizedSlug = "uncategorized"

// Ratings a user gives an item after seeing the answer.
const (
	RatingVeryBad = 0
	RatingBad     = 1
	RatingAlmost  = 2
	RatingCorrect = 3
)
