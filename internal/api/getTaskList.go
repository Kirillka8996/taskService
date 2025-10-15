package api

import (
	"fmt"
	"net/http"
	error_json "taskService/pkg/errorJson"

	"github.com/go-chi/render"
)

func (api *API) getTaskList(w http.ResponseWriter, r *http.Request) {
	tasks, err := api.s.GetTaskList(r.Context())
	if err != nil {
		error_json.SendError(w, r, http.StatusBadRequest, fmt.Errorf("ошибка получения тасок %v", err).Error())
		return
	}
	render.JSON(w, r, tasks)
}
