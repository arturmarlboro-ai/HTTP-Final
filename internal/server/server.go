package server

import (
	"HTTP-Final/internal/handlers"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

// 1. Структура сервера
type Server struct {
	Logger     *log.Logger
	HttpServer *http.Server
}

// 2. Функция-конструктор
func NewServer(logger *log.Logger) *Server {
	// создаём роутер
	rout := chi.NewRouter()

	// создаём экземпляр сервера
	server := &Server{
		Logger: logger,
		// настраиваем http.Server
		HttpServer: &http.Server{
			Addr:         ":8080",
			Handler:      rout,
			ErrorLog:     logger,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  15 * time.Second,
		},
	}

	// регистрируем хендлеры
	rout.Get("/", handlers.HandleMain)
	rout.Post("/upload", handlers.UploadHandler)

	// возвращаем ссылку на сервер
	return server
}

// func (s *Server) Start() error {
// 	return s.HttpServer.ListenAndServe()
// }
