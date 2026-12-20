package main

import (
	"log"
	"net/http"

	"cloudphoto-service/internal/api"
	"cloudphoto-service/internal/config"
	"cloudphoto-service/internal/storage"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	log.Println("слушаю порт", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, api.New(storage.New(cfg), cfg)))
}
