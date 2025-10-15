package api

import (
	"fmt"
	"net/http"
	error_json "taskService/pkg/errorJson"

	"github.com/go-chi/render"
)

// TODO сделать не по квери параметру а по пути /deleteTask/{id}
func (api *API) deleteTask(w http.ResponseWriter, r *http.Request) {
	queryParameters := r.URL.Query()

	id := queryParameters.Get("id")

	deleted, err := api.s.DeleteTask(r.Context(), id)
	if err != nil {
		error_json.SendError(w, r, http.StatusBadRequest, fmt.Errorf("ошибка удаления таски %v", err).Error())
		return
	}

	render.JSON(w, r, map[string]bool{
		"success": deleted,
	})
}
