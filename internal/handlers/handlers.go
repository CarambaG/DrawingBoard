package handlers

import (
	"encoding/json"
	"net/http"
)

type DrawingService interface {
	HealthHandler(w http.ResponseWriter, r *http.Request)
	DrawingBoardHandler(w http.ResponseWriter, r *http.Request)
}

type Handlers struct {
	drawingService DrawingService
}

func NewHandlers() *Handlers {
	return &Handlers{}
}

func (h *Handlers) HeatlhHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	response := struct {
		Status string `json:"status"`
	}{
		Status: "OK",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *Handlers) DrawingBoardHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	http.ServeFile(w, r, "./internal/web/drawingBoard/index.html")
}
