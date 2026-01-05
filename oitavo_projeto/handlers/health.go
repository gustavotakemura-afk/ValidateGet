package handlers

import (
	"Projetos-Base/models"
	"Projetos-Base/utils"
	"net/http"
)

func Health(w http.ResponseWriter, r *http.Request) {
	response := models.APIResponse{
		Status:  "ok",
		Message: "API is running",
	}

	utils.JSON(w, http.StatusOK, response)
}
