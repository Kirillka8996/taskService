package api

import (
	"log"
	"net/http"
	"taskService/config"
	"taskService/internal/service"

	"github.com/go-chi/chi/v5"
)

type API struct {
	s    service.TaskService
	mux  *chi.Mux
	conf *config.Config
}

func NewAPIService(s service.TaskService, mux *chi.Mux, conf *config.Config) *API {
	return &API{
		s:    s,
		mux:  mux,
		conf: conf,
	}
}

func (api *API) MustStart() {
	log.Printf("Starting api... on %s\n", api.conf.AddrAPI)
	err := http.ListenAndServe(api.conf.AddrAPI, api.mux)
	if err != nil {
		log.Fatalf("failed to start http server: %v", err)
	}
}
