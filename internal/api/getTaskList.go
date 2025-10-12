package api

import (
	"fmt"
	"net/http"

	"github.com/go-chi/render"
)

func (api *API) getTaskList(w http.ResponseWriter, r *http.Request) {
	tasks, err := api.s.GetTaskList(r.Context())
	if err != nil {
		http.Error(w, fmt.Errorf("ошибка получения тасок %v", err).Error(), http.StatusInternalServerError)
		return
	}
	render.JSON(w, r, tasks)
}
