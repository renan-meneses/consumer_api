package main

import (
    "log"
    "net/http"
    "time"

    "github.com/renanmeneses/brasil-consulta-api/internal/config"
    apphttp "github.com/renanmeneses/brasil-consulta-api/internal/httpclient"
    "github.com/renanmeneses/brasil-consulta-api/internal/handler"
    "github.com/renanmeneses/brasil-consulta-api/internal/service"
)

func main() {
    cfg := config.Load()

    httpClient := &http.Client{
        Timeout: 15 * time.Second,
    }

    brasilAPIClient := apphttp.NewBrasilAPIClient(httpClient, cfg.BrasilAPIBaseURL)
    consultaService := service.NewConsultaService(brasilAPIClient)
    apiHandler := handler.NewHandler(consultaService)

    mux := http.NewServeMux()
    apiHandler.RegisterRoutes(mux)

    server := &http.Server{
        Addr:              ":" + cfg.Port,
        Handler:           handler.WithLogging(handler.WithRecovery(mux)),
        ReadHeaderTimeout: 10 * time.Second,
        ReadTimeout:       15 * time.Second,
        WriteTimeout:      15 * time.Second,
        IdleTimeout:       60 * time.Second,
    }

    log.Printf("server started on port %s", cfg.Port)

    if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        log.Fatalf("server failed: %v", err)
    }
}
