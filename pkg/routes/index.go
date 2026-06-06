package routes

import (
	"net/http"

	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterAll(mux *http.ServeMux, db *mongo.Database, jwtSecret string) {
	registerAuthRoutes(mux, db, jwtSecret)
	registerUserRoutes(mux, db, jwtSecret)
	registerPostRoutes(mux, db, jwtSecret)
	registerNotificationRoutes(mux, db, jwtSecret)
}