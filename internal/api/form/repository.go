package form

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type Repository struct {
	formCollection *mongo.Collection
}

func NewRepository(formCol *mongo.Collection) *Repository {
	return &Repository{
		formCollection: formCol,
	}
}

func (r *Repository) GetFormsByUser(ctx context.Context, userID string) ([]Form, error) {
	filter := bson.M{"userID": userID}
	cursor, err := r.formCollection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var forms []Form
	if err := cursor.All(ctx, &forms); err != nil {
		return nil, err
	}
	return forms, nil
}

func (r *Repository) CreateForm(ctx context.Context, form Form) error {
	_, err := r.formCollection.InsertOne(ctx, form)
	if err != nil {
		return err
	}
	return nil
}
