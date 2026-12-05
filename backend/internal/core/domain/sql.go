package domain

type SQLResult struct {
	Columns   []string    `json:"columns"`
	Rows      [][]*string `json:"rows"`
	Truncated bool        `json:"truncated"`
}

type SQLTable struct {
	Schema  string     `json:"schema"`
	Name    string     `json:"name"`
	Preview *SQLResult `json:"preview"`
}
