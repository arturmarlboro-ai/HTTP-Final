package main

import (
	"HTTP-Final/internal/server"
	"log"
	"os"
)

func main() {
	logger := log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime)

	srv := server.NewServer(logger)

	logger.Println("Сервер запущен на :8080")
	if err := srv.HttpServer.ListenAndServe(); err != nil {
		logger.Fatal(err)
	}
}
