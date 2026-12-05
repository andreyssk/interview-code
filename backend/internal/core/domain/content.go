package domain

import (
	"encoding/json"
)

// Content is everything the frontend needs to render problems and theory; it is small, so it is served in one piece.
type Content struct {
	Sections   []Section  `json:"sections"`
	Categories []Category `json:"categories"`
	Companies  []Company  `json:"companies"`
	Sources    []Source   `json:"sources"`
	Tasks      []Task     `json:"tasks"`
	Articles   []Article  `json:"articles"`
	// DefaultTimeLimitSec is the run limit of tasks that do not set their own.
	DefaultTimeLimitSec int `json:"defaultTimeLimitSec"`
	// Interview questions and their categories.
	QuestionCategories []QuestionCategory    `json:"questionCategories"`
	QuestionSubcats    []QuestionSubcategory `json:"questionSubcategories"`
	Questions          []Question            `json:"questions"`
	Quizzes            []Quiz                `json:"quizzes"`
}

type Section struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Position int    `json:"position"`
}

type Category struct {
	Slug     string `json:"slug"`
	Section  string `json:"section"`
	Name     string `json:"name"`
	Glyph    string `json:"glyph"`
	Color    string `json:"color"`
	JP       string `json:"jp"`
	Position int    `json:"position"`
}

type Company struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
	Tone string `json:"tone"`
	// Description is optional text for the company page; empty when none.
	Description string `json:"description"`
}

// Task is the full definition of a problem. The JSON fields are passed through as they are stored.
type Task struct {
	Slug       string   `json:"slug"`
	Number     int      `json:"number"` // 0 on create = take the next one
	Title      string   `json:"title"`
	Difficulty string   `json:"difficulty"`
	Categories []string `json:"categories"`
	// SectionSlugs stores direct assignments to a section without a subcategory.
	SectionSlugs   []string        `json:"sectionSlugs"`
	Companies      []string        `json:"companies"`
	Sources        []string        `json:"sources"`
	LeetcodeURL    *string         `json:"leetcodeUrl"`
	Description    json.RawMessage `json:"description"`
	SolutionNotes  json.RawMessage `json:"solutionNotes"`
	CommonMistakes json.RawMessage `json:"commonMistakes"`
	Solution       *string         `json:"solution"`
	Signature      json.RawMessage `json:"signature"`
	Tests          json.RawMessage `json:"tests"`
	TestCode       *string         `json:"testCode,omitempty"`
	Complexity     json.RawMessage `json:"complexity"`
	Template       *string         `json:"template"`
	SQLSetup       *string         `json:"sqlSetup,omitempty"`
	// TimeLimitSec caps how long the program may run; nil means the server default (see Content.DefaultTimeLimitSec).
	TimeLimitSec *int `json:"timeLimitSec"`
	// Section is only read on save: where to put categories this task mentions that do not exist yet.
	Section string `json:"section,omitempty"`
}

type Article struct {
	Slug       string          `json:"slug"`
	Title      string          `json:"title"`
	Summary    string          `json:"summary"`
	Content    json.RawMessage `json:"content"`
	SourceName *string         `json:"sourceName"`
	SourceURL  *string         `json:"sourceUrl"`
	Category   *string         `json:"category"`
	Categories []string        `json:"categories"`
	Tasks      []string        `json:"tasks"`
	// Section is only read on save: where to put categories this article mentions that do not exist yet.
	Section string `json:"section,omitempty"`
}

// TaskRunInfo is what a run needs to know about a task.
type TaskRunInfo struct {
	HasTests     bool
	TestCode     *string
	TimeLimitSec *int // nil = default
}
