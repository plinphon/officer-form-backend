package form

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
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
	filter := bson.M{"userid": userID}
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

func (r *Repository) GetFormFromID(ctx context.Context, userID string, formID string) (*Form, error) {
	objID, err := primitive.ObjectIDFromHex(formID)
	if err != nil {
		return nil, err // invalid ObjectID format
	}

	filter := bson.M{
		"userid": userID,
		"_id":    objID,
	}

	var form Form
	err = r.formCollection.FindOne(ctx, filter).Decode(&form)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil //no form found
		}
		return nil, err
	}

	return &form, nil
}

func (r *Repository) CreateForm(ctx context.Context, form Form) error {
	_, err := r.formCollection.InsertOne(ctx, form)
	if err != nil {
		return err
	}
	return nil
}

func (r *Repository) UpdateForm(ctx context.Context, form Form) error {
	objID, err := primitive.ObjectIDFromHex(form.ID)
	if err != nil {
		return err // invalid ObjectID format
	}

	if form.UserID == "" {
		return errors.New("unauthorized: user ID missing")
	}

	filter := bson.M{
		"_id":    objID,
		"userid": form.UserID,
	}

	var existing Form
	err = r.formCollection.FindOne(ctx, filter).Decode(&existing)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return errors.New("form not found")
		}
		return err
	}

	update := bson.M{
		"$set": bson.M{
			"responses": form.Responses,
			"updatedat": form.UpdatedAt,
		},
	}

	_, err = r.formCollection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}

	return nil
}
