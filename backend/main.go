package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	_ "github.com/henzmiguel/mangahub/docs"
)

// @title MangaHub
// @version 1.0
// @description REST API
// @BasePath /api/v1
func main() {
	mux := chi.NewRouter()
	mux.Get("/swagger/*", httpSwagger.Handler())

	api := chi.NewRouter()

	// @Summary Search a manga by ID
	// @Produce json
	// @Param id path int true "Manga ID"
	// @Success 200 {string} string
	// @Router /manga/{id} [get]
	api.Get("/manga/{id}", func(w http.ResponseWriter, r *http.Request) {

	})

	//@summary Get the page with manga examples
	//@Produce json
	//@Success 200 {string} string
	//@Router /manga [get]
	api.Get("/manga", func(w http.ResponseWriter, r *http.Request) {

	})

	//@summary Get the mangas that the user is reading
	//@Produce json
	//@Sucess 200 {string} string
	//@Router /reading [get]
	api.Get("/reading", func(w http.ResponseWriter, r *http.Request) {

	})

	//@summary Search for a mange by name
	//@Param name path string true "Manga Name"
	//@Produce json
	//@Sucess 200 {string} string
	//@Router /manga/{name} [get]
	api.Get("/manga/{name}", func(w http.ResponseWriter, r *http.Request) {})

	mux.Mount("/api/v1", api)
	fmt.Println("http://localhost:8080/swagger/")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		fmt.Println("Server shutting down")
	}
}
