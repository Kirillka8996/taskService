package error_json

import (
	"net/http"
	"taskService/internal/api/models"

	"github.com/go-chi/render"
)

func SendError(w http.ResponseWriter, r *http.Request, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	render.JSON(w, r, models.ErrorResponse{
		Error: message,
		Code:  statusCode,
	})
}
