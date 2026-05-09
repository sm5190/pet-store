package graph

import (
	"context"
	"errors"
	"fmt"
	"time"

	"pet-store/backend/graph/model"
	"pet-store/backend/internal/auth"
	internalmodels "pet-store/backend/internal/models"
	"pet-store/backend/internal/store"
)

func (r *mutationResolver) CreatePet(ctx context.Context, input model.CreatePetInput) (*model.Pet, error) {
	principal, err := auth.RequireMerchant(ctx)
	if err != nil {
		return nil, err
	}

	pet, err := r.PetStore.CreatePet(ctx, principal.StoreID, internalmodels.CreatePetInput{
		Name:        input.Name,
		Species:     internalmodels.Species(input.Species),
		Age:         int(input.Age),
		PictureURL:  input.PictureURL,
		Description: input.Description,
	})
	if err != nil {
		return nil, err
	}

	return toGraphPet(*pet), nil
}

func (r *mutationResolver) RemovePet(ctx context.Context, id string) (bool, error) {
	principal, err := auth.RequireMerchant(ctx)
	if err != nil {
		return false, err
	}

	err = r.PetStore.RemovePet(ctx, principal.StoreID, id)
	if err != nil {
		if errors.Is(err, store.ErrPetNotFound) {
			return false, fmt.Errorf("pet not found or already removed")
		}
		if errors.Is(err, store.ErrCannotRemoveSold) {
			return false, fmt.Errorf("cannot remove pet because it has already been purchased")
		}
		if errors.Is(err, store.ErrCannotRemoveStore) {
			return false, fmt.Errorf("cannot remove pet from another store")
		}
		return false, err
	}

	return true, nil
}

func (r *mutationResolver) PurchasePet(ctx context.Context, petID string) (*model.PurchaseResult, error) {
	_, err := auth.RequireCustomer(ctx)
	if err != nil {
		return nil, err
	}

	pet, err := r.PetStore.PurchasePet(ctx, petID)
	if err != nil {
		if errors.Is(err, store.ErrPetNotFound) {
			return &model.PurchaseResult{
				Success: false,
				Message: "This pet does not exist.",
				Pet:     nil,
			}, nil
		}
		if errors.Is(err, store.ErrPetUnavailable) {
			return &model.PurchaseResult{
				Success: false,
				Message: "This pet is no longer available on the market.",
				Pet:     nil,
			}, nil
		}
		return nil, err
	}

	return &model.PurchaseResult{
		Success: true,
		Message: fmt.Sprintf("%s has been purchased successfully.", pet.Name),
		Pet:     toGraphPet(*pet),
	}, nil
}

func (r *mutationResolver) CheckoutCart(ctx context.Context, petIds []string) (*model.CheckoutResult, error) {
	_, err := auth.RequireCustomer(ctx)
	if err != nil {
		return nil, err
	}

	result, err := r.PetStore.CheckoutCart(ctx, petIds)
	if err != nil {
		return nil, err
	}

	if len(result.UnavailablePetNames) > 0 {
		return &model.CheckoutResult{
			Success:             false,
			Message:             fmt.Sprintf("Some pets are no longer available: %s.", joinNames(result.UnavailablePetNames)),
			PurchasedPets:       []*model.Pet{},
			UnavailablePetNames: result.UnavailablePetNames,
		}, nil
	}

	return &model.CheckoutResult{
		Success:             true,
		Message:             "Checkout completed successfully.",
		PurchasedPets:       toGraphPets(result.PurchasedPets),
		UnavailablePetNames: []string{},
	}, nil
}

func (r *queryResolver) AvailablePets(ctx context.Context) ([]*model.Pet, error) {
	principal, err := auth.RequireMerchant(ctx)
	if err != nil {
		return nil, err
	}

	pets, err := r.PetStore.AvailablePets(ctx, principal.StoreID)
	if err != nil {
		return nil, err
	}

	return toGraphPets(pets), nil
}

func (r *queryResolver) SoldPets(ctx context.Context, startDate time.Time, endDate time.Time) ([]*model.Pet, error) {
	principal, err := auth.RequireMerchant(ctx)
	if err != nil {
		return nil, err
	}

	pets, err := r.PetStore.SoldPets(ctx, principal.StoreID, startDate, endDate)
	if err != nil {
		return nil, err
	}

	return toGraphPets(pets), nil
}

func (r *queryResolver) StorePets(ctx context.Context, storeID string) ([]*model.Pet, error) {
	_, err := auth.RequireCustomer(ctx)
	if err != nil {
		return nil, err
	}

	pets, err := r.PetStore.StorePets(ctx, storeID)
	if err != nil {
		return nil, err
	}

	return toGraphPets(pets), nil
}

func (r *Resolver) Mutation() MutationResolver { return &mutationResolver{r} }

func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

type mutationResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }
