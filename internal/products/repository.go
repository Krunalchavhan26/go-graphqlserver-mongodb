package products

import (
	"context"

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
	AdjustStock(ctx context.Context, id string, delta int) error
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
		return nil, err
	}
	return product, nil
}

func (r *MongoProductRepository) GetByID(ctx context.Context, id string) (*Product, error) {

	filter := bson.M{"_id": id}

	var product *Product
	err := r.collection.FindOne(ctx, filter).Decode(&product)
	if err != nil {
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
		return nil, err
	}

	var products []*Product
	if err := cursor.All(ctx, &products); err != nil {
		return nil, err
	}

	return products, nil
}

func (r *MongoProductRepository) GetAll(ctx context.Context) ([]*Product, error) {
	cur, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}

	var products []*Product
	if err := cur.All(ctx, &products); err != nil {
		return nil, err
	}

	return products, nil
}

func (r *MongoProductRepository) GetByCategoryID(ctx context.Context, id string) ([]*Product, error) {

	filter := bson.M{"category_id": id}

	cur, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}

	var products []*Product
	if err := cur.All(ctx, &products); err != nil {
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
		return nil, err
	}

	return updatedProduct, nil
}

// AdjustStock adds delta to the product's stock (negative delta removes stock).
// When removing, the filter only matches if there is enough stock, so the
// check and the update happen in one atomic step.
func (r *MongoProductRepository) AdjustStock(ctx context.Context, id string, delta int) error {
	filter := bson.M{"_id": id}
	if delta < 0 {
		filter["stock"] = bson.M{"$gte": -delta}
	}

	update := bson.M{"$inc": bson.M{"stock": delta}}

	res, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}

func (r *MongoProductRepository) Delete(ctx context.Context, id string) error {
	filter := bson.M{"_id": id}

	res, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return mongo.ErrNoDocuments
	}
	return nil
}
