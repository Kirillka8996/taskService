package service

import (
	"context"
	"taskService/internal/model"
)

type TaskService interface {
	CreateTask(ctx context.Context, title string, description string) (model.Task, error)
	GetTaskList(ctx context.Context) ([]model.Task, error)
	DeleteTask(ctx context.Context, id string) (bool, error)
	UpdateTask(ctx context.Context, id string, title string, description string, status string) (model.Task, error)
}
