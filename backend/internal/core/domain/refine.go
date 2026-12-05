package domain

type RefineSkill struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	QuestionCount int    `json:"questionCount"`
}

type RefineQuestion struct {
	ID          int64  `json:"id"`
	Prompt      string `json:"prompt"`
	Language    string `json:"language"`
	Answer      string `json:"answer"`
	StarterCode string `json:"starterCode"`
}
