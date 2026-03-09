package main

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
Dates Date `json:"dates"`
}

type Date struct {
  Id int `json:"id"`
  Dates []string `json:"dates"`
}

type Relation struct { 
  Id int `json:"id"`
  DatesLocation map[string][]string `json:"datesLocations"` //match API keys exactly 
}

type LocationIndex struct {
	
}