package handlers

import (
	"booksapi/models"
	"booksapi/utils"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

var books = []models.Book{
	{ID: 1, Title: "Мастер и Маргарита", Author: "Булгаков", Available: true},
	{ID: 2, Title: "Гарри Поттер", Author: "Роулинг", Available: false},
}

func GetBooks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content type", "application/json")
	json.NewEncoder(w).Encode(books)
}

func GetBookByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/books/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	for _, b := range books {
		if b.ID == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(b)
			return
		}
	}
	http.Error(w, "Книга не найдена", http.StatusNotFound)
}

func CreateBook(w http.ResponseWriter, r *http.Request) {
	var newBook models.Book
	if r.Method != http.MethodPost {
		utils.WriteError(w, http.StatusMethodNotAllowed, "Метод не поддерживается")
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&newBook); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Невалидный json")
		return
	}

	newBook.ID = len(books) + 1
	books = append(books, newBook)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newBook)
}

func UpdateBook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		utils.WriteError(w, http.StatusMethodNotAllowed, "Метод не поддерживается")
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/books/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Некорректный ID")
		return
	}

	var updated models.Book
	if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Невалидный JSON")
		return
	}

	for i, b := range books {
		if b.ID == id {
			books[i].Title = updated.Title
			books[i].Available = updated.Available

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(books[i])
			return
		}
	}

	utils.WriteError(w, http.StatusNotFound, "Задача не найдена")
}

func DeleteBook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		utils.WriteError(w, http.StatusMethodNotAllowed, "Метод не поддерживается")
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/books/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Некорректный ID")
		return
	}

	for i, b := range books {
		if b.ID == id {
			books = append(books[:i], books[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	utils.WriteError(w, http.StatusNotFound, "Задача не найдена")

}
