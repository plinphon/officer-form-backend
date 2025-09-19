package auth

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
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
	result, err := r.userCollection.InsertOne(ctx, user)
	if err != nil {
		return err
	}
	// Set the ID from the inserted document
	if oid, ok := result.InsertedID.(primitive.ObjectID); ok {
		user.ID = oid.Hex()
	}
	return nil
}

func (r *Repository) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	err := r.userCollection.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *Repository) GetUserByID(ctx context.Context, id string) (*User, error) {
	var user User

	// Try to convert string to ObjectID first
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		// If conversion fails, search by string ID
		err = r.userCollection.FindOne(ctx, bson.M{"_id": id}).Decode(&user)
	} else {
		// If conversion succeeds, search by ObjectID
		err = r.userCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&user)
	}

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
