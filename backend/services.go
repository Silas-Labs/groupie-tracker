package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// data fetcher - this is a helper function to fetch data from the given URL and decode it into the target struct
func fetchData(url string, target interface{}) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to fetch: %s", resp.Status)
	}

	return json.NewDecoder(resp.Body).Decode(target)
}

/*
fetch all the data - we have two endpoints to fetch from: /artists and /relation. We can create two separate functions to fetch from each endpoint, and then a combined function to build the complete dataset for rendering the homepage "index.html" with all artists' data, including their concerts' locations and dates.
*/


// fetch artists data
func GetArtists() ([]Artist, error) {
	var artists []Artist
	err := fetchData("https://groupietrackers.herokuapp.com/api/artists", &artists)
	return artists, err
}

// fetch relations data
func GetRelations() ([]Relation, error) {
	var wrapper struct {
		Relations []Relation `json:"index"`
	}
	err := fetchData("https://groupietrackers.herokuapp.com/api/relation", &wrapper)
	return wrapper.Relations, err
}

// combined fetch - this function combines the artists and relations data to build a complete dataset for rendering the homepage "index.html" with all artists' data, including their concerts' locations and dates.
func BuildArtistDataSet() ([]ArtistData, error) {

	// fetch artists data
	artists, err := GetArtists()
	if err != nil {
		return nil, err
	}

	// fetch relations data
	relations, err := GetRelations()
	if err != nil {
		return nil, err
	}

	// build the complete dataset for rendering the homepage "index.html" with all artists' data, including their concerts' locations and dates.
	var ArtistDataSet []ArtistData

	for _, artist := range artists {
		var concerts []Concert

		// find the corresponding relations for the current artist and build the concerts data
		for _, relation := range relations {
			if relation.ID == artist.ID {
				for location, dates := range relation.DatesLocations {
					concerts = append(concerts, Concert{
						Location: location,
						Dates:    dates,
					})
				}
			}
		}

		// append the artist data along with their concerts to the ArtistDataSet
		ArtistDataSet = append(ArtistDataSet, ArtistData{
			Artist:   artist,
			Concerts: concerts,
		})
	}

	// return the complete dataset for rendering the homepage "index.html" with all artists' data, including their concerts' locations and dates.
	return ArtistDataSet, nil
}