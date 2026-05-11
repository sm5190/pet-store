package graph

import (
	"pet-store/backend/graph/model"
	internalmodels "pet-store/backend/internal/models"
)

func toGraphPet(pet internalmodels.Pet) *model.Pet {
	return &model.Pet{
		ID:          pet.ID,
		StoreID:     pet.StoreID,
		Name:        pet.Name,
		Species:     model.Species(pet.Species),
		Age:         int32(pet.Age),
		PictureURL:  pet.PictureURL,
		Description: pet.Description,
		CreatedAt:   pet.CreatedAt,
		PurchasedAt: pet.PurchasedAt,
	}
}

func toGraphPets(pets []internalmodels.Pet) []*model.Pet {
	graphPets := make([]*model.Pet, 0, len(pets))

	for _, pet := range pets {
		graphPets = append(graphPets, toGraphPet(pet))
	}

	return graphPets
}

func toGraphStore(store internalmodels.Store) *model.Store {
	return &model.Store{
		ID:        store.ID,
		Name:      store.Name,
		CreatedAt: store.CreatedAt,
	}
}

func toGraphStores(stores []internalmodels.Store) []*model.Store {
	graphStores := make([]*model.Store, 0, len(stores))

	for _, store := range stores {
		graphStores = append(graphStores, toGraphStore(store))
	}

	return graphStores
}
