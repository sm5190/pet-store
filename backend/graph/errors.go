package graph

import (
	"errors"
	"fmt"
	"log"

	"pet-store/backend/internal/auth"
	"pet-store/backend/internal/store"
)

func userFacingError(err error) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, auth.ErrForbidden):
		return fmt.Errorf("forbidden: insufficient permissions")

	case errors.Is(err, store.ErrInvalidInput):
		return err

	case errors.Is(err, store.ErrPetNotFound):
		return fmt.Errorf("pet not found")

	case errors.Is(err, store.ErrPetUnavailable):
		return fmt.Errorf("pet is no longer available")

	case errors.Is(err, store.ErrCannotRemoveSold):
		return fmt.Errorf("cannot remove pet because it has already been purchased")

	case errors.Is(err, store.ErrCannotRemoveStore):
		return fmt.Errorf("cannot remove pet from another store")

	default:
		log.Printf("internal server error: %+v", err)
		return fmt.Errorf("internal server error")
	}
}