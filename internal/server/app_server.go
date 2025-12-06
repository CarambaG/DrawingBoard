package server

import (
	"DrawingBoard/internal/config"
	"log"
	"net/http"
)

type Handler interface {
	ServeHTTP(http.ResponseWriter, *http.Request)
}

type AppServer struct {
	HTTPServer *http.Server
}

func NewAppServer(cfg *config.Config, handler Handler) *AppServer {
	return &AppServer{
		HTTPServer: &http.Server{
			Addr:    cfg.HTTPServer.HTTPHost + ":" + cfg.HTTPServer.HTTPPort,
			Handler: handler,
		},
	}
}

func (s *AppServer) Run() {
	go func() {
		log.Printf("App link: http://%s\n", s.HTTPServer.Addr)

		if err := s.HTTPServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("App server error: %s\n", err)
		}
	}()
}
