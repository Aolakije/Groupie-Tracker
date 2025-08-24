package domain

// Teaser mirrors the upstream groupietracker-teaser/data.json payload
type Teaser struct {
	ID       int      `json:"id"`
	Name     string   `json:"name"`
	Genres   []string `json:"genres"`
	TopSongs []string `json:"top_songs"`
	Teaser   string   `json:"teaser"`
	Image    string   `json:"image"`
}
