package products

type Product struct {
	ID         string  `bson:"_id"`
	Name       string  `bson:"name"`
	Price      float64 `bson:"price"`
	CategoryID string  `bson:"category_id"`
	Stock      int     `bson:"stock"`
}
