package main

import (
 "fmt"
 "log"
 "net/http"
)

func main() {
  //Define routes
  http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request){
	fmt.Println("Hello, you've reached the server!", w)
  })	

   //start server on :3000
  fmt.Println("server starting on port:3000...")
  err := http.ListenAndServe(":3000", nil)
  if err != nil {
	log.Fatal(err)
  }
}