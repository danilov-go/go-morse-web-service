package server

import (
	"log"
	"net/http"
	"time"

	"github.com/danilov-go/go-morse-web-service/internal/handlers"
)

type Server struct {
	Logger *log.Logger
	Server *http.Server
}

// New — конструктор, который инициализирует роутер, прописывает эндпоинты и настраивает критические параметры безопасности (таймауты)
func New(logger *log.Logger) *Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handlers.OpenHandler)
	mux.HandleFunc("/upload", handlers.ParsHandler)
	server := &http.Server{
		Addr:         "localhost:8080",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  time.Duration(5 * time.Second),
		WriteTimeout: time.Duration(10 * time.Second),
		IdleTimeout:  time.Duration(15 * time.Second),
	}
	return &Server{
		Logger: logger,
		Server: server,
	}
}
