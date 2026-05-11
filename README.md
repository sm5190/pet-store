# Pet Store Full Stack Challenge

A local full-stack pet store application built for the Full Stack Pet Store Demo.

The system includes:

- A Go GraphQL backend for merchant and customer operations
- A PostgreSQL database for stores, users, merchant-store assignments, and pets
- A React TypeScript frontend for the customer storefront
- Docker Compose setup to run the full system locally

Merchants manage pet inventory through secured GraphQL API calls. Customers use the browser storefront to browse stores, view available pets, add pets to store-specific carts, sign in only when purchasing, and checkout.

---

## Quick Start

### Prerequisites

Install:

- Docker Desktop or Docker Engine
- Docker Compose

No local Go, Node.js, or PostgreSQL installation is required if you run the app through Docker Compose.

---

## Run the Full System Locally

From the project root:

```bash
docker compose up --build
```

## Running Services

This starts three services:

| Service | Description | URL |
|---|---|---|
| `db` | PostgreSQL database | `localhost:5432` |
| `backend` | Go GraphQL API | `http://localhost:8080` |
| `frontend` | React customer storefront | `http://localhost:5173` |

Open the customer frontend:

```text
http://localhost:5173
```

Open the GraphQL playground:

```text
http://localhost:8080/
```

GraphQL API endpoint:

```text
http://localhost:8080/query
```

---

## Seed Demo Data

After the containers are running, open a second terminal from the project root and run:

```bash
docker compose exec backend /app/seed-users
```

This creates demo data for:

- Stores
- Merchants
- Customers
- Merchant-store access assignments
- Pets

### Seeded Credentials

| Role | Username | Password | Access |
|---|---|---|---|
| Merchant | `merchant1` | `merchant1pass` | `store_1`, `store_2` |
| Merchant | `merchant2` | `merchant2pass` | `store_2` |
| Merchant | `merchant3` | `merchant3pass` | `store_3` |
| Customer | `customer1` | `customer1pass` | Global customer |
| Customer | `customer2` | `customer2pass` | Global customer |

After seeding, refresh:

```text
http://localhost:5173
```

You should see the available stores loaded dynamically from the backend.

---

## Stop the System

```bash
docker compose down
```

---

## Reset the Database

To remove all containers and clear the PostgreSQL volume:

```bash
docker compose down -v
```

Then rebuild and reseed:

```bash
docker compose up --build -d
docker compose exec backend /app/seed-users
```

---

## Quick Smoke Test

After running and seeding the system, verify the backend with:

```bash
curl -H "Content-Type: application/json" \
  -d '{"query":"query { publicStores { id name createdAt } }"}' \
  http://localhost:8080/query
```

Expected result: the response should include seeded stores such as `store_1`, `store_2`, and `store_3`.

Verify public pets for Store 3:

```bash
curl -H "Content-Type: application/json" \
  -d '{"query":"query { publicStorePets(storeId: \"store_3\") { id name storeId species age } }"}' \
  http://localhost:8080/query
```

Verify merchant access for Store 3:

```bash
curl -u merchant3:merchant3pass \
  -H "Content-Type: application/json" \
  -d '{"query":"query { availablePets(storeId: \"store_3\") { id name storeId species age } }"}' \
  http://localhost:8080/query
```

Verify merchant isolation:

```bash
curl -u merchant3:merchant3pass \
  -H "Content-Type: application/json" \
  -d '{"query":"query { availablePets(storeId: \"store_1\") { id name } }"}' \
  http://localhost:8080/query
```

Expected result:

```text
forbidden: insufficient permissions
```


---

## Tech Stack

### Backend

| Area | Technology |
|---|---|
| Language | Go |
| API | GraphQL with gqlgen |
| Database | PostgreSQL |
| Authentication | Basic HTTP Authentication |
| Password Security | bcrypt password hashing |
| Concurrency Safety | PostgreSQL transactions and row-level locking |
| Containerization | Docker and Docker Compose |

### Frontend

| Area | Technology |
|---|---|
| Framework | React |
| Language | TypeScript |
| Build Tool | Vite |
| API Access | GraphQL over HTTP using `fetch` |
| State Persistence | Browser `localStorage` |
| Styling | CSS |

---

## Project Structure

```text
pet-store/
  backend/
    cmd/
      seed/
        main.go                  # Seeds stores, users, merchant-store access, and pets

    graph/
      authorization.go           # Merchant-store authorization helper
      errors.go                  # User-facing GraphQL error mapping
      generated.go               # gqlgen generated server code
      mapper.go                  # Converts internal models to GraphQL models
      resolver.go                # Resolver dependencies
      schema.graphqls            # GraphQL schema
      schema.resolvers.go        # GraphQL resolver implementation
      model/                     # gqlgen generated GraphQL models

    internal/
      auth/                      # Basic Auth middleware and role helpers
      config/                    # Environment configuration
      db/                        # PostgreSQL connection and migrations
      middleware/                # HTTP middleware
      models/                    # Internal domain models
      store/                     # Database access layer

    migrations/
      001_init.sql
      002_create_users.sql
      003_set_pet_id_default.sql
      004_create_merchant_stores.sql

    Dockerfile
    .dockerignore
    .env.example
    go.mod
    go.sum
    server.go
    integration_test.go

  frontend/
    src/
      api/
        authApi.ts               # Customer signup and login validation API calls
        graphqlClient.ts         # Shared GraphQL request helper
        petApi.ts                # Pet browsing, purchase, and checkout API calls
        storeApi.ts              # Dynamic public store loading

      components/
        AuthModal.tsx            # Customer sign-in/sign-up modal
        ConfirmPurchaseModal.tsx # Final order confirmation modal
        EmptyState.tsx
        Navbar.tsx
        PetCard.tsx
        StoreHome.tsx

      types/
        auth.ts
        pet.ts

      App.tsx
      index.css
      main.tsx

    Dockerfile
    package.json
    package-lock.json
    vite.config.ts

  docker-compose.yml
  README.md
  ```
  ---

  ## Main Application URLs

After running the system with Docker Compose:

| Page / Service | URL |
|---|---|
| Customer frontend | `http://localhost:5173` |
| GraphQL playground | `http://localhost:8080/` |
| GraphQL API endpoint | `http://localhost:8080/query` |
| PostgreSQL database | `localhost:5432` |

---

## Main Demo Users

| Role | Username | Password | Notes |
|---|---|---|---|
| Merchant | `merchant1` | `merchant1pass` | Can manage `store_1` and `store_2` |
| Merchant | `merchant2` | `merchant2pass` | Can manage `store_2` |
| Merchant | `merchant3` | `merchant3pass` | Can manage `store_3` |
| Customer | `customer1` | `customer1pass` | Can shop from any public store |
| Customer | `customer2` | `customer2pass` | Can shop from any public store |

---

## System Overview

The application runs as three local services through Docker Compose:

```mermaid
flowchart LR
    Frontend[React Frontend<br/>localhost:5173] -->|GraphQL HTTP| Backend[Go GraphQL Backend<br/>localhost:8080]
    Backend -->|SQL| DB[(PostgreSQL<br/>localhost:5432)]
```

- Customers use the React frontend.
- Merchants use GraphQL API calls through curl, Postman, or the GraphQL playground.
- The backend handles authentication, authorization, store isolation, purchases, and checkout.
- PostgreSQL stores users, stores, merchant-store assignments, and pets.


### Main User Flow

```mermaid
flowchart TD
    A[Customer opens frontend] --> B[Stores load from publicStores]
    B --> C[Customer selects a store]
    C --> D[Available pets load from publicStorePets]
    D --> E[Customer adds pets to cart]
    E --> F[Customer clicks Buy Now or Checkout]
    F --> G{Signed in?}
    G -- No --> H[Show login/signup modal]
    G -- Yes --> I[Show confirmation modal]
    H --> I
    I --> J[Call purchasePet or checkoutCart]
    J --> K[Backend updates purchased_at]
    K --> L[Frontend refreshes available pets]

    M[Merchant sends GraphQL API request] --> N[Basic Auth]
    N --> O{Assigned to store?}
    O -- No --> P[Forbidden]
    O -- Yes --> Q[Create, remove, query available, or query sold pets]

```

### Data Model

```mermaid
erDiagram
    STORES ||--o{ PETS : owns
    USERS ||--o{ MERCHANT_STORES : assigned
    STORES ||--o{ MERCHANT_STORES : managed_by

    STORES {
        text id PK
        text name
        timestamptz created_at
    }

    USERS {
        text username PK
        text password_hash
        text role
        text store_id
        timestamptz created_at
    }

    MERCHANT_STORES {
        text merchant_username FK
        text store_id FK
        timestamptz created_at
    }

    PETS {
        text id PK
        text store_id FK
        text name
        text species
        int age
        text picture_url
        text description
        timestamptz created_at
        timestamptz purchased_at
        timestamptz deleted_at
    }

```

### Race Condition Handling

```mermaid
sequenceDiagram
    participant C1 as Customer 1
    participant C2 as Customer 2
    participant API as Backend
    participant DB as PostgreSQL

    C1->>API: purchasePet(storeId, petId)
    C2->>API: purchasePet(storeId, petId)

    API->>DB: SELECT pet FOR UPDATE
    DB-->>API: pet available
    API->>DB: UPDATE purchased_at
    API-->>C1: success true

    API->>DB: SELECT pet FOR UPDATE
    DB-->>API: pet already purchased
    API-->>C2: success false

```
This ensures only one request can purchase a pet. The losing request receives a human-readable unavailable message.

---

## Using the Customer Frontend

Open the customer storefront:

```text
http://localhost:5173
```

The frontend is for customers. Merchant operations are done through GraphQL API calls.

### Customer Flow

1. Open `http://localhost:5173`.
2. Select a store from the store dropdown.
3. Browse available pets for that store.
4. Add pets to the cart or click **Buy Now**.
5. Sign in only when prompted for purchase or checkout.

Demo customer:

| Username | Password |
|---|---|
| `customer1` | `customer1pass` |

6. Review the confirmation modal.
7. Click **Confirm purchase**.
8. Purchased pets are removed from the available list.

---

## Frontend Behavior

- Stores are loaded dynamically from the backend.
- Browsing stores and pets does not require login.
- Buying and checkout require customer login.
- Carts are grouped by store.
- Session, selected store, and carts persist across refresh.
- Signing out clears only the session, not the cart.
- If a pet becomes unavailable before purchase, the app shows a human-readable error.

---

## Merchant API Requirements

Merchant features are available through GraphQL API calls. Use merchant Basic Auth credentials when calling these operations.

Example:

```text
merchant1:merchant1pass
```

Merchant access is store-scoped. A merchant can only manage stores assigned to them.

---

## 1. Create a Pet Listing

Story covered: merchant can create a pet with name, species, age, picture, description, and created time.

```bash
curl -u merchant1:merchant1pass \
  -H "Content-Type: application/json" \
  -d '{
    "query": "mutation { createPet(storeId: \"store_1\", input: { name: \"DemoMilo\", species: CAT, age: 2, pictureUrl: \"https://example.com/milo.jpg\", description: \"A calm demo cat listed by merchant1.\" }) { id storeId name species age pictureUrl description createdAt purchasedAt } }"
  }' \
  http://localhost:8080/query
```

Expected response includes:

- `id`
- `storeId`
- `name`
- `species`
- `age`
- `pictureUrl`
- `description`
- `createdAt`
- `purchasedAt`

`purchasedAt` should be `null` when the pet is first created.

---

## 2. Remove an Unsold Pet

Story covered: merchant can remove a pet from their store before it is purchased.

Replace `PET_ID` with an ID from `createPet` or `availablePets`.

```bash
curl -u merchant1:merchant1pass \
  -H "Content-Type: application/json" \
  -d '{
    "query": "mutation { removePet(storeId: \"store_1\", id: \"PET_ID\") }"
  }' \
  http://localhost:8080/query
```

Expected success response:

```json
{
  "data": {
    "removePet": true
  }
}
```

If the pet has already been purchased, the API returns a human-readable error:

```text
cannot remove pet because it has already been purchased
```

---

## 3. Query Sold Pets by Inclusive Date Range

Story covered: merchant can query sold pets by start and end date, and the response includes all creation details.

```bash
curl -u merchant1:merchant1pass \
  -H "Content-Type: application/json" \
  -d '{
    "query": "query { soldPets(storeId: \"store_1\", startDate: \"2026-01-01T00:00:00Z\", endDate: \"2026-12-31T23:59:59Z\") { id storeId name species age pictureUrl description createdAt purchasedAt } }"
  }' \
  http://localhost:8080/query
```

Response fields:

- `id`
- `storeId`
- `name`
- `species`
- `age`
- `pictureUrl`
- `description`
- `createdAt`
- `purchasedAt`

---

## 4. Query Pets Not Sold Yet

Story covered: merchant can query pets that are still available for purchase, and the response includes all creation details.

```bash
curl -u merchant1:merchant1pass \
  -H "Content-Type: application/json" \
  -d '{
    "query": "query { availablePets(storeId: \"store_1\") { id storeId name species age pictureUrl description createdAt purchasedAt } }"
  }' \
  http://localhost:8080/query
```

Available pets have:

```text
purchasedAt = null
```

---

## Merchant Store Isolation Example

This should fail because `merchant3` is assigned to `store_3`, not `store_1`.

```bash
curl -u merchant3:merchant3pass \
  -H "Content-Type: application/json" \
  -d '{
    "query": "query { availablePets(storeId: \"store_1\") { id name } }"
  }' \
  http://localhost:8080/query
```

Expected result:

```text
forbidden: insufficient permissions
```

### Optional DB Verification for Merchant Demo

These commands are useful when recording or demonstrating that API calls update the database correctly.

### Show Merchant-Store Assignments

```bash
docker compose exec db psql -U petstore -d pet_store \
  -c "SELECT merchant_username, store_id FROM merchant_stores ORDER BY merchant_username, store_id;"
```

### Show Recent Pet Listings

```bash
docker compose exec db psql -U petstore -d pet_store \
  -c "SELECT id, store_id, name, species, created_at, purchased_at, deleted_at FROM pets ORDER BY created_at DESC LIMIT 10;"
```

### Show Sold Pets

```bash
docker compose exec db psql -U petstore -d pet_store \
  -c "SELECT id, store_id, name, purchased_at FROM pets WHERE purchased_at IS NOT NULL ORDER BY purchased_at DESC;"
```

### Show Removed Pets

```bash
docker compose exec db psql -U petstore -d pet_store \
  -c "SELECT id, store_id, name, deleted_at FROM pets WHERE deleted_at IS NOT NULL ORDER BY deleted_at DESC;"
```

---

## Testing

The project includes backend unit tests, backend integration tests, and a frontend build check.

---

### Backend Unit Tests

Run unit tests from the backend directory:

```bash
cd backend
go test ./...
```

These tests cover validation, authentication helpers, store-layer logic, and non-database-specific backend behavior.

---

### Backend Integration Tests

Integration tests require PostgreSQL to be running.

Start the database from the project root:

```bash
docker compose up -d db
```

Then run integration tests:

```bash
cd backend
go test -tags=integration ./...
```

If multiple integration test packages conflict while sharing the same local database, run them serially:

```bash
go test -tags=integration -p 1 ./...
```

Integration tests cover:

- Public store listing without authentication
- Public store pet browsing without authentication
- Merchant pet creation
- Merchant access to assigned stores
- Merchant denial for unassigned stores
- Customer/merchant role separation
- Customer purchase flow
- Wrong-store purchase failure
- Checkout unavailable pet names
- Parallel purchase race-condition handling
- Merchant-store assignment checks

---

### Frontend Build Test

Run from the frontend directory:

```bash
cd frontend
npm install
npm run build
```

This checks that the React TypeScript frontend compiles successfully.

---

### Full System Smoke Test

After starting and seeding the app:

```bash
docker compose up --build -d
docker compose exec backend /app/seed-users
```

Check public stores:

```bash
curl -H "Content-Type: application/json" \
  -d '{"query":"query { publicStores { id name createdAt } }"}' \
  http://localhost:8080/query
```

Check customer frontend:

```text
http://localhost:5173
```

Expected result:

- The frontend loads stores dynamically.
- Selecting a store shows available pets.
- **Buy Now** and **Checkout** prompt customer authentication.

---

---

## Implementation Notes

### Dynamic Stores

Stores are loaded from the backend using `publicStores`. The frontend does not hardcode store IDs, so adding a new store in the database and seed script makes it appear in the customer storefront automatically.

### Merchant Store Authorization

Merchants and stores have a many-to-many relationship through the `merchant_stores` table.

This supports:

- One merchant managing multiple stores
- Multiple merchants managing the same store
- Store-level authorization for merchant API calls

Merchant authorization is checked on every merchant operation using the requested `storeId`.

### Global Customers

Customer accounts are global. A customer can shop from any public store with the same account.

The selected store is passed into purchase and checkout mutations as `storeId`.

### Public Browsing, Protected Purchasing

The app allows public browsing for stores and available pets:

- `publicStores`
- `publicStorePets`

Authentication is required only when a customer purchases or checks out.

This matches the storefront behavior where users can browse first and sign in when they are ready to buy.

### Store-Specific Carts

The frontend keeps carts grouped by store. A customer can add pets from multiple stores, switch stores, refresh the page, and keep each cart separate.

Cart data is stored in browser `localStorage`.

### Purchase Safety

The backend uses PostgreSQL transactions and row-level locking to prevent race conditions.

Only one request can purchase a pet. Competing purchase or checkout requests receive readable unavailable-pet messages instead of silently failing.

---

---

## Environment Variables

The app can run fully through Docker Compose without creating local `.env` files. Docker Compose passes the required environment variables to each service.

---

### Backend Environment

When running with Docker Compose, the backend uses:

```env
PORT=8080
DATABASE_URL=postgres://petstore:petstore@db:5432/pet_store?sslmode=disable
ALLOWED_ORIGINS=http://localhost:5173
```

For local backend development, create a local backend `.env` file:

```bash
cd backend
cp .env.example .env
```

Example local backend `.env`:

```env
PORT=8080
DATABASE_URL=postgres://petstore:petstore@localhost:5432/pet_store?sslmode=disable
ALLOWED_ORIGINS=http://localhost:5173
```

---

### Frontend Environment

When running with Docker Compose, the frontend uses:

```env
VITE_GRAPHQL_URL=http://localhost:8080/query
```

For local frontend development, create:

```bash
cd frontend
echo "VITE_GRAPHQL_URL=http://localhost:8080/query" > .env
```

---

### Important Notes

- `.env` files are for local development only.
- Do not commit local `.env` files.
- Docker Compose already provides the required values.
- The frontend URL uses `localhost:8080` because the browser runs on the host machine.


---