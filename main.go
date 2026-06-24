package main

import (
	"booksapi/handlers"
	"booksapi/middleware"
	"fmt"
	"net/http"
)

func main() {

	mux := http.NewServeMux() // создаём маршрутизатор

	mux.HandleFunc("/slow", handlers.HandleSlowBook) // 🔹 новый маршрут

	mux.HandleFunc("/books", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.GetBooks(w, r)
		case http.MethodPost:
			handlers.CreateBook(w, r)
		default:
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/books/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.GetBookByID(w, r)
		case http.MethodPut:
			handlers.UpdateBook(w, r)
		case http.MethodDelete:
			handlers.DeleteBook(w, r)
		default:
			http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		}
	})

	var handler http.Handler = mux

	handler = middleware.LoggingMiddleware(handler)
	handler = middleware.RecoveryMiddleware(handler)

	fmt.Println("Books API запущен на http://localhost:8080")
	http.ListenAndServe(":8080", handler)
}
