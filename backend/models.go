package main

//define structures for artist, locations, date and relation
type Artist struct {
  Id int `json:"id"`
  Image string `json:"image"`
  Name string `json:"name"`
  Members []string `json:"members"`
  CreationDate int `json:"ceationDate"`
  FirstAlbum string `json:"firstAlbum"`
  Locations Location `json:"locations"`
  ConcertDates Date `json:"concertDates"`
  Relations Relation `json:"relations"`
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
  DatesLocation map[string][]string `json:"datesLocations"`
}