package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	storage := NewStorage("data")
	handler := NewMux(storage, "frontend", "assets")

	addr := ":" + port
	log.Printf("Сервер XmasShop запущен: http://localhost:%s", port)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("ошибка запуска сервера: %v", err)
	}
}
