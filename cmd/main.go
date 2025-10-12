package main

import (
	"context"
	"taskService/config"
	"taskService/internal/api"
	"taskService/internal/repository/postgre"
	"taskService/internal/service/task"

	"github.com/go-chi/chi/v5"
)

func main() {
	ctx := context.Background()

	conf := config.MustNewConfig()

	repo := postgre.MustNewTaskRepository(ctx, conf.ConfigDB)
	service := task.NewTaskService(repo)

	mux := chi.NewRouter()

	apiServer := api.NewAPIService(service, mux, conf)

	apiServer.AddTaskRoute()

	apiServer.MustStart()

}
