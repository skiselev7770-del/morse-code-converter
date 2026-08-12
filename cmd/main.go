package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {

	logger := log.New(os.Stderr, "SERVER: ", log.LstdFlags)

	srv := server.NewServer(logger)

	if err := srv.ListenAndServe(); err != nil {
		logger.Fatalf("ошибка запуска сервера: %v", err)
	}
}
