package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"net/url"
	"pet-store/backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalidInput       = errors.New("invalid input")
	ErrPetNotFound       = errors.New("pet not found")
	ErrPetUnavailable    = errors.New("pet unavailable")
	ErrCannotRemoveSold  = errors.New("cannot remove sold pet")
	ErrCannotRemoveStore = errors.New("cannot remove pet from another store")
)

const (
	maxPetNameLength        = 100
	maxPetDescriptionLength = 1000
	maxPetPictureURLLength  = 2048
	maxPetAge               = 100
	maxCartSize             = 50
)

type PetStore struct {
	pool *pgxpool.Pool
}

func NewPetStore(pool *pgxpool.Pool) *PetStore {
	return &PetStore{pool: pool}
}

func validateCreatePetInput(input models.CreatePetInput) error {
	name := strings.TrimSpace(input.Name)
	description := strings.TrimSpace(input.Description)
	pictureURL := strings.TrimSpace(input.PictureURL)

	if name == "" {
		return ErrInvalidInput
	}

	if len(name) > maxPetNameLength {
		return ErrInvalidInput
	}

	if description == "" {
		return ErrInvalidInput
	}

	if len(description) > maxPetDescriptionLength {
		return ErrInvalidInput
	}

	if pictureURL == "" {
		return ErrInvalidInput
	}

	if len(pictureURL) > maxPetPictureURLLength {
		return ErrInvalidInput
	}

	parsedURL, err := url.Parse(pictureURL)
	if err != nil {
		return ErrInvalidInput
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return ErrInvalidInput
	}

	if parsedURL.Host == "" {
		return ErrInvalidInput
	}

	if input.Age < 0 || input.Age > maxPetAge {
		return ErrInvalidInput
	}

	if input.Species != models.SpeciesCat &&
		input.Species != models.SpeciesDog &&
		input.Species != models.SpeciesFrog {
		return ErrInvalidInput
	}

	return nil
}

func validateCheckoutPetIDs(petIDs []string) error {
	if len(petIDs) == 0 {
		return ErrInvalidInput
	}

	if len(petIDs) > maxCartSize {
		return ErrInvalidInput
	}

	for _, petID := range petIDs {
		if strings.TrimSpace(petID) == "" {
			return ErrInvalidInput
		}
	}

	return nil
}

func dedupeStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))

	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}

		if _, exists := seen[value]; exists {
			continue
		}

		seen[value] = struct{}{}
		result = append(result, value)
	}

	return result
}

func (s *PetStore) CreatePet(ctx context.Context, storeID string, input models.CreatePetInput) (*models.Pet, error) {
	storeID = strings.TrimSpace(storeID)
	if storeID == "" {
		return nil, ErrInvalidInput
	}

	if err := validateCreatePetInput(input); err != nil {
		return nil, err
	}

	input.Name = strings.TrimSpace(input.Name)
	input.Description = strings.TrimSpace(input.Description)
	input.PictureURL = strings.TrimSpace(input.PictureURL)

	pet := &models.Pet{}

	err := s.pool.QueryRow(ctx, `
		INSERT INTO pets (store_id, name, species, age, picture_url, description)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id::text, store_id, name, species, age, picture_url, description, created_at, purchased_at, deleted_at
	`,
		storeID,
		input.Name,
		string(input.Species),
		input.Age,
		input.PictureURL,
		input.Description,
	).Scan(
		&pet.ID,
		&pet.StoreID,
		&pet.Name,
		&pet.Species,
		&pet.Age,
		&pet.PictureURL,
		&pet.Description,
		&pet.CreatedAt,
		&pet.PurchasedAt,
		&pet.DeletedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("create pet: %w", err)
	}

	return pet, nil
}

func (s *PetStore) RemovePet(ctx context.Context, storeID string, petID string) error {
	storeID = strings.TrimSpace(storeID)
	petID = strings.TrimSpace(petID)

	if storeID == "" || petID == "" {
		return ErrInvalidInput
	}

	var petStoreID string
	var purchasedAt *time.Time
	var deletedAt *time.Time

	err := s.pool.QueryRow(ctx, `
		SELECT store_id, purchased_at, deleted_at
		FROM pets
		WHERE id::text = $1
	`, petID).Scan(&petStoreID, &purchasedAt, &deletedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrPetNotFound
	}

	if err != nil {
		return fmt.Errorf("find pet before remove: %w", err)
	}

	if petStoreID != storeID {
		return ErrCannotRemoveStore
	}

	if purchasedAt != nil {
		return ErrCannotRemoveSold
	}

	if deletedAt != nil {
		return ErrPetNotFound
	}

	commandTag, err := s.pool.Exec(ctx, `
		UPDATE pets
		SET deleted_at = NOW()
		WHERE id::text = $1
		  AND store_id = $2
		  AND purchased_at IS NULL
		  AND deleted_at IS NULL
	`, petID, storeID)

	if err != nil {
		return fmt.Errorf("remove pet: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return ErrPetNotFound
	}

	return nil
}

func (s *PetStore) AvailablePets(ctx context.Context, storeID string) ([]models.Pet, error) {
	storeID = strings.TrimSpace(storeID)
	if storeID == "" {
		return nil, ErrInvalidInput
	}

	return s.listPets(ctx, `
		SELECT id::text, store_id, name, species, age, picture_url, description, created_at, purchased_at, deleted_at
		FROM pets
		WHERE store_id = $1
		  AND purchased_at IS NULL
		  AND deleted_at IS NULL
		ORDER BY created_at DESC
	`, storeID)
}

func (s *PetStore) StorePets(ctx context.Context, storeID string) ([]models.Pet, error) {
	return s.AvailablePets(ctx, storeID)
}

func (s *PetStore) SoldPets(ctx context.Context, storeID string, startDate time.Time, endDate time.Time) ([]models.Pet, error) {
	storeID = strings.TrimSpace(storeID)
	if storeID == "" {
		return nil, ErrInvalidInput
	}

	if endDate.Before(startDate) {
		return nil, ErrInvalidInput
	}

	return s.listPets(ctx, `
		SELECT id::text, store_id, name, species, age, picture_url, description, created_at, purchased_at, deleted_at
		FROM pets
		WHERE store_id = $1
		  AND purchased_at IS NOT NULL
		  AND purchased_at >= $2
		  AND purchased_at <= $3
		  AND deleted_at IS NULL
		ORDER BY purchased_at DESC
	`, storeID, startDate, endDate)
}

func (s *PetStore) PurchasePet(ctx context.Context, storeID string, petID string) (*models.Pet, error) {
	storeID = strings.TrimSpace(storeID)
	petID = strings.TrimSpace(petID)

	if storeID == "" || petID == "" {
		return nil, ErrInvalidInput
	}

	pet := &models.Pet{}

	err := s.pool.QueryRow(ctx, `
		UPDATE pets
		SET purchased_at = NOW()
		WHERE id::text = $1
		  AND store_id = $2
		  AND purchased_at IS NULL
		  AND deleted_at IS NULL
		RETURNING id::text, store_id, name, species, age, picture_url, description, created_at, purchased_at, deleted_at
	`, petID, storeID).Scan(
		&pet.ID,
		&pet.StoreID,
		&pet.Name,
		&pet.Species,
		&pet.Age,
		&pet.PictureURL,
		&pet.Description,
		&pet.CreatedAt,
		&pet.PurchasedAt,
		&pet.DeletedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrPetUnavailable
	}

	if err != nil {
		return nil, fmt.Errorf("purchase pet: %w", err)
	}

	return pet, nil
}

func (s *PetStore) CheckoutCart(ctx context.Context, storeID string, petIDs []string) (*models.CheckoutResult, error) {
	storeID = strings.TrimSpace(storeID)
	if storeID == "" {
		return nil, ErrInvalidInput
	}

	if err := validateCheckoutPetIDs(petIDs); err != nil {
		return nil, err
	}

	petIDs = dedupeStrings(petIDs)
	if len(petIDs) == 0 {
		return nil, ErrInvalidInput
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin checkout transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
		SELECT id::text, store_id, name, species, age, picture_url, description, created_at, purchased_at, deleted_at
		FROM pets
		WHERE id::text = ANY($1)
		  AND store_id = $2
		FOR UPDATE
	`, petIDs, storeID)

	if err != nil {
		return nil, fmt.Errorf("lock checkout pets: %w", err)
	}
	defer rows.Close()

	petsByID := map[string]models.Pet{}

	for rows.Next() {
		var pet models.Pet

		if err := rows.Scan(
			&pet.ID,
			&pet.StoreID,
			&pet.Name,
			&pet.Species,
			&pet.Age,
			&pet.PictureURL,
			&pet.Description,
			&pet.CreatedAt,
			&pet.PurchasedAt,
			&pet.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("scan checkout pet: %w", err)
		}

		petsByID[pet.ID] = pet
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read checkout pets: %w", err)
	}

	unavailablePetNames := make([]string, 0)

	for _, petID := range petIDs {
		pet, ok := petsByID[petID]
		if !ok {
			unavailablePetNames = append(unavailablePetNames, "unknown pet")
			continue
		}

		if pet.PurchasedAt != nil || pet.DeletedAt != nil {
			unavailablePetNames = append(unavailablePetNames, pet.Name)
		}
	}

	if len(unavailablePetNames) > 0 {
		return &models.CheckoutResult{
			PurchasedPets:       []models.Pet{},
			UnavailablePetNames: unavailablePetNames,
		}, nil
	}

	updateRows, err := tx.Query(ctx, `
		UPDATE pets
		SET purchased_at = NOW()
		WHERE id::text = ANY($1)
		  AND store_id = $2
		  AND purchased_at IS NULL
		  AND deleted_at IS NULL
		RETURNING id::text, store_id, name, species, age, picture_url, description, created_at, purchased_at, deleted_at
	`, petIDs, storeID)

	if err != nil {
		return nil, fmt.Errorf("checkout update pets: %w", err)
	}
	defer updateRows.Close()

	purchasedPets := make([]models.Pet, 0, len(petIDs))

	for updateRows.Next() {
		var pet models.Pet

		if err := updateRows.Scan(
			&pet.ID,
			&pet.StoreID,
			&pet.Name,
			&pet.Species,
			&pet.Age,
			&pet.PictureURL,
			&pet.Description,
			&pet.CreatedAt,
			&pet.PurchasedAt,
			&pet.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("scan purchased checkout pet: %w", err)
		}

		purchasedPets = append(purchasedPets, pet)
	}

	if err := updateRows.Err(); err != nil {
		return nil, fmt.Errorf("read purchased checkout pets: %w", err)
	}

	if len(purchasedPets) != len(petIDs) {
		return &models.CheckoutResult{
			PurchasedPets:       []models.Pet{},
			UnavailablePetNames: []string{"one or more pets"},
		}, nil
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit checkout transaction: %w", err)
	}

	return &models.CheckoutResult{
		PurchasedPets:       purchasedPets,
		UnavailablePetNames: []string{},
	}, nil
}

func (s *PetStore) listPets(ctx context.Context, query string, args ...any) ([]models.Pet, error) {
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list pets: %w", err)
	}
	defer rows.Close()

	pets := []models.Pet{}

	for rows.Next() {
		var pet models.Pet

		if err := rows.Scan(
			&pet.ID,
			&pet.StoreID,
			&pet.Name,
			&pet.Species,
			&pet.Age,
			&pet.PictureURL,
			&pet.Description,
			&pet.CreatedAt,
			&pet.PurchasedAt,
			&pet.DeletedAt,
		); err != nil {
			return nil, fmt.Errorf("scan pet: %w", err)
		}

		pets = append(pets, pet)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read pets: %w", err)
	}

	return pets, nil
}

func (s *PetStore) PublicStores(ctx context.Context) ([]models.Store, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, created_at
		FROM stores
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list stores: %w", err)
	}
	defer rows.Close()

	stores := []models.Store{}

	for rows.Next() {
		var store models.Store

		if err := rows.Scan(
			&store.ID,
			&store.Name,
			&store.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan store: %w", err)
		}

		stores = append(stores, store)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read stores: %w", err)
	}

	return stores, nil
}