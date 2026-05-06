package main

import (
	"log"

	"first-brick/internal/config"
	"first-brick/internal/db"
	apphttp "first-brick/internal/http"
)

func main() {
	cfg := config.Load()

	database := db.Connect(cfg.DatabaseURL)
	defer database.Close()

	server := apphttp.NewServer(cfg, database)

	log.Println("Server running on http://127.0.0.1:" + cfg.AppPort)

	if err := server.App.Listen(":" + cfg.AppPort); err != nil {
		log.Fatal(err)
	}
}
