package main

import (
	"log"
	"net/http"

	"coresample/internal/httpapi"
	"coresample/internal/service"
	"coresample/internal/store"
)

func main() {
	memStore := store.NewMemoryStore()
	svc := service.NewService(memStore)
	router := httpapi.NewRouter(svc)

	log.Println("server starting on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal(err)
	}
}
