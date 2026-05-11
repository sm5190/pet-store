package store

import (
	"strings"
	"testing"

	"pet-store/backend/internal/models"
)

func TestValidateCreatePetInput(t *testing.T) {
	tests := []struct {
		name    string
		input   models.CreatePetInput
		wantErr bool
	}{
		{
			name: "valid input",
			input: models.CreatePetInput{
				Name:        "Milo",
				Species:     models.SpeciesCat,
				Age:         2,
				PictureURL:  "https://example.com/milo.jpg",
				Description: "A calm cat",
			},
			wantErr: false,
		},
		{
			name: "blank name",
			input: models.CreatePetInput{
				Name:        "   ",
				Species:     models.SpeciesCat,
				Age:         2,
				PictureURL:  "https://example.com/milo.jpg",
				Description: "A calm cat",
			},
			wantErr: true,
		},
		{
			name: "too long name",
			input: models.CreatePetInput{
				Name:        strings.Repeat("a", maxPetNameLength+1),
				Species:     models.SpeciesCat,
				Age:         2,
				PictureURL:  "https://example.com/milo.jpg",
				Description: "A calm cat",
			},
			wantErr: true,
		},
		{
			name: "invalid URL",
			input: models.CreatePetInput{
				Name:        "Milo",
				Species:     models.SpeciesCat,
				Age:         2,
				PictureURL:  "not-a-url",
				Description: "A calm cat",
			},
			wantErr: true,
		},
		{
			name: "unsupported URL scheme",
			input: models.CreatePetInput{
				Name:        "Milo",
				Species:     models.SpeciesCat,
				Age:         2,
				PictureURL:  "ftp://example.com/milo.jpg",
				Description: "A calm cat",
			},
			wantErr: true,
		},
		{
			name: "negative age",
			input: models.CreatePetInput{
				Name:        "Milo",
				Species:     models.SpeciesCat,
				Age:         -1,
				PictureURL:  "https://example.com/milo.jpg",
				Description: "A calm cat",
			},
			wantErr: true,
		},
		{
			name: "age over max",
			input: models.CreatePetInput{
				Name:        "Milo",
				Species:     models.SpeciesCat,
				Age:         maxPetAge + 1,
				PictureURL:  "https://example.com/milo.jpg",
				Description: "A calm cat",
			},
			wantErr: true,
		},
		{
			name: "invalid species",
			input: models.CreatePetInput{
				Name:        "Milo",
				Species:     models.Species("BIRD"),
				Age:         2,
				PictureURL:  "https://example.com/milo.jpg",
				Description: "A calm cat",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateCreatePetInput(tt.input)

			if tt.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}

func TestValidateCheckoutPetIDs(t *testing.T) {
	tests := []struct {
		name    string
		petIDs  []string
		wantErr bool
	}{
		{
			name:    "valid ids",
			petIDs:  []string{"pet-1", "pet-2"},
			wantErr: false,
		},
		{
			name:    "empty cart",
			petIDs:  []string{},
			wantErr: true,
		},
		{
			name:    "blank id",
			petIDs:  []string{"pet-1", "   "},
			wantErr: true,
		},
		{
			name:    "too many ids",
			petIDs:  make([]string, maxCartSize+1),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.name == "too many ids" {
				for i := range tt.petIDs {
					tt.petIDs[i] = "pet"
				}
			}

			err := validateCheckoutPetIDs(tt.petIDs)

			if tt.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}

func TestDedupeStringsTrimsAndDeduplicates(t *testing.T) {
	got := dedupeStrings([]string{" pet-1 ", "pet-1", "pet-2"})

	if len(got) != 2 {
		t.Fatalf("expected 2 unique ids, got %d: %+v", len(got), got)
	}

	if got[0] != "pet-1" || got[1] != "pet-2" {
		t.Fatalf("unexpected dedupe result: %+v", got)
	}
}