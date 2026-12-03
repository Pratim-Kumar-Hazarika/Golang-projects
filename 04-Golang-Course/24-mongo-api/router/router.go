package router

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/pratim-kumar-hazarika/mongoapi/controllers"
)

func Router() *mux.Router {

	router := mux.NewRouter()
	router.HandleFunc("/api/movies", controllers.GetAllMovies).Methods(http.MethodGet)
	router.HandleFunc("/api/movie", controllers.CreateMovie).Methods(http.MethodPost)
	router.HandleFunc("/api/movie/{id}", controllers.MarkMovieAsWatched).Methods(http.MethodPut)
	router.HandleFunc("/api/movie/{id}", controllers.DeleteMovie).Methods(http.MethodDelete)
	router.HandleFunc("/api/movie/deleteall", controllers.DeleteAllMovie).Methods(http.MethodDelete)
	return router
}
