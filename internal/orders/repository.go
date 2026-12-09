package orders

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type OrderRepository interface {
	Create(ctx context.Context, order *Order) (*Order, error)
	GetByID(ctx context.Context, id string) (*Order, error)
	GetAll(ctx context.Context) ([]*Order, error)
	GetByUserID(ctx context.Context, id string) ([]*Order, error)
	Update(ctx context.Context, id string, input *UpdateOrderInput) (*Order, error)
	Delete(ctx context.Context, id string) error
}

type MongoOrderRepository struct {
	collection *mongo.Collection
}

type UpdateOrderInput struct {
	Status *Status
}

func NewOrderRepository(db *mongo.Database) *MongoOrderRepository {
	return &MongoOrderRepository{
		collection: db.Collection("orders"),
	}
}

func (r *MongoOrderRepository) Create(ctx context.Context, order *Order) (*Order, error) {
	order.ID = primitive.NewObjectID().Hex()
	order.CreatedAt = time.Now()

	_, err := r.collection.InsertOne(ctx, order)

	if err != nil {
		log.Printf("order.create: %v", err)
		return nil, err
	}
	return order, nil
}

func (r *MongoOrderRepository) GetByID(ctx context.Context, id string) (*Order, error) {
	filter := bson.M{"_id": id}

	var order *Order
	err := r.collection.FindOne(ctx, filter).Decode(&order)
	if err != nil {
		log.Printf("order.getbyid: %v", err)
		return nil, err
	}
	return order, nil
}

func (r *MongoOrderRepository) GetAll(ctx context.Context) ([]*Order, error) {
	// newest orders first
	opts := options.Find().SetSort(bson.M{"created_at": -1})

	cur, err := r.collection.Find(ctx, bson.M{}, opts)
	if err != nil {
		log.Printf("order.getall: %v", err)
		return nil, err
	}

	var orders []*Order
	if err := cur.All(ctx, &orders); err != nil {
		log.Printf("order.getall.cur: %v", err)
		return nil, err
	}

	return orders, nil
}

func (r *MongoOrderRepository) GetByUserID(ctx context.Context, id string) ([]*Order, error) {
	filter := bson.M{"user_id": id}

	// newest orders first
	opts := options.Find().SetSort(bson.M{"created_at": -1})

	cur, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		log.Printf("order.getbyuserid: %v", err)
		return nil, err
	}

	var orders []*Order
	if err := cur.All(ctx, &orders); err != nil {
		log.Printf("order.getbyuserid.cur: %v", err)
		return nil, err
	}

	return orders, nil
}

func (r *MongoOrderRepository) Update(ctx context.Context, id string, input *UpdateOrderInput) (*Order, error) {
	filter := bson.M{"_id": id}

	set := bson.M{}

	if input.Status != nil {
		set["status"] = *input.Status
	}

	update := bson.M{"$set": set}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updatedOrder *Order
	err := r.collection.FindOneAndUpdate(ctx, filter, update, opts).Decode(&updatedOrder)

	if err != nil {
		log.Printf("order.update: %v", err)
		return nil, err
	}

	return updatedOrder, nil
}

func (r *MongoOrderRepository) Delete(ctx context.Context, id string) error {
	filter := bson.M{"_id": id}

	res, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		log.Printf("order.delete: %v", err)
		return err
	}
	if res.DeletedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}
