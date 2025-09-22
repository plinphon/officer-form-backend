package form

import (
	"context"
	"errors"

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

func (r *Repository) CreateForm(ctx context.Context, form Form) error {
	_, err := r.formCollection.InsertOne(ctx, form)
	if err != nil {
		return err
	}
	return nil
}

func (r *Repository) UpdateForm(ctx context.Context, form Form) error {
	userID, ok := ctx.Value("userId").(string)
	if !ok || userID == "" {
		return errors.New("unauthorized: user ID missing in context")
	}

	form.UserID = userID

	filter := bson.M{
		"_id":      form.ID,
		"userid":   userID,
		"formtype": form.FormType,
	}

	var existing Form
	err := r.formCollection.FindOne(ctx, filter).Decode(&existing)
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
