package auth

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type Repository struct {
	userCollection         *mongo.Collection
	refreshTokenCollection *mongo.Collection
}

func NewRepository(userCol, rtCol *mongo.Collection) *Repository {
	return &Repository{
		userCollection:         userCol,
		refreshTokenCollection: rtCol,
	}
}

func (r *Repository) CreateUser(ctx context.Context, user *User) error {
	user.CreatedAt = time.Now()
	_, err := r.userCollection.InsertOne(ctx, user)
	return err
}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	err := r.userCollection.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// stores a refresh token
func (r *Repository) SaveRefreshToken(ctx context.Context, token *RefreshToken) error {
	_, err := r.refreshTokenCollection.InsertOne(ctx, token)
	return err
}

// retrieves a refresh token
func (r *Repository) FindRefreshToken(ctx context.Context, token string) (*RefreshToken, error) {
	var rt RefreshToken
	err := r.refreshTokenCollection.FindOne(ctx, bson.M{"token": token, "revoked": false}).Decode(&rt)
	if err != nil {
		return nil, err
	}
	return &rt, nil
}
