package utils

import (
	"booksapi/models"
	"encoding/json"
	"errors"
	"net/http"
)

func ValidateBook(b models.Book) error {
	if b.Title == "" {
		return errors.New("поле 'title' не может быть пустым")
	}
	return nil
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func WriteError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(ErrorResponse{Error: msg})
}
