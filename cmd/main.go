package main

import (
	"log"
	"os"

	"github.com/danilov-go/go-morse-web-service/internal/server"
)

func main() {
	logger := log.New(os.Stdout, " ", log.Ltime|log.Ldate)
	serv := server.New(logger)
	err := serv.Server.ListenAndServe()
	if err != nil {
		logger.Fatalf("Ошибка сервера: %v", err)
	}
}
