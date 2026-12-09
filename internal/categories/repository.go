package categories

import (
	"context"
	"log"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type CategoryRepository interface {
	Create(ctx context.Context, category *Category) (*Category, error)
	GetByID(ctx context.Context, id string) (*Category, error)
	GetAll(ctx context.Context) ([]*Category, error)
	Update(ctx context.Context, id string, input *UpdateCategoryInput) (*Category, error)
	Delete(ctx context.Context, id string) error
}

type MongoCategoryRepository struct {
	collection *mongo.Collection
}

type UpdateCategoryInput struct {
	Name        *string
	Description *string
}

func NewCategoryRepository(db *mongo.Database) *MongoCategoryRepository {
	return &MongoCategoryRepository{
		collection: db.Collection("categories"),
	}
}

func (r *MongoCategoryRepository) Create(ctx context.Context, category *Category) (*Category, error) {
	category.ID = primitive.NewObjectID().Hex()

	_, err := r.collection.InsertOne(ctx, category)

	if err != nil {
		log.Printf("category.create: %v", err)
		return nil, err
	}
	return category, nil
}

func (r *MongoCategoryRepository) GetByID(ctx context.Context, id string) (*Category, error) {
	filter := bson.M{"_id": id}

	var category *Category
	err := r.collection.FindOne(ctx, filter).Decode(&category)
	if err != nil {
		log.Printf("category.getbyid: %v", err)
		return nil, err
	}
	return category, nil
}

func (r *MongoCategoryRepository) GetAll(ctx context.Context) ([]*Category, error) {

	cur, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		log.Printf("category.getall: %v", err)
		return nil, err
	}

	var categories []*Category
	if err := cur.All(ctx, &categories); err != nil {
		log.Printf("category.getall.cur: %v", err)
		return nil, err
	}

	return categories, nil

}

func (r *MongoCategoryRepository) Update(ctx context.Context, id string, input *UpdateCategoryInput) (*Category, error) {
	filter := bson.M{"_id": id}

	set := bson.M{}

	if input.Name != nil {
		set["name"] = *input.Name
	}

	if input.Description != nil {
		set["description"] = *input.Description
	}

	update := bson.M{"$set": set}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updatedCategory *Category
	err := r.collection.FindOneAndUpdate(ctx, filter, update, opts).Decode(&updatedCategory)

	if err != nil {
		log.Printf("category.update: %v", err)
		return nil, err
	}

	return updatedCategory, nil
}

func (r *MongoCategoryRepository) Delete(ctx context.Context, id string) error {
	filter := bson.M{"_id": id}

	res, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		log.Printf("category.delete: %v", err)
		return err
	}
	if res.DeletedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}
