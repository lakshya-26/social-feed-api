package main

import (
	"log"
	"net/http"

	"github.com/lakshya-26/social-feed-api/config"
	"github.com/lakshya-26/social-feed-api/pkg/database"
	"github.com/lakshya-26/social-feed-api/pkg/routes"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	db, err := database.NewMongoDB(cfg.MongoURI)
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer db.Close()

	mux := http.NewServeMux()
	routes.RegisterAll(mux, db.GetDB(), cfg.JWTSecret)

	log.Printf("Server started on port %s", cfg.ServerPort)
	log.Fatal(http.ListenAndServe(":"+cfg.ServerPort, mux))
}