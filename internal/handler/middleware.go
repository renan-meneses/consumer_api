package handler

import (
    "log"
    "net/http"
    "time"
)

func WithLogging(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        next.ServeHTTP(w, r)
        log.Printf("method=%s path=%s duration=%s", r.Method, r.URL.Path, time.Since(start))
    })
}

func WithRecovery(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        defer func() {
            if recovered := recover(); recovered != nil {
                log.Printf("panic recovered: %v", recovered)
                writeError(w, http.StatusInternalServerError, "erro interno inesperado")
            }
        }()

        next.ServeHTTP(w, r)
    })
}
