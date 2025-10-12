package repository

import (
	"context"
	"taskService/internal/model"
)

type TaskRepository interface {
	CreateTask(ctx context.Context, title string, description string) (model.Task, error)
	GetTaskList(ctx context.Context) ([]model.Task, error)
	DeleteTask(ctx context.Context, id string) (int64, error)
	UpdateTask(ctx context.Context, task *model.Task) (model.Task, error)
}
