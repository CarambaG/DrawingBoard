package server

import (
	"DrawingBoard/internal/handlers"
	"net/http"
)

func SetupRoutes(h *handlers.Handlers, hub *Hub) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", h.HeatlhHandler)
	mux.HandleFunc("GET /", h.DrawingBoardHandler)
	mux.HandleFunc("GET /ws", func(w http.ResponseWriter, r *http.Request) {
		serveWS(hub, w, r)
	})
	return mux
}
