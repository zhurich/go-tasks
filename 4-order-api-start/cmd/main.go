package main

import (
	"log"
	"net/http"
	"order-api/configs"
	"order-api/internal/product"
	"order-api/pkg/db"
)

func main() {
	conf, err := configs.Load()
	if err != nil {
		log.Fatal(err)
	}
	conn, err := db.New(conf.DSN)
	if err != nil {
		log.Fatal(err)
	}

	router := http.NewServeMux()
	product.NewHandler(router, conn)

	log.Println("сервер слушает порт 8081")
	log.Fatal(http.ListenAndServe(":8081", router))
}
