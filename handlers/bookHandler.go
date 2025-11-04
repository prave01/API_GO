package handlers

import (
	"go-crud/models"
	"go-crud/utils"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

var Books = []models.Book{
	{
		Id:     1,
		Title:  "The dead poet society",
		Author: "Praveen",
	},
	{
		Id:     2,
		Title:  "My life",
		Author: "Tony Stark",
	},
}

func GetBooks(w http.ResponseWriter, r *http.Request) {
	utils.RespondJSON(w, http.StatusOK, Books)
}

func GetBook(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, err := strconv.Atoi(params["id"])

	if err != nil {
		utils.RespondError(w, http.StatusOK, "Invalid book id")
		return
	}

	for _, b := range Books {
		if b.Id == id {
			utils.RespondJSON(w, http.StatusOK, b)
			return
		}
	}
}
