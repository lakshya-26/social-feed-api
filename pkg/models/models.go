package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Profile struct {
	Name           string `bson:"name" json:"name"`
	Bio            string `bson:"bio" json:"bio"`
	AvatarURL      string `bson:"avatar_url" json:"avatar_url"`
	FollowerCount  int    `bson:"follower_count" json:"follower_count"`
	FollowingCount int    `bson:"following_count" json:"following_count"`
}

type User struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Username  string             `bson:"username" json:"username"`
	Email     string             `bson:"email" json:"email"`
	Password  string             `bson:"password" json:"-"`
	Profile   Profile            `bson:"profile" json:"profile"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
}

type Comment struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID    primitive.ObjectID `bson:"user_id" json:"user_id"`
	Username  string             `bson:"username" json:"username"`
	Text      string             `bson:"text" json:"text"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
}

type Post struct {
	ID        primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	UserID    primitive.ObjectID   `bson:"user_id" json:"user_id"`
	Username  string               `bson:"username" json:"username"`
	AvatarURL string               `bson:"avatar_url" json:"avatar_url"`
	Content   string               `bson:"content" json:"content"`
	Likes     int                  `bson:"likes" json:"likes"`
	LikedBy   []primitive.ObjectID `bson:"liked_by" json:"liked_by"`
	Comments  []Comment            `bson:"comments" json:"comments"`
	Tags      []string             `bson:"tags" json:"tags"`
	CreatedAt time.Time            `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time            `bson:"updated_at" json:"updated_at"`
}

type Notification struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	RecipientID    primitive.ObjectID `bson:"recipient_id" json:"recipient_id"`
	Type           string             `bson:"type" json:"type"`
	ActionUserID   primitive.ObjectID `bson:"action_user_id" json:"action_user_id"`
	ActionUserName string             `bson:"action_user_name" json:"action_user_name"`
	PostID         primitive.ObjectID `bson:"post_id" json:"post_id"`
	Content        string             `bson:"content" json:"content"`
	Read           bool               `bson:"read" json:"read"`
	CreatedAt      time.Time          `bson:"created_at" json:"created_at"`
}

// Request structs
type RegisterRequest struct {
	Username string  `json:"username"`
	Email    string  `json:"email"`
	Password string  `json:"password"`
	Profile  Profile `json:"profile"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type CreatePostRequest struct {
	Content string   `json:"content"`
	Tags    []string `json:"tags"`
}

type AddCommentRequest struct {
	Text string `json:"text"`
}

type UpdateProfileRequest struct {
	Name      string `json:"name"`
	Bio       string `json:"bio"`
	AvatarURL string `json:"avatar_url"`
}