package models

import "taskService/internal/model"

type CreateRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type CreateResponse struct {
	model.Task
}
