package server

import (
	"DrawingBoard/internal/handlers"
	"net/http"
)

func SetupRoutes(h *handlers.Handlers) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", h.HeatlhHandler)

	return mux
}
