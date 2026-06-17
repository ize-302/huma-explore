# huma-explore

Exploration of the [Huma](https://huma.rocks) framework for building REST APIs in Go. Implements a basic users CRUD API with pagination.

## Stack

- **[Huma v2](https://github.com/danielgtaylor/huma)** — API framework (schema, validation, OpenAPI docs)
- **[chi](https://github.com/go-chi/chi)** — HTTP router
- **PostgreSQL** — database
- **`database/sql` + `lib/pq`** — raw SQL, no ORM

## Structure

```
cmd/main.go                  # entrypoint
internal/
  users/                     # handler, service, repository, DTOs, model
  database/                  # postgres connection + seeder
  common/                    # shared response types, pagination, errors
```

## Running locally

1. Copy env file and fill in values:

   ```sh
   cp env.example .env
   ```

2. Start the server:
   ```sh
   go run ./cmd/main.go
   ```

API runs on `http://localhost:{PORT}` (defaults to `8080`). OpenAPI docs available at `/api-docs`.

## Endpoints

| Method | Path        | Description            |
| ------ | ----------- | ---------------------- |
| GET    | /users      | List users (paginated) |
| POST   | /users      | Create user            |
| GET    | /users/{id} | Fetch user             |
| DELETE | /users/{id} | Delete user            |
