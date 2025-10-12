package task

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"taskService/internal/model"
	"taskService/internal/repository"
	"taskService/internal/service"
)

var _ service.TaskService = (*TaskServiceImpl)(nil)

type TaskServiceImpl struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) service.TaskService {
	return &TaskServiceImpl{
		repo: repo,
	}
}

func (s *TaskServiceImpl) CreateTask(ctx context.Context, title string, description string) (model.Task, error) {
	if title == "" || description == "" {
		return model.Task{}, errors.New("параметры не должны быть пустые")
	}
	return s.repo.CreateTask(ctx, title, description)
}

func (s *TaskServiceImpl) GetTaskList(ctx context.Context) ([]model.Task, error) {
	return s.repo.GetTaskList(ctx)

}

func (s *TaskServiceImpl) DeleteTask(ctx context.Context, id string) (bool, error) {
	if _, err := strconv.Atoi(id); err != nil {
		return false, fmt.Errorf("неправильный id %v", err)
	}

	rowsAffected, err := s.repo.DeleteTask(ctx, id)
	if rowsAffected <= 0 {
		return false, errors.New("не удалось удалить, таски по этому id возможно не существует")
	}

	return true, err
}

func (s *TaskServiceImpl) UpdateTask(ctx context.Context, id, title, description, status string) (model.Task, error) {
	if _, err := strconv.Atoi(id); err != nil {
		return model.Task{}, fmt.Errorf("неправильный id %v", err)
	}

	task := &model.Task{
		Id:          id,
		Title:       title,
		Description: description,
		Status:      status,
	}
	return s.repo.UpdateTask(ctx, task)
}
