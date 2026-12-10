// Seed data for local development.
//
// MongoDB runs every script in /docker-entrypoint-initdb.d/ ONCE, when the
// container starts with an empty data volume. To re-seed:
//   docker compose down -v && docker compose up --build
//
// Field names and types match the Go models' bson tags:
//   _id is a hex string (not an ObjectId), order status is uppercase.

const dbName = process.env.MONGO_INITDB_DATABASE || "ecommerce";
const database = db.getSiblingDB(dbName);

const id = () => new ObjectId().toHexString();

// ---------- Categories ----------
const electronics = id();
const books = id();
const clothing = id();

database.categories.insertMany([
  { _id: electronics, name: "Electronics", description: "Phones, laptops and accessories" },
  { _id: books, name: "Books", description: "Fiction, non-fiction and textbooks" },
  { _id: clothing, name: "Clothing", description: "Shirts, jeans and jackets" },
]);

// ---------- Products ----------
const products = [
  { _id: id(), name: "Smartphone", price: Double(699.99), category_id: electronics, stock: NumberInt(25) },
  { _id: id(), name: "Laptop", price: Double(1299.5), category_id: electronics, stock: NumberInt(10) },
  { _id: id(), name: "Wireless Earbuds", price: Double(89.99), category_id: electronics, stock: NumberInt(50) },
  { _id: id(), name: "The Go Programming Language", price: Double(39.99), category_id: books, stock: NumberInt(30) },
  { _id: id(), name: "Designing Data-Intensive Applications", price: Double(45.5), category_id: books, stock: NumberInt(20) },
  { _id: id(), name: "Cotton T-Shirt", price: Double(15), category_id: clothing, stock: NumberInt(100) },
  { _id: id(), name: "Denim Jacket", price: Double(59.99), category_id: clothing, stock: NumberInt(15) },
];
database.products.insertMany(products);

const byName = (name) => products.find((p) => p.name === name);

// ---------- Users ----------
const alice = id();
const bob = id();
const carol = id();

database.users.insertMany([
  { _id: alice, name: "Alice Sharma", email: "alice@example.com", created_at: new Date("2026-11-01T10:00:00Z") },
  { _id: bob, name: "Bob Patel", email: "bob@example.com", created_at: new Date("2026-11-05T14:30:00Z") },
  { _id: carol, name: "Carol Mehta", email: "carol@example.com", created_at: new Date("2026-11-20T09:15:00Z") },
]);

// ---------- Orders ----------
// A product id listed twice means quantity 2; total is computed from prices.
const order = (userId, productNames, status, createdAt) => {
  const items = productNames.map(byName);
  const total = items.reduce((sum, p) => sum + p.price.valueOf(), 0);
  return {
    _id: id(),
    user_id: userId,
    product_ids: items.map((p) => p._id),
    total: Double(Math.round(total * 100) / 100),
    status,
    created_at: new Date(createdAt),
  };
};

database.orders.insertMany([
  order(alice, ["Smartphone", "Wireless Earbuds"], "DELIVERED", "2026-11-10T12:00:00Z"),
  order(alice, ["The Go Programming Language"], "SHIPPED", "2026-12-01T08:45:00Z"),
  order(bob, ["Cotton T-Shirt", "Cotton T-Shirt", "Denim Jacket"], "PENDING", "2026-12-05T17:20:00Z"),
  order(carol, ["Laptop"], "CANCELLED", "2026-11-25T11:00:00Z"),
]);

print(`Seeded "${dbName}": 3 categories, ${products.length} products, 3 users, 4 orders`);
