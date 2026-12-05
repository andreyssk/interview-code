package domain

import (
	"time"
)

type MistakeType struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Count       int       `json:"count"`
	CreatedAt   time.Time `json:"createdAt"`
}

type Mistake struct {
	ID        int64     `json:"id"`
	TypeID    int64     `json:"typeId"`
	AttemptID *int64    `json:"attemptId"`
	TaskSlug  string    `json:"taskSlug"`
	Code      string    `json:"code"`
	Status    string    `json:"status"`
	Output    string    `json:"output"`
	CreatedAt time.Time `json:"createdAt"`
}

// MistakeRef says which type an attempt was filed under.
type MistakeRef struct {
	ID        int64  `json:"id"`
	TypeID    int64  `json:"typeId"`
	TypeTitle string `json:"typeTitle"`
}

type MistakeTypeDetail struct {
	MistakeType
	Mistakes []Mistake `json:"mistakes"`
}
