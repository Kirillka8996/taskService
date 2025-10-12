package api

import (
	"fmt"
	"net/http"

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
		http.Error(w, fmt.Errorf("ошибка обновления таски %v", err).Error(), http.StatusBadRequest)
		return
	}
	render.JSON(w, r, task)
}
