package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	Logger *log.Logger
	HTTP   *http.Server
}

// New создает http-роутер, регистрирует хендлеры и настраивает http.Server.
func New(l *log.Logger) *Server {
	mux := http.NewServeMux()

	h := handlers.New(l)
	mux.HandleFunc("/", h.Index)        // GET /
	mux.HandleFunc("/upload", h.Upload) // POST /upload

	httpSrv := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     l,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	return &Server{
		Logger: l,
		HTTP:   httpSrv,
	}
}

// Start запускает HTTP-сервер.
func (s *Server) Start() error {
	s.Logger.Printf("HTTP server starting on %s", s.HTTP.Addr)
	return s.HTTP.ListenAndServe()
}
