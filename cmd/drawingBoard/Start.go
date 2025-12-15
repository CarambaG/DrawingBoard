package main

import (
	"DrawingBoard/internal/config"
	"DrawingBoard/internal/handlers"
	"DrawingBoard/internal/server"
	"context"
	"log"
	"net/http"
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

	hub := server.NewHub()
	go hub.Run()

	handler := handlers.NewHandlers()
	mux := server.SetupRoutes(handler, hub)

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./web/static"))))

	appServer := server.NewAppServer(cfg, mux)
	if err = appServer.Start(); err != nil {
		log.Printf("Error starting server: %v", err)
	}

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
