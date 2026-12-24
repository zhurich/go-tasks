package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
)

// Сделать API с одним обработчиком,
// который при запросе возвращает случайное число от 1 до 6.

func rollHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")

	fmt.Fprintf(w, "%d\n", rand.Intn(6)+1)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/roll", rollHandler)
	err := http.ListenAndServe(":8080", mux)

	if err != nil {
		log.Fatal(err)
	}
}
