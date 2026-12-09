package users

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type UserRepository interface {
	Create(ctx context.Context, user *User) (*User, error)
	GetByID(ctx context.Context, id string) (*User, error)
	GetAll(ctx context.Context) ([]*User, error)
	Update(ctx context.Context, id string, input *UpdateUserInput) (*User, error)
	Delete(ctx context.Context, id string) error
}

type MongoUserRepository struct {
	collection *mongo.Collection
}

type UpdateUserInput struct {
	Name  *string
	Email *string
}

func NewUserRepository(db *mongo.Database) *MongoUserRepository {
	return &MongoUserRepository{
		collection: db.Collection("users"),
	}
}

func (r *MongoUserRepository) Create(ctx context.Context, user *User) (*User, error) {

	user.ID = primitive.NewObjectID().Hex()
	user.CreatedAt = time.Now()

	_, err := r.collection.InsertOne(ctx, user)

	if err != nil {
		log.Printf("user.create: %v", err)
		return nil, err
	}

	return user, nil
}

func (r *MongoUserRepository) GetByID(ctx context.Context, id string) (*User, error) {

	filter := bson.M{"_id": id}

	var user *User
	err := r.collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		log.Printf("user.getbyid: %v", err)
		return nil, err
	}
	return user, nil
}

func (r *MongoUserRepository) GetAll(ctx context.Context) ([]*User, error) {

	cur, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		log.Printf("user.getall: %v", err)
		return nil, err
	}

	var users []*User
	if err := cur.All(ctx, &users); err != nil {
		log.Printf("user.getall.cur: %v", err)
		return nil, err
	}

	return users, nil
}

func (r *MongoUserRepository) Update(ctx context.Context, id string, input *UpdateUserInput) (*User, error) {

	filter := bson.M{"_id": id}

	set := bson.M{}

	if input.Name != nil {
		set["name"] = *input.Name
	}

	if input.Email != nil {
		set["email"] = *input.Email
	}

	update := bson.M{"$set": set}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updatedUser *User
	err := r.collection.FindOneAndUpdate(ctx, filter, update, opts).Decode(&updatedUser)

	if err != nil {
		log.Printf("user.update: %v", err)
		return nil, err
	}

	return updatedUser, nil
}

func (r *MongoUserRepository) Delete(ctx context.Context, id string) error {
	filter := bson.M{"_id": id}

	res, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		log.Printf("user.delete: %v", err)
		return err
	}
	if res.DeletedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}
