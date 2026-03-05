package main

import (
 "fmt"
 "log"
 "net/http"
)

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

}

func main() {
  //Define routes
  http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request){
	fmt.Println("Hello, you've reached the server!")
  })	

   //start server on :3000
  fmt.Println("server starting on port:3000...")
  err := http.ListenAndServe(":3000", nil)
  if err != nil {
	log.Fatal(err)
  }
}