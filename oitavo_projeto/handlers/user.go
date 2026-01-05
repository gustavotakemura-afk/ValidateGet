package handlers

import (
	"Projetos-Base/models"
	"Projetos-Base/utils"
	"net/http"
	"strconv"
)

func GetUser(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing user ID", http.StatusBadRequest)
		return
	}
	userID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "id must be a number", http.StatusBadRequest)
		return
	}
	if userID != 1 {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	user := models.User{
		ID:    1,
		Name:  "John",
		Email: "john@email.com",
	}

	response := models.APIResponse{
		Status: "ok",
		Data:   user,
	}

	utils.JSON(w, http.StatusOK, response)
}
