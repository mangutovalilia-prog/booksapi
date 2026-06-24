package middleware

import (
    "log"
    "net/http"
)

// RecoveryMiddleware — перехватывает паники и не даёт серверу упасть
func RecoveryMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Перехватываем панику, если она произойдёт
        defer func() {
            if err := recover(); err != nil {
                log.Printf("❌ Паника: %v", err)
                http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
            }
        }()

        // Передаём запрос дальше
        next.ServeHTTP(w, r)
    })
}