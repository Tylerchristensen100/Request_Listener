package main

import (
	"log"
	"net/http"

	"github.com/tylerchristensen100/request_listener/internal"
)

func main() {
	router := internal.Router()

	log.Printf("Starting server on :8080")

	err := http.ListenAndServe(":8080", router)
	if err != nil {
		panic(err)
	}
}
