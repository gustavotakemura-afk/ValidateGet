package main

import (
	"Projetos-Base/handlers"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/health", handlers.Health)
	http.HandleFunc("/user", handlers.GetUser)

	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Could not start server: %s\n", err.Error())
	}
}
