package main

import (
	"log"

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
	if err := conn.AutoMigrate(&product.Product{}); err != nil {
		log.Fatal(err)
	}

	log.Println("миграции применены")
}
