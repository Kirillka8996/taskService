package api

import (
	"fmt"
	"net/http"

	"github.com/go-chi/render"
)

// TODO сделать не по квери параметру а по пути /deleteTask/{id}
func (api *API) deleteTask(w http.ResponseWriter, r *http.Request) {
	queryParameters := r.URL.Query()

	id := queryParameters.Get("id")

	deleted, err := api.s.DeleteTask(r.Context(), id)
	if err != nil {
		http.Error(w, fmt.Errorf("ошибка удаления таски %v", err).Error(), http.StatusBadRequest)
		return
	}

	render.JSON(w, r, deleted)
}
