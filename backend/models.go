package main

// define structures for artist, locations, date and relation
type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Locations    string   `json:"locations"` // this is because the artist object expects an url string not the whole location object
	ConcertDates string   `json:"concertDates"`
	Relations    string   `json:"relations"`
}

type Location struct {
	ID        int      `json:"id"`
	Locations []string `json:"locations"`
	// Dates string `json:"dates"`
}

type Dates struct {
	ID    int      `json:"id"`
	Dates []string `json:"dates"`
}

type Relation struct {
	ID            int                 `json:"id"`
	DatesLocation map[string][]string `json:"datesLocations"` // match API keys exactly
}

// this struct is necessarry for unmarshalling /locations , /dates and /relations end points
type LocationIndex struct {
	Index []Location `json:"index"`
}

type DateIndex struct {
	Index []Dates `json:"index"`
}

type RelationIndex struct {
	Index []Relation `json:"index"`
}

// for rendering (this is what we use to render the homepage "index.html" with all artists' data, including their concerts' locations and dates)
type Concert struct {
	Location string
	Dates    []string
}

type ArtistData struct {
	Artist
	Concerts []Concert
}

// for pagination (this is what we use to render the homepage "index.html" with paginated artists' data, including their concerts' locations and dates)
type PaginationData struct {
	Artists     []ArtistData
	CurrentPage int
	TotalPages  int
}