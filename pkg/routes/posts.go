package routes

import (
	"net/http"

	"github.com/lakshya-26/social-feed-api/pkg/handlers"
	"github.com/lakshya-26/social-feed-api/pkg/middleware"
	"go.mongodb.org/mongo-driver/mongo"
)

func registerPostRoutes(mux *http.ServeMux, db *mongo.Database, jwtSecret string) {
	h := handlers.NewPostHandler(db)
	auth := middleware.Auth(jwtSecret)

	mux.HandleFunc("GET /api/feed", h.GetFeed)
	mux.HandleFunc("GET /api/posts/popular", h.GetPopularPosts)
	mux.HandleFunc("GET /api/posts/search", h.SearchPosts)
	mux.HandleFunc("GET /api/posts/tag", h.SearchByTag)
	mux.HandleFunc("GET /api/users/{username}/posts", h.GetUserPosts)
	mux.HandleFunc("GET /api/posts/{id}", h.GetPost)
	mux.Handle("POST /api/posts", auth(http.HandlerFunc(h.CreatePost)))
	mux.Handle("POST /api/posts/{id}/comments", auth(http.HandlerFunc(h.AddComment)))
	mux.Handle("POST /api/posts/{id}/like", auth(http.HandlerFunc(h.LikePost)))
	mux.Handle("DELETE /api/posts/{id}/like", auth(http.HandlerFunc(h.UnlikePost)))
	mux.Handle("DELETE /api/posts/{id}", auth(http.HandlerFunc(h.DeletePost)))
}