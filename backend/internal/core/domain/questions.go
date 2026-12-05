package domain

import (
	"encoding/json"
	"slices"
	"time"
)

type QuestionCategory struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Position int    `json:"position"`
}

// QuestionSubcategory is the second (and last) level under a question category.
type QuestionSubcategory struct {
	Slug     string `json:"slug"`
	Category string `json:"category"`
	Name     string `json:"name"`
	Position int    `json:"position"`
}

type QuestionEncounter struct {
	Source  string  `json:"source"`
	Company *string `json:"company"`
}

type Question struct {
	ID         int64               `json:"id"`
	Title      string              `json:"title"`
	Category   *string             `json:"category"`    // optional
	Subcat     *string             `json:"subcategory"` // optional, only together with a category
	Companies  []string            `json:"companies"`   // derived from encounters
	Encounters []QuestionEncounter `json:"encounters"`
	FollowUps  []string            `json:"followUps"`
	Answer     json.RawMessage     `json:"answer"` // rich blocks
	UpdatedAt  time.Time           `json:"updatedAt"`
}

func (q *Question) DeriveCompanies() {
	q.Companies = []string{}
	for _, encounter := range q.Encounters {
		if encounter.Company != nil {
			q.Companies = append(q.Companies, *encounter.Company)
		}
	}
	slices.Sort(q.Companies)
	q.Companies = slices.Compact(q.Companies)
}
