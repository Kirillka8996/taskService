package api

import (
	"fmt"
	"net/http"
	"taskService/internal/api/models"
	error_json "taskService/pkg/errorJson"

	"github.com/go-chi/render"
)

func (api *API) deleteTask(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	deleted, err := api.s.DeleteTask(r.Context(), id)
	if err != nil {
		error_json.SendError(w, r, http.StatusBadRequest, fmt.Errorf("ошибка удаления таски %v", err).Error())
		return
	}

	response := models.DeleteResponse{
		Success: deleted,
	}

	render.JSON(w, r, response)
}
