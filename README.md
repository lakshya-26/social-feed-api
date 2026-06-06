# Social Feed REST API

A production-structured REST API built with **Go + MongoDB** featuring JWT authentication, bcrypt password hashing, embedded documents, and MongoDB aggregation pipeline.

## Tech Stack

- **Go** — Backend language
- **MongoDB** — Document database
- **net/http** — Standard library HTTP router (Go 1.22+)
- **golang-jwt/jwt** — JWT authentication
- **bcrypt** — Password hashing
- **godotenv** — Environment variable loading
- **mongo-driver** — Official MongoDB Go driver

## Project Structure

```
social-feed-api/
├── cmd/
│   └── main.go                  # Entry point
├── config/
│   └── config.go                # Config loader from .env
├── pkg/
│   ├── database/
│   │   └── db.go                # MongoDB connection + indexes
│   ├── handlers/
│   │   ├── auth.go              # Register + Login
│   │   ├── user.go              # User profile endpoints
│   │   ├── post.go              # Post CRUD + likes + comments
│   │   └── notification.go      # Notification endpoints
│   ├── middleware/
│   │   └── auth.go              # JWT middleware
│   ├── models/
│   │   └── models.go            # Structs + request types
│   ├── routes/
│   │   ├── index.go             # RegisterAll entry point
│   │   ├── auth.go              # Auth routes
│   │   ├── users.go             # User routes
│   │   ├── posts.go             # Post routes
│   │   └── notifications.go     # Notification routes
│   └── utils/
│       └── errors.go            # JSON response helpers
├── .env.example
├── .gitignore
├── go.mod
└── go.sum
```

## MongoDB Collections

**users**
```json
{
  "_id": "ObjectId",
  "username": "john_doe",
  "email": "john@example.com",
  "password": "bcrypt_hash",
  "profile": {
    "name": "John Doe",
    "bio": "Backend Engineer",
    "avatar_url": "",
    "follower_count": 0,
    "following_count": 0
  },
  "created_at": "ISODate",
  "updated_at": "ISODate"
}
```

**posts** (comments embedded inside post document)
```json
{
  "_id": "ObjectId",
  "user_id": "ObjectId",
  "username": "john_doe",
  "content": "Just built an API!",
  "likes": 5,
  "liked_by": ["ObjectId", "..."],
  "comments": [
    {
      "_id": "ObjectId",
      "user_id": "ObjectId",
      "username": "jane_doe",
      "text": "Nice!",
      "created_at": "ISODate"
    }
  ],
  "tags": ["golang", "mongodb"],
  "created_at": "ISODate",
  "updated_at": "ISODate"
}
```

**notifications**
```json
{
  "_id": "ObjectId",
  "recipient_id": "ObjectId",
  "type": "like",
  "action_user_id": "ObjectId",
  "action_user_name": "jane_doe",
  "post_id": "ObjectId",
  "content": "jane_doe liked your post",
  "read": false,
  "created_at": "ISODate"
}
```

## Setup

### Prerequisites

- Go 1.22+
- Docker

### 1. Clone the repo

```bash
git clone https://github.com/lakshya-26/social-feed-api.git
cd social-feed-api
```

### 2. Start MongoDB

```bash
docker run --name social-feed-db \
  -e MONGO_INITDB_ROOT_USERNAME=admin \
  -e MONGO_INITDB_ROOT_PASSWORD=yourpassword \
  -p 27017:27017 -d mongo
```

Or use your existing MongoDB container.

### 3. Configure environment

```bash
cp .env.example .env
```

Edit `.env`:

```
MONGODB_URI=mongodb://admin:yourpassword@localhost:27017/socialfeed?authSource=admin
SERVER_PORT=3001
JWT_SECRET=your-super-secret-key
```

### 4. Run the server

```bash
go run cmd/main.go
```

Server starts on `http://localhost:3001`

## API Reference

Routes marked with 🔒 require `Authorization: Bearer <token>` header.

### Auth

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/auth/register` | Register new user |
| POST | `/api/auth/login` | Login, returns JWT |

**Register:**
```bash
curl -X POST http://localhost:3001/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"john_doe","email":"john@example.com","password":"secret123","profile":{"name":"John Doe","bio":"Developer"}}'
```

**Login:**
```bash
curl -X POST http://localhost:3001/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"secret123"}'
```

### Users

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| GET | `/api/users` | | List all users |
| GET | `/api/users/search?q=` | | Search users by username |
| GET | `/api/users/{username}` | | Get user profile |
| PUT | `/api/users/profile` | 🔒 | Update own profile |
| DELETE | `/api/users/me` | 🔒 | Delete own account |

### Posts

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| GET | `/api/feed` | | Get all posts (newest first) |
| GET | `/api/posts/popular` | | Get top 10 posts by likes |
| GET | `/api/posts/search?q=` | | Full-text search posts |
| GET | `/api/posts/tag?tag=` | | Search posts by tag |
| GET | `/api/users/{username}/posts` | | Get user's posts |
| GET | `/api/posts/{id}` | | Get single post |
| POST | `/api/posts` | 🔒 | Create post |
| POST | `/api/posts/{id}/comments` | 🔒 | Add comment (embedded) |
| POST | `/api/posts/{id}/like` | 🔒 | Like post |
| DELETE | `/api/posts/{id}/like` | 🔒 | Unlike post |
| DELETE | `/api/posts/{id}` | 🔒 | Delete own post |

**Create post:**
```bash
curl -X POST http://localhost:3001/api/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"content":"Hello world!","tags":["golang","mongodb"]}'
```

**Add comment:**
```bash
curl -X POST http://localhost:3001/api/posts/<post_id>/comments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"text":"Great post!"}'
```

### Notifications

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| GET | `/api/notifications` | 🔒 | Get all notifications |
| GET | `/api/notifications/unread` | 🔒 | Get unread count |
| PUT | `/api/notifications/{id}/read` | 🔒 | Mark one as read |
| PUT | `/api/notifications/read-all` | 🔒 | Mark all as read |

## Key Implementation Notes

- **Embedded documents** — comments live inside the post document, no JOIN needed
- **Atomic operators** — `$inc` for like counts, `$push`/`$pull` for arrays, no race conditions
- **Duplicate detection** — like endpoint checks `liked_by` array before incrementing
- **`mongo.IsDuplicateKeyError`** — unique index violations on username/email return `409 Conflict`
- **Projection** — `password` field excluded at the DB query level, never sent over the wire
- **Text index** — created on `content` field at startup, enables `$text` full-text search
- **`net/http` routing** — uses Go 1.22+ built-in method + path parameter routing, no external router needed

## PostgreSQL vs MongoDB — What This Project Demonstrates

| | PostgreSQL (task-manager) | MongoDB (social-feed-api) |
|---|---|---|
| Comments | Separate table + JOIN | Embedded in post document |
| Likes count | UPDATE + integer column | `$inc` atomic operator |
| Tags | Junction table | Native array field |
| Search | `ILIKE` | `$text` index |
| ID type | `SERIAL` integer | `ObjectID` (12-byte hex) |
| Null handling | `sql.NullString` etc. | Omitempty / pointer types |
