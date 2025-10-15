package api

import "github.com/go-chi/chi/v5"

func (api *API) AddTaskRoute() {
	api.mux.Mount("/api", apiRouter(api))
}

func apiRouter(api *API) chi.Router {
	r := chi.NewRouter()

	r.Mount("/v1", v1Router(api))

	return r
}

func v1Router(api *API) chi.Router {
	r := chi.NewRouter()
	r.Post("/task", api.createTask)
	r.Delete("/task/{id}", api.deleteTask)
	r.Patch("/task", api.updateTask)
	r.Get("/task-list", api.getTaskList)
	return r
}
