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

type UserHandler struct {
	db *mongo.Database
}

func NewUserHandler(db *mongo.Database) *UserHandler {
	return &UserHandler{db: db}
}

func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")

	ctx := context.Background()
	var user models.User

	opts := options.FindOne().SetProjection(bson.M{"password": 0})
	err := h.db.Collection("users").FindOne(ctx, bson.M{"username": username}, opts).Decode(&user)
	if err == mongo.ErrNoDocuments {
		utils.WriteError(w, http.StatusNotFound, "User not found")
		return
	} else if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to fetch user")
		return
	}

	utils.WriteJSON(w, http.StatusOK, user)
}

func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	username, _ := r.Context().Value(middleware.UsernameKey).(string)

	var req models.UpdateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	ctx := context.Background()
	update := bson.M{
		"$set": bson.M{
			"profile.name":       req.Name,
			"profile.bio":        req.Bio,
			"profile.avatar_url": req.AvatarURL,
			"updated_at":         time.Now(),
		},
	}

	result, err := h.db.Collection("users").UpdateOne(ctx, bson.M{"username": username}, update)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to update profile")
		return
	}

	if result.MatchedCount == 0 {
		utils.WriteError(w, http.StatusNotFound, "User not found")
		return
	}

	utils.WriteJSON(w, http.StatusOK, utils.SuccessResponse{Message: "Profile updated"})
}

func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	ctx := context.Background()

	opts := options.Find().
		SetProjection(bson.M{"password": 0}).
		SetSort(bson.D{{Key: "created_at", Value: -1}}).
		SetLimit(20)

	cursor, err := h.db.Collection("users").Find(ctx, bson.M{}, opts)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to fetch users")
		return
	}
	defer cursor.Close(ctx)

	var users []models.User
	if err = cursor.All(ctx, &users); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to decode users")
		return
	}

	if users == nil {
		users = []models.User{}
	}

	utils.WriteJSON(w, http.StatusOK, users)
}

func (h *UserHandler) SearchUsers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		utils.WriteError(w, http.StatusBadRequest, "Query parameter 'q' is required")
		return
	}

	ctx := context.Background()

	filter := bson.M{
		"username": bson.M{"$regex": q, "$options": "i"},
	}

	opts := options.Find().
		SetProjection(bson.M{"password": 0}).
		SetLimit(20)

	cursor, err := h.db.Collection("users").Find(ctx, filter, opts)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to search users")
		return
	}
	defer cursor.Close(ctx)

	var users []models.User
	if err = cursor.All(ctx, &users); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to decode users")
		return
	}

	if users == nil {
		users = []models.User{}
	}

	utils.WriteJSON(w, http.StatusOK, users)
}

func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	userIDStr, _ := r.Context().Value(middleware.UserIDKey).(string)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.WriteError(w, http.StatusUnauthorized, "Invalid user ID")
		return
	}

	ctx := context.Background()
	result, err := h.db.Collection("users").DeleteOne(ctx, bson.M{"_id": userID})
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to delete user")
		return
	}

	if result.DeletedCount == 0 {
		utils.WriteError(w, http.StatusNotFound, "User not found")
		return
	}

	utils.WriteJSON(w, http.StatusOK, utils.SuccessResponse{Message: "User deleted"})
}