package orders

import "time"

type Order struct {
	ID         string    `bson:"_id"`
	UserID     string    `bson:"user_id"`
	ProductIDs []string  `bson:"product_ids"`
	Total      float64   `bson:"total"`
	Status     Status    `bson:"status"`
	CreatedAt  time.Time `bson:"created_at"`
}
