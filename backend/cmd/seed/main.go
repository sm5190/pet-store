package main

import (
	"context"
	"log"
	"time"

	"pet-store/backend/internal/config"
	"pet-store/backend/internal/db"
	"pet-store/backend/internal/models"
	"pet-store/backend/internal/store"
)

type seedPet struct {
	StoreID     string
	Name        string
	Species     models.Species
	Age         int
	PictureURL  string
	Description string
}

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer pool.Close()

	if err := db.RunMigrations(context.Background(), pool, "migrations"); err != nil {
		log.Fatalf("database migration failed: %v", err)
	}

	log.Println("clearing existing seed data")

	if _, err := pool.Exec(ctx, "DELETE FROM merchant_stores"); err != nil {
	log.Fatalf("delete merchant_stores failed: %v", err)
	}

	if _, err := pool.Exec(ctx, "DELETE FROM pets"); err != nil {
		log.Fatalf("delete pets failed: %v", err)
	}

	if _, err := pool.Exec(ctx, "DELETE FROM users"); err != nil {
		log.Fatalf("delete users failed: %v", err)
	}

	if _, err := pool.Exec(ctx, `
		INSERT INTO stores (id, name)
		VALUES
			('store_1', 'Pet Store One'),
			('store_2', 'Pet Store Two'),
			('store_3', 'Pet Store Three')
		ON CONFLICT (id) DO NOTHING
	`); err != nil {
		log.Fatalf("seed stores failed: %v", err)
	}

	userStore := store.NewUserStore(pool)
	petStore := store.NewPetStore(pool)

	seedUser(ctx, userStore, "merchant1", "merchant1pass", store.RoleMerchant, "GLOBAL")
	seedUser(ctx, userStore, "merchant2", "merchant2pass", store.RoleMerchant, "GLOBAL")
	seedUser(ctx, userStore, "merchant3", "merchant3pass", store.RoleMerchant, "GLOBAL")

	seedMerchantStore(ctx, userStore, "merchant1", "store_1")
	seedMerchantStore(ctx, userStore, "merchant1", "store_2")
	seedMerchantStore(ctx, userStore, "merchant2", "store_2")
	seedMerchantStore(ctx, userStore, "merchant3", "store_3")

	seedUser(ctx, userStore, "customer1", "customer1pass", store.RoleCustomer, "GLOBAL")
	seedUser(ctx, userStore, "customer2", "customer2pass", store.RoleCustomer, "GLOBAL")

	pets := []seedPet{
		{
			StoreID:     "store_1",
			Name:        "Milo",
			Species:     models.SpeciesCat,
			Age:         2,
			PictureURL:  "https://images.unsplash.com/photo-1514888286974-6c03e2ca1dba?w=900",
			Description: "A gentle orange cat who loves sunny windows and quiet afternoons.",
		},
		{
			StoreID:     "store_1",
			Name:        "Luna",
			Species:     models.SpeciesDog,
			Age:         3,
			PictureURL:  "https://images.unsplash.com/photo-1552053831-71594a27632d?w=900",
			Description: "A loyal golden pup who enjoys long walks and belly rubs.",
		},
		{
			StoreID:     "store_1",
			Name:        "Kiwi",
			Species:     models.SpeciesFrog,
			Age:         1,
			PictureURL:  "https://images.unsplash.com/photo-1551189014-fe516aed0e9e?w=900",
			Description: "A tiny green frog with a calm personality and curious eyes.",
		},
		{
			StoreID:     "store_1",
			Name:        "Bella",
			Species:     models.SpeciesCat,
			Age:         4,
			PictureURL:  "https://images.unsplash.com/photo-1574158622682-e40e69881006?w=900",
			Description: "A graceful cat who enjoys attention but also values independence.",
		},
		{
			StoreID:     "store_1",
			Name:        "Charlie",
			Species:     models.SpeciesDog,
			Age:         5,
			PictureURL:  "https://images.unsplash.com/photo-1587300003388-59208cc962cb?w=900",
			Description: "A cheerful dog with lots of energy and a love for fetch.",
		},
		{
			StoreID:     "store_1",
			Name:        "Pepper",
			Species:     models.SpeciesFrog,
			Age:         2,
			PictureURL:  "https://images.unsplash.com/photo-1520034475321-cbe63696469a?w=900",
			Description: "A bright little frog who likes cozy corners and calm spaces.",
		},
		{
			StoreID:     "store_1",
			Name:        "Nala",
			Species:     models.SpeciesCat,
			Age:         1,
			PictureURL:  "https://images.unsplash.com/photo-1592194996308-7b43878e84a6?w=900",
			Description: "A playful kitten who loves toys, climbing, and exploring everything.",
		},
		{
			StoreID:     "store_1",
			Name:        "Rocky",
			Species:     models.SpeciesDog,
			Age:         6,
			PictureURL:  "https://images.unsplash.com/photo-1543466835-00a7907e9de1?w=900",
			Description: "A confident dog with a protective heart and a soft side.",
		},
		{
			StoreID:     "store_2",
			Name:        "Cleo",
			Species:     models.SpeciesCat,
			Age:         3,
			PictureURL:  "https://images.unsplash.com/photo-1533743983669-94fa5c4338ec?w=900",
			Description: "A sweet cat who loves warm blankets and gentle scratches.",
		},
		{
			StoreID:     "store_2",
			Name:        "Max",
			Species:     models.SpeciesDog,
			Age:         2,
			PictureURL:  "https://images.unsplash.com/photo-1561037404-61cd46aa615b?w=900",
			Description: "A friendly young dog who gets excited about every new person.",
		},
		{
			StoreID:     "store_2",
			Name:        "Sprout",
			Species:     models.SpeciesFrog,
			Age:         2,
			PictureURL:  "https://images.unsplash.com/photo-1544568100-847a948585b9?w=900",
			Description: "A curious frog who brings a tiny bit of rainforest charm.",
		},
		{
			StoreID:     "store_2",
			Name:        "Simba",
			Species:     models.SpeciesCat,
			Age:         5,
			PictureURL:  "https://images.unsplash.com/photo-1495360010541-f48722b34f7d?w=900",
			Description: "A calm senior cat with a royal personality and gentle manners.",
		},

			{
		StoreID:     "store_3",
		Name:        "Daisy",
		Species:     models.SpeciesDog,
		Age:         4,
		PictureURL:  "https://images.unsplash.com/photo-1518717758536-85ae29035b6d?w=900",
		Description: "A loving dog who enjoys companionship and relaxed evening walks.",
	},
	{
		StoreID:     "store_3",
		Name:        "Pickle",
		Species:     models.SpeciesFrog,
		Age:         1,
		PictureURL:  "https://images.unsplash.com/photo-1550853024-fae8cd4be47f?w=900",
		Description: "A tiny frog with a funny name and a peaceful personality.",
	},
	{
		StoreID:     "store_3",
		Name:        "Mocha",
		Species:     models.SpeciesCat,
		Age:         3,
		PictureURL:  "https://images.unsplash.com/photo-1573865526739-10659fec78a5?w=900",
		Description: "A warm and curious cat who loves cozy corners.",
	},
	}

	for _, pet := range pets {
		seedPetRecord(ctx, petStore, pet)
	}

	log.Println("seed complete")
	log.Println("merchant1 / merchant1pass -> store_1")
	log.Println("merchant2 / merchant2pass -> store_2")
	log.Println("customer1 / customer1pass -> global customer")
	log.Println("customer2 / customer2pass -> global customer")
}

func seedMerchantStore(ctx context.Context, userStore *store.UserStore, username string, storeID string) {
	if err := userStore.AddMerchantToStore(ctx, username, storeID); err != nil {
		log.Fatalf("assign merchant %s to store %s failed: %v", username, storeID, err)
	}

	log.Printf("assigned merchant %s to %s", username, storeID)
}

func seedUser(ctx context.Context, userStore *store.UserStore, username string, password string, role store.UserRole, storeID string) {
	_, err := userStore.CreateUser(ctx, username, password, role, storeID)
	if err != nil {
		log.Fatalf("seed user %s failed: %v", username, err)
	}

	log.Printf("created user %s (%s, %s)", username, role, storeID)
}

func seedPetRecord(ctx context.Context, petStore *store.PetStore, pet seedPet) {
	createdPet, err := petStore.CreatePet(ctx, pet.StoreID, models.CreatePetInput{
		Name:        pet.Name,
		Species:     pet.Species,
		Age:         pet.Age,
		PictureURL:  pet.PictureURL,
		Description: pet.Description,
	})
	if err != nil {
		log.Fatalf("seed pet %s failed: %v", pet.Name, err)
	}

	log.Printf("created pet %s (%s, %s)", createdPet.Name, createdPet.Species, createdPet.StoreID)
}