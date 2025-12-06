package handlers

import (
	"encoding/json"
	"net/http"
)

type DrawingService interface {
	//CreateDrawing(ctx context.Context, name string) (string, error)
	//GetDrawing(ctx context.Context, id string) (interface{}, error)
	//UpdateDrawing(ctx context.Context, id string, data interface{}) error
	HealthHandler(w http.ResponseWriter, r *http.Request)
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
