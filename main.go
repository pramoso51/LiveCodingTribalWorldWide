package main

import (
	"livecoding/handlers"
	"net/http"
)

func main() {
	http.HandleFunc("GET /demographic-summary", handlers.GetDatos)

	if err := http.ListenAndServe(":8000", nil); err != nil {
		panic(err)
	}
}
