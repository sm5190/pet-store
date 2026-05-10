package graph

import "pet-store/backend/internal/store"

// Resolver holds application services used by GraphQL resolvers.
type Resolver struct {
	PetStore  *store.PetStore
	UserStore *store.UserStore
}
