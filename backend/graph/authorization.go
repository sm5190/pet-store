package graph

import (
	"context"

	"pet-store/backend/internal/auth"
)

func (r *Resolver) requireMerchantStoreAccess(ctx context.Context, storeID string) error {
	principal, ok := auth.RequireMerchant(ctx)
	if !ok {
		return userFacingError(ErrForbidden)
	}

	canAccess, err := r.UserStore.MerchantCanAccessStore(ctx, principal.Username, storeID)
	if err != nil {
		return userFacingError(err)
	}

	if !canAccess {
		return userFacingError(ErrForbidden)
	}

	return nil
}
