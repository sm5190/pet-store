package models

import "time"

type Species string

const (
	SpeciesCat  Species = "CAT"
	SpeciesDog  Species = "DOG"
	SpeciesFrog Species = "FROG"
)

type Pet struct {
	ID          string
	StoreID     string
	Name        string
	Species     Species
	Age         int
	PictureURL  string
	Description string
	CreatedAt   time.Time
	PurchasedAt *time.Time
	DeletedAt   *time.Time
}

type CreatePetInput struct {
	Name        string
	Species     Species
	Age         int
	PictureURL  string
	Description string
}

type CheckoutResult struct {
	PurchasedPets       []Pet
	UnavailablePetNames []string
}
type Store struct {
	ID        string
	Name      string
	CreatedAt time.Time
}