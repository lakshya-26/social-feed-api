package routes

import (
	"net/http"

	"github.com/lakshya-26/social-feed-api/pkg/handlers"
	"go.mongodb.org/mongo-driver/mongo"
)

func registerAuthRoutes(mux *http.ServeMux, db *mongo.Database, jwtSecret string) {
	h := handlers.NewAuthHandler(db, jwtSecret)

	mux.HandleFunc("POST /api/auth/register", h.Register)
	mux.HandleFunc("POST /api/auth/login", h.Login)
}