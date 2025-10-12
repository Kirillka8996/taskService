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
	r.Post("/createTask", api.createTask)
	r.Delete("/deleteTask", api.deleteTask)
	r.Patch("/updateTask", api.updateTask)
	r.Get("/taskList", api.getTaskList)
	return r
}
