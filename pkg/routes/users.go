package routes

import (
	"net/http"

	"github.com/lakshya-26/social-feed-api/pkg/handlers"
	"github.com/lakshya-26/social-feed-api/pkg/middleware"
	"go.mongodb.org/mongo-driver/mongo"
)

func registerUserRoutes(mux *http.ServeMux, db *mongo.Database, jwtSecret string) {
	h := handlers.NewUserHandler(db)
	auth := middleware.Auth(jwtSecret)

	mux.HandleFunc("GET /api/users", h.ListUsers)
	mux.HandleFunc("GET /api/users/search", h.SearchUsers)
	mux.HandleFunc("GET /api/users/{username}", h.GetProfile)
	mux.Handle("PUT /api/users/profile", auth(http.HandlerFunc(h.UpdateProfile)))
	mux.Handle("DELETE /api/users/me", auth(http.HandlerFunc(h.DeleteUser)))
}