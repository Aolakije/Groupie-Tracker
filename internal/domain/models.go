package domain

// Artist mirrors the upstream /api/artists payload.
type Artist struct {
	ID              int      `json:"id"`
	Image           string   `json:"image"`
	Name            string   `json:"name"`
	Members         []string `json:"members"`
	CreationDate    int      `json:"creationDate"`
	FirstAlbum      string   `json:"firstAlbum"`   // dd-mm-yyyy upstream
	LocationsURL    string   `json:"locations"`    // link to /api/locations/{id}
	ConcertDatesURL string   `json:"concertDates"` // link to /api/dates/{id}
	RelationsURL    string   `json:"relations"`    // link to /api/relation/{id}
}

// ArtistDates mirrors /api/dates/{id}.
type ArtistDates struct {
	ID    int      `json:"id"`
	Dates []string `json:"dates"` // dd-mm-yyyy strings (sometimes prefixed with "*")
}

// ArtistLocations mirrors /api/locations/{id}.
type ArtistLocations struct {
	ID        int      `json:"id"`
	Locations []string `json:"locations"` // e.g., "los_angeles-usa"
}

// ArtistRelation mirrors /api/relation/{id}`s "datesLocations" mapping.
type ArtistRelation struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"` // city-slug -> []dd-mm-yyyy
}
