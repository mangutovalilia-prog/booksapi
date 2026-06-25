// internal/handler/search.go
package handlers

import (
	"encoding/json"
	"net/http"
)

func (h *Handler) SearchBooks(w http.ResponseWriter, r *http.Request) {
	author := r.URL.Query().Get("author")
	books, err := h.service.FindByAuthor(author)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(books)
}
