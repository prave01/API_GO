package main

import (
	"fmt"
	"github.com/gorilla/mux"
	"go-crud/routes"
	"log"
	"net/http"
)

func main() {
	r := mux.NewRouter()

	routes.BookRoutes(r)

	fmt.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
