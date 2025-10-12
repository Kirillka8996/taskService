package postgre

import (
	"context"
	"fmt"
	"log"
	"taskService/config"
	"taskService/internal/model"
	"taskService/internal/repository"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/georgysavva/scany/v2/pgxscan"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepositoryImpl struct {
	db *pgxpool.Pool
}

func MustNewTaskRepository(ctx context.Context, conf *config.ConfigDatabase) repository.TaskRepository {
	repo, err := NewTaskRepository(ctx, conf)
	if err != nil {
		log.Fatalf("failed to create TaskRepository %v", err)
	}
	return repo
}

func NewTaskRepository(ctx context.Context, conf *config.ConfigDatabase) (repository.TaskRepository, error) {
	pool, err := pgxpool.New(ctx, fmt.Sprintf("host=%s port=%s user=%s password=%s database=%s sslmode=%s", conf.Host, conf.Port, conf.User, conf.Password, conf.Name, conf.SSL))
	if err != nil {
		return nil, fmt.Errorf("failed to create pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}
	return &TaskRepositoryImpl{
		db: pool,
	}, nil
}

func (r *TaskRepositoryImpl) CreateTask(ctx context.Context, title string, description string) (model.Task, error) {
	var task model.Task

	builderInsert := sq.Insert("tasks").
		PlaceholderFormat(sq.Dollar).
		Columns("title", "description").
		Values(title, description).
		Suffix("RETURNING id,title, description, status, created_at")

	query, args, err := builderInsert.ToSql()
	if err != nil {
		return task, fmt.Errorf("failed to build query: %w", err)
	}

	if err := pgxscan.Get(ctx, r.db, &task, query, args...); err != nil {
		return task, fmt.Errorf("failed to execute query: %w", err)

	}

	return task, nil
}

func (r *TaskRepositoryImpl) GetTaskList(ctx context.Context) ([]model.Task, error) {
	builderSelect := sq.Select("id", "title", "description", "status", "created_at").
		From("tasks").
		Where(sq.Eq{"deleted_at": nil}).
		OrderBy("id ASC")

	query, args, err := builderSelect.ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build query: %w", err)
	}

	var tasks []model.Task
	if err := pgxscan.Select(ctx, r.db, &tasks, query, args...); err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	return tasks, nil
}

func (r *TaskRepositoryImpl) DeleteTask(ctx context.Context, id string) (int64, error) {
	builderDelete := sq.Update("tasks").
		PlaceholderFormat(sq.Dollar).
		Set("deleted_at", time.Now()).
		Where(sq.Eq{"id": id, "deleted_at": nil})
	query, args, err := builderDelete.ToSql()
	if err != nil {
		return -1, fmt.Errorf("failed to build query: %w", err)

	}
	res, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return -1, fmt.Errorf("failed to execute query: %w", err)
	}

	return res.RowsAffected(), nil
}

func (r *TaskRepositoryImpl) UpdateTask(ctx context.Context, task *model.Task) (model.Task, error) {
	builderUpdate := sq.Update("tasks").
		PlaceholderFormat(sq.Dollar)

	if task.Title != "" {
		builderUpdate = builderUpdate.Set("title", task.Title)
	}
	if task.Status != "" {
		builderUpdate = builderUpdate.Set("status", task.Status)
	}
	if task.Description != "" {
		builderUpdate = builderUpdate.Set("description", task.Description)
	}

	builderUpdate = builderUpdate.
		Where(sq.Eq{"id": task.Id, "deleted_at": nil}).
		Suffix("RETURNING id, title, description, status, created_at")

	query, args, err := builderUpdate.ToSql()
	if err != nil {
		return model.Task{}, fmt.Errorf("failed to build query: %w", err)
	}

	var updatedTask model.Task
	if err := pgxscan.Get(ctx, r.db, &updatedTask, query, args...); err != nil {
		return model.Task{}, fmt.Errorf("failed to execute query: %w", err)
	}

	return updatedTask, nil
}
