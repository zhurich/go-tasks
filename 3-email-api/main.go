package main

import (
	"email-api/configs"
	"email-api/internal/verify"
	"log"
	"net/http"
)

func main() {
	conf, err := configs.Load()

	if err != nil {
		log.Fatal(err)
	}

	router := http.NewServeMux()
	storage := verify.NewStorage("verify.json")
	verify.NewHandler(router, conf, storage)

	log.Println("Сервер слушает порт 8081")
	log.Fatal(http.ListenAndServe(":8081", router))
}
