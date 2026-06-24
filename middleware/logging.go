package middleware

import (
    "log"
    "net/http"
    "time"
)

// LoggingMiddleware — логирует все запросы
func LoggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()

        // Передаём запрос дальше по цепочке
        next.ServeHTTP(w, r)

        // После завершения обработки логируем результат
        log.Printf("%s %s — %v", r.Method, r.URL.Path, time.Since(start))
    })
}