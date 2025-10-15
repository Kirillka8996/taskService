package api

import (
	"fmt"
	"net/http"
	error_json "taskService/pkg/errorJson"

	"github.com/go-chi/render"
)

// TODO переделать все апи под UpdateRequest UpdateResponse типо как в grpc

func (api *API) updateTask(w http.ResponseWriter, r *http.Request) {
	queryParameters := r.URL.Query()

	title := queryParameters.Get("title")
	description := queryParameters.Get("description")
	status := queryParameters.Get("status")
	id := queryParameters.Get("id")

	task, err := api.s.UpdateTask(r.Context(), id, title, description, status)
	if err != nil {
		error_json.SendError(w, r, http.StatusBadRequest, fmt.Errorf("ошибка обновления таски %v", err).Error())
		return
	}
	render.JSON(w, r, task)
}
