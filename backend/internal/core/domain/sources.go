package domain

type Source struct {
	Slug string  `json:"slug"`
	Name string  `json:"name"`
	Link *string `json:"link"`
	// IconURL is where the image is served (versioned, so it can be cached); nil when the source has no icon.
	IconURL *string `json:"iconUrl"`
}
