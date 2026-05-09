package graph

import "pet-store/backend/internal/store"

// Resolver is the GraphQL dependency container.
type Resolver struct {
	PetStore *store.PetStore
}
