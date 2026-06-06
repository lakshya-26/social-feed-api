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

type NotificationHandler struct {
	db *mongo.Database
}

func NewNotificationHandler(db *mongo.Database) *NotificationHandler {
	return &NotificationHandler{db: db}
}

func (h *NotificationHandler) GetNotifications(w http.ResponseWriter, r *http.Request) {
	userIDStr, _ := r.Context().Value(middleware.UserIDKey).(string)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.WriteError(w, http.StatusUnauthorized, "Invalid user ID")
		return
	}

	ctx := context.Background()
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := h.db.Collection("notifications").Find(ctx,
		bson.M{"recipient_id": userID}, opts)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to fetch notifications")
		return
	}
	defer cursor.Close(ctx)

	var notifications []models.Notification
	if err = cursor.All(ctx, &notifications); err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to decode notifications")
		return
	}

	if notifications == nil {
		notifications = []models.Notification{}
	}

	utils.WriteJSON(w, http.StatusOK, notifications)
}

func (h *NotificationHandler) GetUnreadCount(w http.ResponseWriter, r *http.Request) {
	userIDStr, _ := r.Context().Value(middleware.UserIDKey).(string)
	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		utils.WriteError(w, http.StatusUnauthorized, "Invalid user ID")
		return
	}

	ctx := context.Background()
	count, err := h.db.Collection("notifications").CountDocuments(ctx,
		bson.M{"recipient_id": userID, "read": false})
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to count notifications")
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]int64{"unread_count": count})
}

func (h *NotificationHandler) MarkAsRead(w http.ResponseWriter, r *http.Request) {
	notifIDStr := r.PathValue("id")
	notifID, err := primitive.ObjectIDFromHex(notifIDStr)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid notification ID")
		return
	}

	ctx := context.Background()
	result, err := h.db.Collection("notifications").UpdateOne(ctx,
		bson.M{"_id": notifID},
		bson.M{"$set": bson.M{"read": true}},
	)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to update notification")
		return
	}

	if result.MatchedCount == 0 {
		utils.WriteError(w, http.StatusNotFound, "Notification not found")
		return
	}

	utils.WriteJSON(w, http.StatusOK, utils.SuccessResponse{Message: "Notification marked as read"})
}

func (h *NotificationHandler) MarkAllAsRead(w http.ResponseWriter, r *http.Request) {
	userIDStr, _ := r.Context().Value(middleware.UserIDKey).(string)
	userID, _ := primitive.ObjectIDFromHex(userIDStr)

	ctx := context.Background()
	result, err := h.db.Collection("notifications").UpdateMany(ctx,
		bson.M{"recipient_id": userID, "read": false},
		bson.M{"$set": bson.M{"read": true}},
	)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to update notifications")
		return
	}

	utils.WriteJSON(w, http.StatusOK, map[string]int64{"marked_read": result.ModifiedCount})
}

func (h *NotificationHandler) CreateNotification(db *mongo.Database, recipientID primitive.ObjectID, notifType string, actionUserID primitive.ObjectID, actionUsername string, postID primitive.ObjectID, content string) error {
	notif := models.Notification{
		ID:             primitive.NewObjectID(),
		RecipientID:    recipientID,
		Type:           notifType,
		ActionUserID:   actionUserID,
		ActionUserName: actionUsername,
		PostID:         postID,
		Content:        content,
		Read:           false,
		CreatedAt:      time.Now(),
	}

	_, err := db.Collection("notifications").InsertOne(context.Background(), notif)
	return err
}

func (h *NotificationHandler) HandleCreateNotification(w http.ResponseWriter, r *http.Request) {
	var notif models.Notification
	if err := json.NewDecoder(r.Body).Decode(&notif); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	notif.ID = primitive.NewObjectID()
	notif.Read = false
	notif.CreatedAt = time.Now()

	ctx := context.Background()
	_, err := h.db.Collection("notifications").InsertOne(ctx, notif)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to create notification")
		return
	}

	utils.WriteJSON(w, http.StatusCreated, notif)
}