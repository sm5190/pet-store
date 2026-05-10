package graph

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"pet-store/backend/graph/model"
	"pet-store/backend/internal/auth"
	internalmodels "pet-store/backend/internal/models"
	"pet-store/backend/internal/store"
)

// CreatePet is the resolver for the createPet field.
func (r *mutationResolver) CreatePet(ctx context.Context, input model.CreatePetInput) (*model.Pet, error) {
	principal, ok := auth.RequireMerchant(ctx)
	if !ok {
		return nil, userFacingError(ErrForbidden)
	}

	pet, err := r.PetStore.CreatePet(ctx, principal.StoreID, internalmodels.CreatePetInput{
		Name:        input.Name,
		Species:     internalmodels.Species(input.Species),
		Age:         int(input.Age),
		PictureURL:  input.PictureURL,
		Description: input.Description,
	})
	if err != nil {
		return nil, userFacingError(err)
	}

	return toGraphPet(*pet), nil
}

// RemovePet is the resolver for the removePet field.
func (r *mutationResolver) RemovePet(ctx context.Context, id string) (bool, error) {
	principal, ok := auth.RequireMerchant(ctx)
	if !ok {
		return false, userFacingError(ErrForbidden)
	}

	if err := r.PetStore.RemovePet(ctx, principal.StoreID, id); err != nil {
		return false, userFacingError(err)
	}

	return true, nil
}

// PurchasePet is the resolver for the purchasePet field.
func (r *mutationResolver) PurchasePet(ctx context.Context, petID string) (*model.PurchaseResult, error) {
	principal, ok := auth.RequireCustomer(ctx)
	if !ok {
		return &model.PurchaseResult{
			Success: false,
			Message: "Customer access required.",
			Pet:     nil,
		}, nil
	}

	pet, err := r.PetStore.PurchasePet(ctx, principal.StoreID, petID)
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

		return &model.PurchaseResult{
			Success: false,
			Message: userFacingError(err).Error(),
			Pet:     nil,
		}, nil
	}

	return &model.PurchaseResult{
		Success: true,
		Message: fmt.Sprintf("%s has been purchased successfully.", pet.Name),
		Pet:     toGraphPet(*pet),
	}, nil
}

// CheckoutCart is the resolver for the checkoutCart field.
func (r *mutationResolver) CheckoutCart(ctx context.Context, petIDs []string) (*model.CheckoutResult, error) {
	principal, ok := auth.RequireCustomer(ctx)
	if !ok {
		return &model.CheckoutResult{
			Success:             false,
			Message:             "Customer access required.",
			PurchasedPets:       []*model.Pet{},
			UnavailablePetNames: []string{},
		}, nil
	}

	result, err := r.PetStore.CheckoutCart(ctx, principal.StoreID, petIDs)
	if err != nil {
		return &model.CheckoutResult{
			Success:             false,
			Message:             userFacingError(err).Error(),
			PurchasedPets:       []*model.Pet{},
			UnavailablePetNames: []string{},
		}, nil
	}

	if len(result.UnavailablePetNames) > 0 {
		return &model.CheckoutResult{
			Success:             false,
			Message:             fmt.Sprintf("Some pets are no longer available: %s.", strings.Join(result.UnavailablePetNames, ", ")),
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

// SignupCustomer is the resolver for the signupCustomer field.
func (r *mutationResolver) SignupCustomer(ctx context.Context, input model.SignupCustomerInput) (*model.AuthPayload, error) {
	_, err := r.UserStore.CreateCustomer(ctx, input.Username, input.Password, input.StoreID)
	if err != nil {
		return &model.AuthPayload{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &model.AuthPayload{
		Success: true,
		Message: "Customer account created successfully.",
	}, nil
}

// AvailablePets is the resolver for the availablePets field.
func (r *queryResolver) AvailablePets(ctx context.Context) ([]*model.Pet, error) {
	principal, ok := auth.RequireMerchant(ctx)
	if !ok {
		return nil, userFacingError(ErrForbidden)
	}

	pets, err := r.PetStore.AvailablePets(ctx, principal.StoreID)
	if err != nil {
		return nil, userFacingError(err)
	}

	return toGraphPets(pets), nil
}

// SoldPets is the resolver for the soldPets field.
func (r *queryResolver) SoldPets(ctx context.Context, startDate time.Time, endDate time.Time) ([]*model.Pet, error) {
	principal, ok := auth.RequireMerchant(ctx)
	if !ok {
		return nil, userFacingError(ErrForbidden)
	}

	pets, err := r.PetStore.SoldPets(ctx, principal.StoreID, startDate, endDate)
	if err != nil {
		return nil, userFacingError(err)
	}

	return toGraphPets(pets), nil
}

// StorePets is the resolver for the storePets field.
func (r *queryResolver) StorePets(ctx context.Context, storeID string) ([]*model.Pet, error) {
	principal, ok := auth.RequireCustomer(ctx)
	if !ok {
		return nil, userFacingError(ErrForbidden)
	}

	if principal.StoreID != storeID {
		return nil, fmt.Errorf("customers can only access their assigned store")
	}

	pets, err := r.PetStore.StorePets(ctx, storeID)
	if err != nil {
		return nil, userFacingError(err)
	}

	return toGraphPets(pets), nil
}

// Mutation returns MutationResolver implementation.
func (r *Resolver) Mutation() MutationResolver {
	return &mutationResolver{r}
}

// Query returns QueryResolver implementation.
func (r *Resolver) Query() QueryResolver {
	return &queryResolver{r}
}

type mutationResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }