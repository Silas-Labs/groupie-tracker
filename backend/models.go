package main

// this file will contain the services for the backend, which will be used to handle requests from the frontend


//define structures for artist, locations, date and relation
type Artist struct {
  Id int `json:"id"`
  Image string `json:"image"`
  Name string `json:"name"`
  Members []string `json:"members"`
  CreationDate int `json:"creationDate"`
  FirstAlbum string `json:"firstAlbum"`
  Locations string `json:"locations"` //this is because the artist object expects an url string not the whole location object 
  ConcertDates string`json:"concertDates"`
  Relations string `json:"relations"`
}

type Location struct {
Id int `json:"id"`
Locations []string `json:"locations"`
Dates string `json:"dates"`
}

type Date struct {
  Id int `json:"id"`
  Dates []string `json:"dates"`
}

type Relation struct { 
  Id int `json:"id"`
  DatesLocation map[string][]string `json:"datesLocations"` //match API keys exactly 
}

//this struct is necessarry for unmarshalling /locations , /dates and /relations end points 
type LocationIndex struct {
	Index []Location `json:"index"`
}

type DateIndex struct {
  Index []Date `json:"index"`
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