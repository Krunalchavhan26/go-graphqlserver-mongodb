package products

import (
	"context"
	"log"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ProductRepository interface {
	Create(ctx context.Context, product *Product) (*Product, error)
	GetByID(ctx context.Context, id string) (*Product, error)
	GetByIDs(ctx context.Context, ids []string) ([]*Product, error)
	GetAll(ctx context.Context) ([]*Product, error)
	GetByCategoryID(ctx context.Context, id string) ([]*Product, error)
	Update(ctx context.Context, id string, input *UpdateProductInput) (*Product, error)
	Delete(ctx context.Context, id string) error
}

type MongoProductRepository struct {
	collection *mongo.Collection
}

type UpdateProductInput struct {
	Name       *string
	Price      *float64
	CategoryID *string
	Stock      *int
}

func NewProductRepository(db *mongo.Database) *MongoProductRepository {
	return &MongoProductRepository{
		collection: db.Collection("products"),
	}
}

func (r *MongoProductRepository) Create(ctx context.Context, product *Product) (*Product, error) {
	product.ID = primitive.NewObjectID().Hex()

	_, err := r.collection.InsertOne(ctx, product)

	if err != nil {
		log.Printf("product.create: %v", err)
		return nil, err
	}
	return product, nil
}

func (r *MongoProductRepository) GetByID(ctx context.Context, id string) (*Product, error) {

	filter := bson.M{"_id": id}

	var product *Product
	err := r.collection.FindOne(ctx, filter).Decode(&product)
	if err != nil {
		log.Printf("product.getbyid: %v", err)
		return nil, err
	}
	return product, nil
}

func (r *MongoProductRepository) GetByIDs(ctx context.Context, ids []string) ([]*Product, error) {

	filter := bson.M{
		"_id": bson.M{
			"$in": ids,
		},
	}

	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		log.Printf("product.getbyids: %v", err)
		return nil, err
	}

	var products []*Product
	if err := cursor.All(ctx, &products); err != nil {
		log.Printf("product.getbyids.cur: %v", err)
		return nil, err
	}

	return products, nil
}

func (r *MongoProductRepository) GetAll(ctx context.Context) ([]*Product, error) {
	cur, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		log.Printf("product.getall: %v", err)
		return nil, err
	}

	var products []*Product
	if err := cur.All(ctx, &products); err != nil {
		log.Printf("product.getall: %v", err)
		return nil, err
	}

	return products, nil
}

func (r *MongoProductRepository) GetByCategoryID(ctx context.Context, id string) ([]*Product, error) {

	filter := bson.M{"category_id": id}

	cur, err := r.collection.Find(ctx, filter)
	if err != nil {
		log.Printf("product.getbycategoryid: %v", err)
		return nil, err
	}

	var products []*Product
	if err := cur.All(ctx, &products); err != nil {
		log.Printf("product.getbycategoryid.cur: %v", err)
		return nil, err
	}

	return products, nil

}

func (r *MongoProductRepository) Update(ctx context.Context, id string, input *UpdateProductInput) (*Product, error) {
	filter := bson.M{"_id": id}

	set := bson.M{}

	if input.Name != nil {
		set["name"] = *input.Name
	}

	if input.Price != nil {
		set["price"] = *input.Price
	}

	if input.CategoryID != nil {
		set["category_id"] = *input.CategoryID
	}

	if input.Stock != nil {
		set["stock"] = *input.Stock
	}

	update := bson.M{"$set": set}

	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updatedProduct *Product
	err := r.collection.FindOneAndUpdate(ctx, filter, update, opts).Decode(&updatedProduct)

	if err != nil {
		log.Printf("product.update: %v", err)
		return nil, err
	}

	return updatedProduct, nil
}

func (r *MongoProductRepository) Delete(ctx context.Context, id string) error {
	filter := bson.M{"_id": id}

	res, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		log.Printf("product.delete: %v", err)
		return err
	}
	if res.DeletedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}
