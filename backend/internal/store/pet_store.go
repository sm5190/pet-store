package store

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"pet-store/backend/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrPetNotFound       = errors.New("pet not found")
	ErrPetUnavailable    = errors.New("pet is no longer available")
	ErrInvalidInput      = errors.New("invalid input")
	ErrCannotRemoveSold  = errors.New("cannot remove a pet that has already been purchased")
	ErrCannotRemoveStore = errors.New("cannot remove pet from another store")
)

const (
	maxPetNameLength        = 80
	maxPetDescriptionLength = 1000
	maxCartSize             = 50
	maxPetAge               = 100
)

type PetStore struct {
	db *pgxpool.Pool
}

func NewPetStore(db *pgxpool.Pool) *PetStore {
	return &PetStore{db: db}
}

func (s *PetStore) CreatePet(ctx context.Context, storeID string, input models.CreatePetInput) (*models.Pet, error) {
	if err := validateCreatePetInput(input); err != nil {
		return nil, err
	}

	id := uuid.New().String()

	row := s.db.QueryRow(ctx, `
		INSERT INTO pets (
			id, store_id, name, species, age, picture_url, description
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, store_id, name, species, age, picture_url, description, created_at, purchased_at, deleted_at
	`,
		id,
		storeID,
		strings.TrimSpace(input.Name),
		string(input.Species),
		input.Age,
		strings.TrimSpace(input.PictureURL),
		strings.TrimSpace(input.Description),
	)

	pet, err := scanPet(row)
	if err != nil {
		return nil, fmt.Errorf("create pet: %w", err)
	}

	return pet, nil
}

func (s *PetStore) RemovePet(ctx context.Context, storeID string, petID string) error {
	if strings.TrimSpace(petID) == "" {
		return fmt.Errorf("%w: pet id is required", ErrInvalidInput)
	}

	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin remove pet tx: %w", err)
	}
	defer rollback(ctx, tx)

	var existingStoreID string
	var purchasedAt *time.Time
	var deletedAt *time.Time

	err = tx.QueryRow(ctx, `
		SELECT store_id, purchased_at, deleted_at
		FROM pets
		WHERE id = $1
		FOR UPDATE
	`, petID).Scan(&existingStoreID, &purchasedAt, &deletedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrPetNotFound
	}
	if err != nil {
		return fmt.Errorf("load pet for remove: %w", err)
	}

	if existingStoreID != storeID {
		return ErrCannotRemoveStore
	}
	if purchasedAt != nil {
		return ErrCannotRemoveSold
	}
	if deletedAt != nil {
		return ErrPetNotFound
	}

	_, err = tx.Exec(ctx, `
		UPDATE pets
		SET deleted_at = NOW()
		WHERE id = $1
	`, petID)
	if err != nil {
		return fmt.Errorf("soft delete pet: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit remove pet tx: %w", err)
	}

	return nil
}

func (s *PetStore) AvailablePets(ctx context.Context, storeID string) ([]models.Pet, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, store_id, name, species, age, picture_url, description, created_at, purchased_at, deleted_at
		FROM pets
		WHERE store_id = $1
		  AND purchased_at IS NULL
		  AND deleted_at IS NULL
		ORDER BY created_at DESC
	`, storeID)
	if err != nil {
		return nil, fmt.Errorf("query available pets: %w", err)
	}
	defer rows.Close()

	return scanPets(rows)
}

func (s *PetStore) SoldPets(ctx context.Context, storeID string, startDate time.Time, endDate time.Time) ([]models.Pet, error) {
	if endDate.Before(startDate) {
		return nil, fmt.Errorf("%w: end date must be after start date", ErrInvalidInput)
	}

	rows, err := s.db.Query(ctx, `
		SELECT id, store_id, name, species, age, picture_url, description, created_at, purchased_at, deleted_at
		FROM pets
		WHERE store_id = $1
		  AND purchased_at IS NOT NULL
		  AND purchased_at >= $2
		  AND purchased_at <= $3
		  AND deleted_at IS NULL
		ORDER BY purchased_at DESC
	`, storeID, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("query sold pets: %w", err)
	}
	defer rows.Close()

	return scanPets(rows)
}

func (s *PetStore) StorePets(ctx context.Context, storeID string) ([]models.Pet, error) {
	if strings.TrimSpace(storeID) == "" {
		return nil, fmt.Errorf("%w: store id is required", ErrInvalidInput)
	}

	rows, err := s.db.Query(ctx, `
		SELECT id, store_id, name, species, age, picture_url, description, created_at, purchased_at, deleted_at
		FROM pets
		WHERE store_id = $1
		  AND purchased_at IS NULL
		  AND deleted_at IS NULL
		ORDER BY created_at DESC
	`, storeID)
	if err != nil {
		return nil, fmt.Errorf("query customer store pets: %w", err)
	}
	defer rows.Close()

	return scanPets(rows)
}

func (s *PetStore) PurchasePet(ctx context.Context, petID string) (*models.Pet, error) {
	if strings.TrimSpace(petID) == "" {
		return nil, fmt.Errorf("%w: pet id is required", ErrInvalidInput)
	}

	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("begin purchase tx: %w", err)
	}
	defer rollback(ctx, tx)

	var pet models.Pet

	err = tx.QueryRow(ctx, `
		SELECT id, store_id, name, species, age, picture_url, description, created_at, purchased_at, deleted_at
		FROM pets
		WHERE id = $1
		FOR UPDATE
	`, petID).Scan(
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
		return nil, ErrPetNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("load pet for purchase: %w", err)
	}

	if pet.DeletedAt != nil || pet.PurchasedAt != nil {
		return nil, ErrPetUnavailable
	}

	err = tx.QueryRow(ctx, `
		UPDATE pets
		SET purchased_at = NOW()
		WHERE id = $1
		  AND purchased_at IS NULL
		  AND deleted_at IS NULL
		RETURNING id, store_id, name, species, age, picture_url, description, created_at, purchased_at, deleted_at
	`, petID).Scan(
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
		return nil, fmt.Errorf("mark pet purchased: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit purchase tx: %w", err)
	}

	return &pet, nil
}

func (s *PetStore) CheckoutCart(ctx context.Context, petIDs []string) (*models.CheckoutResult, error) {
	if err := validateCheckoutPetIDs(petIDs); err != nil {
		return nil, err
	}

	uniqueIDs := dedupeStrings(petIDs)

	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("begin checkout tx: %w", err)
	}
	defer rollback(ctx, tx)

	rows, err := tx.Query(ctx, `
		SELECT id, store_id, name, species, age, picture_url, description, created_at, purchased_at, deleted_at
		FROM pets
		WHERE id = ANY($1)
		ORDER BY id
		FOR UPDATE
	`, uniqueIDs)
	if err != nil {
		return nil, fmt.Errorf("lock checkout pets: %w", err)
	}
	defer rows.Close()

	pets, err := scanPets(rows)
	if err != nil {
		return nil, err
	}

	foundByID := make(map[string]models.Pet, len(pets))
	for _, pet := range pets {
		foundByID[pet.ID] = pet
	}

	unavailableNames := make([]string, 0)
	purchasableIDs := make([]string, 0)

	for _, id := range uniqueIDs {
		pet, ok := foundByID[id]
		if !ok {
			unavailableNames = append(unavailableNames, "unknown pet "+id)
			continue
		}

		if pet.PurchasedAt != nil || pet.DeletedAt != nil {
			unavailableNames = append(unavailableNames, pet.Name)
			continue
		}

		purchasableIDs = append(purchasableIDs, pet.ID)
	}

	if len(unavailableNames) > 0 {
		return &models.CheckoutResult{
			PurchasedPets:       []models.Pet{},
			UnavailablePetNames: unavailableNames,
		}, nil
	}

	rows, err = tx.Query(ctx, `
		UPDATE pets
		SET purchased_at = NOW()
		WHERE id = ANY($1)
		  AND purchased_at IS NULL
		  AND deleted_at IS NULL
		RETURNING id, store_id, name, species, age, picture_url, description, created_at, purchased_at, deleted_at
	`, purchasableIDs)
	if err != nil {
		return nil, fmt.Errorf("purchase checkout pets: %w", err)
	}
	defer rows.Close()

	purchasedPets, err := scanPets(rows)
	if err != nil {
		return nil, err
	}

	if len(purchasedPets) != len(purchasableIDs) {
		return &models.CheckoutResult{
			PurchasedPets:       []models.Pet{},
			UnavailablePetNames: []string{"one or more pets are no longer available"},
		}, nil
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit checkout tx: %w", err)
	}

	return &models.CheckoutResult{
		PurchasedPets:       purchasedPets,
		UnavailablePetNames: []string{},
	}, nil
}

type petScanner interface {
	Scan(dest ...any) error
}

func scanPet(row petScanner) (*models.Pet, error) {
	var pet models.Pet
	err := row.Scan(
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
		return nil, err
	}

	return &pet, nil
}

func scanPets(rows pgx.Rows) ([]models.Pet, error) {
	pets := make([]models.Pet, 0)

	for rows.Next() {
		pet, err := scanPet(rows)
		if err != nil {
			return nil, fmt.Errorf("scan pet: %w", err)
		}
		pets = append(pets, *pet)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate pets: %w", err)
	}

	return pets, nil
}

func validateCreatePetInput(input models.CreatePetInput) error {
	name := strings.TrimSpace(input.Name)
	description := strings.TrimSpace(input.Description)
	pictureURL := strings.TrimSpace(input.PictureURL)

	if name == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidInput)
	}
	if len(name) > maxPetNameLength {
		return fmt.Errorf("%w: name must be at most %d characters", ErrInvalidInput, maxPetNameLength)
	}
	if input.Species != models.SpeciesCat && input.Species != models.SpeciesDog && input.Species != models.SpeciesFrog {
		return fmt.Errorf("%w: species must be CAT, DOG, or FROG", ErrInvalidInput)
	}
	if input.Age < 0 || input.Age > maxPetAge {
		return fmt.Errorf("%w: age must be between 0 and %d", ErrInvalidInput, maxPetAge)
	}
	if pictureURL == "" {
		return fmt.Errorf("%w: pictureUrl is required", ErrInvalidInput)
	}
	if !isHTTPURL(pictureURL) {
		return fmt.Errorf("%w: pictureUrl must be a valid http or https URL", ErrInvalidInput)
	}
	if description == "" {
		return fmt.Errorf("%w: description is required", ErrInvalidInput)
	}
	if len(description) > maxPetDescriptionLength {
		return fmt.Errorf("%w: description must be at most %d characters", ErrInvalidInput, maxPetDescriptionLength)
	}

	return nil
}

func validateCheckoutPetIDs(petIDs []string) error {
	if len(petIDs) == 0 {
		return fmt.Errorf("%w: cart must contain at least one pet", ErrInvalidInput)
	}

	if len(petIDs) > maxCartSize {
		return fmt.Errorf("%w: cart cannot contain more than %d pets", ErrInvalidInput, maxCartSize)
	}

	for _, id := range petIDs {
		if strings.TrimSpace(id) == "" {
			return fmt.Errorf("%w: pet id cannot be blank", ErrInvalidInput)
		}
	}

	return nil
}

func isHTTPURL(rawURL string) bool {
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return false
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}

	return parsed.Host != ""
}

func dedupeStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))

	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		result = append(result, trimmed)
	}

	return result
}

func rollback(ctx context.Context, tx pgx.Tx) {
	_ = tx.Rollback(ctx)
}
