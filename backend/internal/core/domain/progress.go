package domain

type Progress struct {
	TopicXP map[string]float64 `json:"topicXp"`
	Levels  map[string]int     `json:"levels"`
	Streak  int                `json:"streak"`
}
