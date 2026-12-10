# go-graphqlserver-mongodb

A small e-commerce GraphQL API in Go with MongoDB. I built it to learn gqlgen and the Mongo driver.

It has users, categories, products and orders. Placing an order checks the stock and reduces it.

## Stack

- Go
- gqlgen
- MongoDB (official Go driver)
- Docker Compose for the database

## Running it

Start MongoDB:

```
docker compose up -d --build
```

The first time the container starts, it loads some sample data from `db/seed/seed.js`. To reset the data, run `docker compose down -v` and start it again.

Create a `.env` file in the root:

```
ENV=development
MONGODB_URL=mongodb://root:admin@localhost:27017
DATABASE_NAME=ecommerce
PORT=8090
```

Run the server:

```
make run
```

Open http://localhost:8090 for the playground.

## Example

```graphql
query {
  orders {
    status
    total
    user { name }
    products { name price }
  }
}
```

## Project layout

```
cmd/server        main.go, wires everything together
internal/graph    schema, resolvers and generated code
internal/users    model, repository and service (same for categories, products, orders)
internal/middleware  request logging
db                Dockerfile and seed script
```

If you change `schema.graphql`, regenerate the code with:

```
go tool gqlgen generate
```
