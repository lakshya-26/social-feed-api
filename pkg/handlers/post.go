package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/lakshya-26/social-feed-api/pkg/middleware"
	"github.com/lakshya-26/social-feed-api/pkg/models"
	"github.com/lakshya-26/social-feed-api/pkg/utils"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type PostHandler struct {
	db *mongo.Database
}

func NewPostHandler(db *mongo.Database) *PostHandler {
	return &PostHandler{db: db}
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	userIDStr, _ := r.Context().Value(middleware.UserIDKey).(string)
	username, _ := r.Context().Value(middleware.UsernameKey).(string)

	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.WriteError(w, http.StatusUnauthorized, "Invalid user ID")
		return
	}

	var req models.CreatePostRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Content == "" {
		utils.WriteError(w, http.StatusBadRequest, "Content is required")
		return
	}

	if req.Tags == nil {
		req.Tags = []string{}
	}

	post := models.Post{
		ID:        primitive.NewObjectID(),
		UserID:    userID,
		Username:  username,
		Content:   req.Content,
		Likes:     0,
		LikedBy:   []primitive.ObjectID{},
		Comments:  []models.Comment{},
		Tags:      req.Tags,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	ctx := context.Background()
	_, err = h.db.Collection("posts").InsertOne(ctx, post)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to create post")
		return
	}

	utils.WriteJSON(w, http.StatusCreated, post)
}

func (h *PostHandler) GetFeed(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	opts := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}}).
		SetLimit(20)

	cursor, err := h.db.Collection("posts").Find(ctx, bson.M{}, opts)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to fetch feed")
		return
	}
	defer cursor.Close(ctx)

	var posts []models.Post
	if err = cursor.All(ctx, &posts); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to decode posts")
		return
	}

	if posts == nil {
		posts = []models.Post{}
	}

	utils.WriteJSON(w, http.StatusOK, posts)
}

func (h *PostHandler) GetUserPosts(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")

	ctx := context.Background()

	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := h.db.Collection("posts").Find(ctx, bson.M{"username": username}, opts)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to fetch posts")
		return
	}
	defer cursor.Close(ctx)

	var posts []models.Post
	if err = cursor.All(ctx, &posts); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to decode posts")
		return
	}

	if posts == nil {
		posts = []models.Post{}
	}

	utils.WriteJSON(w, http.StatusOK, posts)
}

func (h *PostHandler) GetPost(w http.ResponseWriter, r *http.Request) {
	postIDStr := r.PathValue("id")
	postID, err := primitive.ObjectIDFromHex(postIDStr)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid post ID")
		return
	}

	ctx := context.Background()
	var post models.Post
	err = h.db.Collection("posts").FindOne(ctx, bson.M{"_id": postID}).Decode(&post)
	if err == mongo.ErrNoDocuments {
		utils.WriteError(w, http.StatusNotFound, "Post not found")
		return
	} else if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to fetch post")
		return
	}

	utils.WriteJSON(w, http.StatusOK, post)
}

func (h *PostHandler) AddComment(w http.ResponseWriter, r *http.Request) {
	userIDStr, _ := r.Context().Value(middleware.UserIDKey).(string)
	username, _ := r.Context().Value(middleware.UsernameKey).(string)

	postIDStr := r.PathValue("id")
	postID, err := primitive.ObjectIDFromHex(postIDStr)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid post ID")
		return
	}

	userID, _ := primitive.ObjectIDFromHex(userIDStr)

	var req models.AddCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Text == "" {
		utils.WriteError(w, http.StatusBadRequest, "Comment text is required")
		return
	}

	comment := models.Comment{
		ID:        primitive.NewObjectID(),
		UserID:    userID,
		Username:  username,
		Text:      req.Text,
		CreatedAt: time.Now(),
	}

	ctx := context.Background()
	update := bson.M{
		"$push": bson.M{"comments": comment},
		"$set":  bson.M{"updated_at": time.Now()},
	}

	result, err := h.db.Collection("posts").UpdateOne(ctx, bson.M{"_id": postID}, update)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to add comment")
		return
	}

	if result.MatchedCount == 0 {
		utils.WriteError(w, http.StatusNotFound, "Post not found")
		return
	}

	utils.WriteJSON(w, http.StatusCreated, comment)
}

func (h *PostHandler) LikePost(w http.ResponseWriter, r *http.Request) {
	userIDStr, _ := r.Context().Value(middleware.UserIDKey).(string)
	userID, _ := primitive.ObjectIDFromHex(userIDStr)

	postIDStr := r.PathValue("id")
	postID, err := primitive.ObjectIDFromHex(postIDStr)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid post ID")
		return
	}

	ctx := context.Background()

	var post models.Post
	err = h.db.Collection("posts").FindOne(ctx, bson.M{"_id": postID}).Decode(&post)
	if err == mongo.ErrNoDocuments {
		utils.WriteError(w, http.StatusNotFound, "Post not found")
		return
	}

	for _, id := range post.LikedBy {
		if id == userID {
			utils.WriteError(w, http.StatusConflict, "Already liked this post")
			return
		}
	}

	update := bson.M{
		"$inc":  bson.M{"likes": 1},
		"$push": bson.M{"liked_by": userID},
		"$set":  bson.M{"updated_at": time.Now()},
	}

	h.db.Collection("posts").UpdateOne(ctx, bson.M{"_id": postID}, update)
	utils.WriteJSON(w, http.StatusOK, utils.SuccessResponse{Message: "Post liked"})
}

func (h *PostHandler) UnlikePost(w http.ResponseWriter, r *http.Request) {
	userIDStr, _ := r.Context().Value(middleware.UserIDKey).(string)
	userID, _ := primitive.ObjectIDFromHex(userIDStr)

	postIDStr := r.PathValue("id")
	postID, _ := primitive.ObjectIDFromHex(postIDStr)

	ctx := context.Background()
	update := bson.M{
		"$inc":  bson.M{"likes": -1},
		"$pull": bson.M{"liked_by": userID},
		"$set":  bson.M{"updated_at": time.Now()},
	}

	result, err := h.db.Collection("posts").UpdateOne(ctx, bson.M{"_id": postID}, update)
	if err != nil || result.MatchedCount == 0 {
		utils.WriteError(w, http.StatusNotFound, "Post not found")
		return
	}

	utils.WriteJSON(w, http.StatusOK, utils.SuccessResponse{Message: "Post unliked"})
}

func (h *PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	userIDStr, _ := r.Context().Value(middleware.UserIDKey).(string)
	userID, _ := primitive.ObjectIDFromHex(userIDStr)

	postIDStr := r.PathValue("id")
	postID, _ := primitive.ObjectIDFromHex(postIDStr)

	ctx := context.Background()
	result, err := h.db.Collection("posts").DeleteOne(ctx, bson.M{"_id": postID, "user_id": userID})
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to delete post")
		return
	}

	if result.DeletedCount == 0 {
		utils.WriteError(w, http.StatusNotFound, "Post not found or unauthorized")
		return
	}

	utils.WriteJSON(w, http.StatusOK, utils.SuccessResponse{Message: "Post deleted"})
}

func (h *PostHandler) SearchPosts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		utils.WriteError(w, http.StatusBadRequest, "Query parameter 'q' is required")
		return
	}

	ctx := context.Background()

	cursor, err := h.db.Collection("posts").Find(ctx,
		bson.M{"$text": bson.M{"$search": q}},
		options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}),
	)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to search posts")
		return
	}
	defer cursor.Close(ctx)

	var posts []models.Post
	if err = cursor.All(ctx, &posts); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to decode posts")
		return
	}

	if posts == nil {
		posts = []models.Post{}
	}

	utils.WriteJSON(w, http.StatusOK, posts)
}

func (h *PostHandler) SearchByTag(w http.ResponseWriter, r *http.Request) {
	tag := r.URL.Query().Get("tag")
	if tag == "" {
		utils.WriteError(w, http.StatusBadRequest, "Query parameter 'tag' is required")
		return
	}

	ctx := context.Background()

	cursor, err := h.db.Collection("posts").Find(ctx,
		bson.M{"tags": bson.M{"$in": []string{tag}}},
		options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}),
	)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to search by tag")
		return
	}
	defer cursor.Close(ctx)

	var posts []models.Post
	if err = cursor.All(ctx, &posts); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to decode posts")
		return
	}

	if posts == nil {
		posts = []models.Post{}
	}

	utils.WriteJSON(w, http.StatusOK, posts)
}

func (h *PostHandler) GetPopularPosts(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	pipeline := mongo.Pipeline{
		bson.D{{Key: "$sort", Value: bson.D{{Key: "likes", Value: -1}}}},
		bson.D{{Key: "$limit", Value: 10}},
	}

	cursor, err := h.db.Collection("posts").Aggregate(ctx, pipeline)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to fetch popular posts")
		return
	}
	defer cursor.Close(ctx)

	var posts []models.Post
	if err = cursor.All(ctx, &posts); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to decode posts")
		return
	}

	if posts == nil {
		posts = []models.Post{}
	}

	utils.WriteJSON(w, http.StatusOK, posts)
}