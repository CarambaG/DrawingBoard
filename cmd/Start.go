package main

import (
	"DrawingBoard/internal/config"
	"DrawingBoard/internal/handlers"
	"DrawingBoard/internal/server"
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func QuickStart() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Printf("Error loading config: %v", err)
	}

	handler := handlers.NewHandlers()
	mux := server.SetupRoutes(handler)

	appServer := server.NewAppServer(cfg, mux)
	appServer.Run()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := appServer.HTTPServer.Shutdown(ctx); err != nil {
		log.Printf("Error shutting down http server: %v", err)
	}
	return
}
