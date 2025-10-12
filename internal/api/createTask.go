package api

import (
	"fmt"
	"net/http"

	"github.com/go-chi/render"
)

func (api *API) createTask(w http.ResponseWriter, r *http.Request) {
	queryParameters := r.URL.Query()

	title := queryParameters.Get("title")
	description := queryParameters.Get("description")
	id, err := api.s.CreateTask(r.Context(), title, description)
	if err != nil {
		http.Error(w, fmt.Errorf("ошибка создания таски %v", err).Error(), http.StatusBadRequest)
		return
	}
	render.JSON(w, r, id)
}
