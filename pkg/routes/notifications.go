package routes

import (
	"net/http"

	"github.com/lakshya-26/social-feed-api/pkg/handlers"
	"github.com/lakshya-26/social-feed-api/pkg/middleware"
	"go.mongodb.org/mongo-driver/mongo"
)

func registerNotificationRoutes(mux *http.ServeMux, db *mongo.Database, jwtSecret string) {
	h := handlers.NewNotificationHandler(db)
	auth := middleware.Auth(jwtSecret)

	mux.Handle("GET /api/notifications", auth(http.HandlerFunc(h.GetNotifications)))
	mux.Handle("GET /api/notifications/unread", auth(http.HandlerFunc(h.GetUnreadCount)))
	mux.Handle("PUT /api/notifications/{id}/read", auth(http.HandlerFunc(h.MarkAsRead)))
	mux.Handle("PUT /api/notifications/read-all", auth(http.HandlerFunc(h.MarkAllAsRead)))
}