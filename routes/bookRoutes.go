package routes

import (
	"go-crud/handlers"
	"go-crud/middleware"

	"github.com/gorilla/mux"
)

func BookRoutes(r *mux.Router) {
	bookRouter := r.PathPrefix("/books").Subrouter()

	// Apply middleware
	bookRouter.Use(middleware.LogMiddleware)

	bookRouter.HandleFunc("", handlers.GetBooks).Methods("GET")
}
