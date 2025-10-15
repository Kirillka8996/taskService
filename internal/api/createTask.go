package api

import (
	"fmt"
	"net/http"
	error_json "taskService/pkg/errorJson"

	"github.com/go-chi/render"
)

func (api *API) createTask(w http.ResponseWriter, r *http.Request) {
	queryParameters := r.URL.Query()

	title := queryParameters.Get("title")
	description := queryParameters.Get("description")

	task, err := api.s.CreateTask(r.Context(), title, description)
	if err != nil {
		error_json.SendError(w, r, http.StatusBadRequest, fmt.Errorf("ошибка создания таски %v", err).Error())
		return
	}
	render.JSON(w, r, task)
}
