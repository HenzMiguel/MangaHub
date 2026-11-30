package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main() {
	mux := chi.NewRouter()

	api := chi.NewRouter()

	api.Get("/manga/{id}", func(w http.ResponseWriter, r *http.Request) {

	})

	api.Get("/manga", func(w http.ResponseWriter, r *http.Request) {

	})

	api.Get("/reading", func(w http.ResponseWriter, r *http.Request) {

	})

	api.Get("/query/{name}", func(w http.ResponseWriter, r *http.Request) {})

	mux.Mount("/api/v1", api)
	fmt.Println("http://localhost:8080/swagger/")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		fmt.Println("Server shutting down")
	}
}
