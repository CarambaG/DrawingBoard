package server

import (
	"DrawingBoard/internal/config"
	"log"
	"net/http"
)

type AppServer struct {
	HTTPServer *http.Server
}

func NewAppServer(cfg *config.Config, handler http.Handler) *AppServer {
	return &AppServer{
		HTTPServer: &http.Server{
			Addr:    cfg.HTTPServer.HTTPHost + ":" + cfg.HTTPServer.HTTPPort,
			Handler: handler,
		},
	}
}

func (s *AppServer) Start() error {
	log.Printf("App link: http://%s\n", s.HTTPServer.Addr)
	return s.HTTPServer.ListenAndServe()
}
