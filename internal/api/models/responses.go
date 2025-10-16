package models

type ErrorResponse struct {
	Error string `json:"error"`
	Code  int    `json:"code"`
}

type DeleteResponse struct {
	Success bool `json:"success"`
}
