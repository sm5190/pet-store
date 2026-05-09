package graph

import (
	"strings"
	"time"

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
	result := make([]*model.Pet, 0, len(pets))
	for _, pet := range pets {
		result = append(result, toGraphPet(pet))
	}
	return result
}

func parseGraphTime(value string) (time.Time, error) {
	return time.Parse(time.RFC3339, value)
}

func joinNames(names []string) string {
	return strings.Join(names, ", ")
}
