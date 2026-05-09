# Pet Store Full Stack Challenge

A local full-stack pet store application built for the Full Stack Pet Store Demo.

The system allows merchants to manage pet listings through a GraphQL API, while customers can browse a merchant store, purchase pets instantly, add pets to a cart, and checkout. The backend is built with Go, GraphQL, PostgreSQL, and Docker Compose.

## Tech Stack

### Backend
- Go
- gqlgen GraphQL server
- PostgreSQL
- Docker Compose
- Basic HTTP Authentication

### Frontend
- React with TypeScript
- Vite

Frontend implementation is planned under `frontend/`.

## Challenge Alignment

This project follows the core challenge requirements:

- React TypeScript frontend
- Go backend
- GraphQL API, no REST product API
- Local PostgreSQL database
- Docker Compose based local infrastructure
- Merchant API-only experience
- Customer browser-based experience
- Basic HTTP Authentication
- Merchant/customer endpoint separation
- Store-level pet isolation
- Race-safe purchase and checkout handling

The challenge requires a local, self-contained system with Docker-based infrastructure and no externally hosted services. It also requires merchant APIs, customer-facing browser behavior, Basic Auth, store isolation, and graceful handling of race conditions. 

## Project Structure

```text
pet-store/
  backend/
    graph/
      schema.graphqls
      schema.resolvers.go
      resolver.go
      mapper.go
      errors.go
      model/
      generated.go
    internal/
      auth/
      config/
      db/
      middleware/
      models/
      store/
    migrations/
      001_init.sql
    Dockerfile
    .dockerignore
    .env.example
    go.mod
    go.sum
    server.go
    integration_test.go
  docker-compose.yml
  README.md
  ```

  # Backend README

## Backend Features

The backend implements the GraphQL API for the Pet Store challenge.

It supports:

- Merchant pet listing management
- Customer pet browsing and purchasing
- Store-level merchant isolation
- Basic HTTP Authentication
- PostgreSQL persistence
- Docker Compose local setup
- Race-condition-safe purchasing
- Input validation
- Request logging
- Graceful shutdown

---

## Merchant Features

Merchants can use GraphQL API calls to:

- Create pets for their store
- Remove unsold pets from their store
- Query available pets
- Query sold pets within an inclusive time range

Each merchant is scoped to their own store through Basic Auth credentials.

A merchant cannot access or modify pets belonging to another merchant store.

---

## Customer Features

Customers can use GraphQL API calls to:

- Query available pets for a specific merchant store
- Purchase a single pet instantly
- Checkout multiple pets from a cart
- Receive human-readable errors when pets are no longer available

The frontend exposes store-specific URLs such as:

```text
http://localhost:5173/stores/store_1
http://localhost:5173/stores/store_2
```

The frontend passes the `storeId` from the URL into the GraphQL query.

---

## Authentication

The backend uses **Basic HTTP Authentication**, as required by the challenge.

### Demo Credentials

| Role | Username | Password | Store |
|---|---|---|---|
| Merchant | `merchant1` | `merchant1pass` | `store_1` |
| Merchant | `merchant2` | `merchant2pass` | `store_2` |
| Customer | `customer1` | `customer1pass` | N/A |

### Auth Rules

- Merchants can call merchant endpoints only.
- Customers can call customer endpoints only.
- Merchant 1 can only manage `store_1`.
- Merchant 2 can only manage `store_2`.
- Customers can browse public store listings by store ID.

---

## Environment Variables

The backend supports local environment configuration through:

```text
backend/.env
```

Create a local `.env` file from the example:

```bash
cd backend
cp .env.example .env
```

Example:

```env
PORT=8080
DATABASE_URL=postgres://petstore:petstore@localhost:5432/pet_store?sslmode=disable

MERCHANT1_USERNAME=merchant1
MERCHANT1_PASSWORD=merchant1pass
MERCHANT1_STORE_ID=store_1

MERCHANT2_USERNAME=merchant2
MERCHANT2_PASSWORD=merchant2pass
MERCHANT2_STORE_ID=store_2

CUSTOMER1_USERNAME=customer1
CUSTOMER1_PASSWORD=customer1pass
```

Important notes:

- `backend/.env` is for local development only.
- `backend/.env` should not be committed.
- `backend/.env.example` is committed so graders can see the required variables.
- Docker Compose passes environment variables directly to the backend container.

---

## Running with Docker Compose

From the project root:

```bash
docker compose up --build
```

Or run in detached mode:

```bash
docker compose up --build -d
```

Check services:

```bash
docker compose ps
```

Expected services:

```text
pet_store_postgres   Up (healthy)
pet_store_backend    Up
```

Backend GraphQL endpoint:

```text
http://localhost:8080/query
```

GraphQL playground:

```text
http://localhost:8080/
```

Stop services:

```bash
docker compose down
```

Reset database volume:

```bash
docker compose down -v
```

---

## Running Backend Locally Without Docker

Start PostgreSQL through Docker Compose:

```bash
docker compose up -d postgres
```

Run the backend locally:

```bash
cd backend
cp .env.example .env
go run server.go
```

The backend will run at:

```text
http://localhost:8080/
```

---

## Database

The backend uses PostgreSQL.

Database connection in Docker Compose:

```text
postgres://petstore:petstore@postgres:5432/pet_store?sslmode=disable
```

Database connection for local `go run`:

```text
postgres://petstore:petstore@localhost:5432/pet_store?sslmode=disable
```

### Tables

The backend uses the following tables:

- `stores`
- `pets`

Migrations are located in:

```text
backend/migrations/001_init.sql
```

Migrations run automatically when the backend starts.

---

## Data Model

### Store

| Field |
|---|
| `id` |
| `name` |
| `created_at` |

Seeded stores:

```text
store_1
store_2
```

### Pet

| Field |
|---|
| `id` |
| `store_id` |
| `name` |
| `species` |
| `age` |
| `picture_url` |
| `description` |
| `created_at` |
| `purchased_at` |
| `deleted_at` |

Supported species values:

```text
CAT
DOG
FROG
```

A pet is considered available when:

```sql
purchased_at IS NULL
AND deleted_at IS NULL
```

A pet is considered sold when:

```sql
purchased_at IS NOT NULL
```

Removed pets are soft-deleted using:

```text
deleted_at
```

---

## GraphQL Schema

Schema file:

```text
backend/graph/schema.graphqls
```

---

## GraphQL Queries

### Query Available Pets for Merchant Store

```graphql
query {
  availablePets {
    id
    storeId
    name
    species
    age
    pictureUrl
    description
    createdAt
    purchasedAt
  }
}
```

### Query Sold Pets by Inclusive Time Range

```graphql
query {
  soldPets(
    startDate: "2024-01-01T00:00:00Z"
    endDate: "2030-01-01T00:00:00Z"
  ) {
    id
    storeId
    name
    species
    age
    purchasedAt
  }
}
```

### Query Customer Store Pets

```graphql
query {
  storePets(storeId: "store_1") {
    id
    storeId
    name
    species
    age
    pictureUrl
    description
    createdAt
    purchasedAt
  }
}
```

---

## GraphQL Mutations

### Create Pet

```graphql
mutation {
  createPet(input: {
    name: "Milo"
    species: CAT
    age: 2
    pictureUrl: "https://example.com/milo.jpg"
    description: "A calm and friendly cat."
  }) {
    id
    storeId
    name
    species
    age
  }
}
```

### Remove Pet

```graphql
mutation {
  removePet(id: "PET_ID")
}
```

### Purchase Pet

```graphql
mutation {
  purchasePet(petId: "PET_ID") {
    success
    message
    pet {
      id
      name
      purchasedAt
    }
  }
}
```

### Checkout Cart

```graphql
mutation {
  checkoutCart(petIds: ["PET_ID_1", "PET_ID_2"]) {
    success
    message
    purchasedPets {
      id
      name
      purchasedAt
    }
    unavailablePetNames
  }
}
```

---

## API Examples with curl

### Merchant 1: Create Pet

```bash
curl -u merchant1:merchant1pass \
  -H "Content-Type: application/json" \
  -d '{
    "query": "mutation { createPet(input: { name: \"Milo\", species: CAT, age: 2, pictureUrl: \"https://example.com/milo.jpg\", description: \"A calm and friendly cat.\" }) { id storeId name species age } }"
  }' \
  http://localhost:8080/query
```

### Merchant 1: Query Available Pets

```bash
curl -u merchant1:merchant1pass \
  -H "Content-Type: application/json" \
  -d '{"query":"query { availablePets { id storeId name species age purchasedAt } }"}' \
  http://localhost:8080/query
```

### Customer: Query Store Pets

```bash
curl -u customer1:customer1pass \
  -H "Content-Type: application/json" \
  -d '{"query":"query { storePets(storeId: \"store_1\") { id storeId name species age purchasedAt } }"}' \
  http://localhost:8080/query
```

### Customer: Purchase Pet

Replace `PET_ID` with a real pet ID.

```bash
curl -u customer1:customer1pass \
  -H "Content-Type: application/json" \
  -d '{
    "query": "mutation { purchasePet(petId: \"PET_ID\") { success message pet { id name purchasedAt } } }"
  }' \
  http://localhost:8080/query
```

### Merchant 1: Query Sold Pets

```bash
curl -u merchant1:merchant1pass \
  -H "Content-Type: application/json" \
  -d '{
    "query": "query { soldPets(startDate: \"2024-01-01T00:00:00Z\", endDate: \"2030-01-01T00:00:00Z\") { id storeId name species age purchasedAt } }"
  }' \
  http://localhost:8080/query
```

### Customer: Checkout Cart

Replace the IDs with real pet IDs.

```bash
curl -u customer1:customer1pass \
  -H "Content-Type: application/json" \
  -d '{
    "query": "mutation { checkoutCart(petIds: [\"PET_ID_1\", \"PET_ID_2\"]) { success message purchasedPets { id name purchasedAt } unavailablePetNames } }"
  }' \
  http://localhost:8080/query
```

---

## Authorization Examples

### Merchant Cannot Call Customer Endpoint

```bash
curl -u merchant1:merchant1pass \
  -H "Content-Type: application/json" \
  -d '{"query":"query { storePets(storeId: \"store_1\") { id name } }"}' \
  http://localhost:8080/query
```

Expected result:

```text
forbidden error
```

### Customer Cannot Call Merchant Endpoint

```bash
curl -u customer1:customer1pass \
  -H "Content-Type: application/json" \
  -d '{"query":"query { availablePets { id name } }"}' \
  http://localhost:8080/query
```

Expected result:

```text
forbidden error
```

### Merchant 2 Cannot Remove Merchant 1 Pet

```bash
curl -u merchant2:merchant2pass \
  -H "Content-Type: application/json" \
  -d '{
    "query": "mutation { removePet(id: \"STORE_1_PET_ID\") }"
  }' \
  http://localhost:8080/query
```

Expected result:

```text
cross-store removal error
```

---

## Race Condition Handling

Purchases are protected using PostgreSQL transactions and row-level locking.

The backend uses:

```sql
SELECT ... FOR UPDATE
```

for purchase and checkout flows.

This ensures:

- Two customers cannot successfully purchase the same pet.
- One request succeeds.
- The other request receives a human-readable unavailable message.
- Checkout is all-or-nothing when unavailable pets are found.

---

## Parallel Purchase Test

Create a fresh pet, then run two purchase requests in parallel using the same pet ID.

```bash
PET_ID="PASTE_REAL_ID_HERE"

curl -s -u customer1:customer1pass \
  -H "Content-Type: application/json" \
  -d "{\"query\":\"mutation { purchasePet(petId: \\\"$PET_ID\\\") { success message pet { id name purchasedAt } } }\"}" \
  http://localhost:8080/query &

curl -s -u customer1:customer1pass \
  -H "Content-Type: application/json" \
  -d "{\"query\":\"mutation { purchasePet(petId: \\\"$PET_ID\\\") { success message pet { id name purchasedAt } } }\"}" \
  http://localhost:8080/query &

wait
echo
```

Expected result:

- One response has `success: true`
- One response has `success: false`

---

## Validation

The backend validates:

- Pet name is required
- Pet name length is limited
- Species must be `CAT`, `DOG`, or `FROG`
- Age must be between `0` and `100`
- Picture URL must be valid `http` or `https`
- Description is required
- Description length is limited
- Cart must not be empty
- Cart size is limited
- Pet IDs cannot be blank

---

## Error Handling

Expected user-facing errors are returned clearly.

Examples:

- Invalid input
- Forbidden access
- Pet not found
- Pet is no longer available
- Cannot remove sold pet
- Cannot remove pet from another store

Unexpected internal errors are logged server-side and returned as:

```text
internal server error
```

This avoids leaking database or implementation details to clients.

---

## Request Logging and Graceful Shutdown

The backend includes request logging for:

- HTTP method
- Path
- Status
- Duration
- Remote address

The backend also supports graceful shutdown for Docker and local process termination.

When the container receives a shutdown signal, the server stops accepting new requests and gives active requests time to complete.

---

## Tests

### Unit Tests

Run:

```bash
cd backend
go test ./...
```

### Integration Tests

Integration tests require PostgreSQL to be running.

Start PostgreSQL:

```bash
docker compose up -d postgres
```

Run integration tests:

```bash
cd backend
go test -tags=integration ./...
```

Integration tests cover:

- Merchant can create a pet
- Customer cannot call merchant query
- Merchant cannot call customer query
- Merchant 2 cannot remove Merchant 1 pet
- Purchase removes pet from available list
- Checkout returns unavailable pet names
- Parallel purchase allows only one success

---

## Windows PowerShell Notes

Linux and macOS users can use the `curl` commands above.

For Windows PowerShell, use `Invoke-RestMethod` to avoid JSON escaping issues:

```powershell
$pair = "merchant1:merchant1pass"
$bytes = [System.Text.Encoding]::ASCII.GetBytes($pair)
$base64 = [System.Convert]::ToBase64String($bytes)

$headers = @{
  Authorization = "Basic $base64"
  "Content-Type" = "application/json"
}

$body = @{
  query = "query { availablePets { id name species } }"
} | ConvertTo-Json -Compress

$response = Invoke-RestMethod `
  -Uri "http://127.0.0.1:8080/query" `
  -Method Post `
  -Headers $headers `
  -Body $body

$response | ConvertTo-Json -Depth 10
```

---

## Backend Production Considerations

This challenge implementation includes:

- Environment-based configuration
- Basic Auth credentials loaded from environment variables
- Store isolation through auth context
- PostgreSQL transactions
- Row-level locks for purchase safety
- Soft deletes
- Input validation
- Safe user-facing error messages
- Request logging
- Graceful shutdown
- Docker Compose local infrastructure

For a real production deployment, recommended next steps would include:

- HTTPS termination
- Password hashing and rotation
- External secret management
- Structured JSON logs
- Database migration tracking table
- Observability dashboards
- Rate limiting
- CI/CD pipeline