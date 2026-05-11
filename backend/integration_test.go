//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"pet-store/backend/graph"
	"pet-store/backend/internal/auth"
	"pet-store/backend/internal/db"
	"pet-store/backend/internal/store"

	"github.com/99designs/gqlgen/graphql/handler"
)

type graphQLResponse struct {
	Data   map[string]any `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

func setupTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://petstore:petstore@localhost:5432/pet_store?sslmode=disable"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := db.Connect(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect test db: %v", err)
	}

	t.Cleanup(func() {
		pool.Close()
	})

	if err := db.RunMigrations(context.Background(), pool, "migrations"); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	if _, err := pool.Exec(context.Background(), "DELETE FROM merchant_stores"); err != nil {
		t.Fatalf("clean merchant_stores table: %v", err)
	}

	if _, err := pool.Exec(context.Background(), "DELETE FROM pets"); err != nil {
		t.Fatalf("clean pets table: %v", err)
	}

	if _, err := pool.Exec(context.Background(), "DELETE FROM users"); err != nil {
		t.Fatalf("clean users table: %v", err)
	}

	petStore := store.NewPetStore(pool)
	userStore := store.NewUserStore(pool)

	seedTestUser(t, userStore, "merchant1", "merchant1pass", store.RoleMerchant, "GLOBAL")
	seedTestUser(t, userStore, "merchant2", "merchant2pass", store.RoleMerchant, "GLOBAL")
	seedTestUser(t, userStore, "customer1", "customer1pass", store.RoleCustomer, "GLOBAL")
	seedTestUser(t, userStore, "customer2", "customer2pass", store.RoleCustomer, "GLOBAL")

	seedTestMerchantStore(t, userStore, "merchant1", "store_1")
	seedTestMerchantStore(t, userStore, "merchant1", "store_2")
	seedTestMerchantStore(t, userStore, "merchant2", "store_2")

	srv := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{
		Resolvers: &graph.Resolver{
			PetStore:  petStore,
			UserStore: userStore,
		},
	}))

	return httptest.NewServer(auth.Middleware(userStore, srv))
}

func seedTestUser(
	t *testing.T,
	userStore *store.UserStore,
	username string,
	password string,
	role store.UserRole,
	storeID string,
) {
	t.Helper()

	_, err := userStore.CreateUser(context.Background(), username, password, role, storeID)
	if err != nil {
		t.Fatalf("seed test user %s: %v", username, err)
	}
}

func seedTestMerchantStore(
	t *testing.T,
	userStore *store.UserStore,
	username string,
	storeID string,
) {
	t.Helper()

	if err := userStore.AddMerchantToStore(context.Background(), username, storeID); err != nil {
		t.Fatalf("seed merchant store %s -> %s: %v", username, storeID, err)
	}
}

func postGraphQL(t *testing.T, serverURL string, username string, password string, query string) graphQLResponse {
	t.Helper()

	body, err := json.Marshal(map[string]string{
		"query": query,
	})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req, err := http.NewRequest(http.MethodPost, serverURL, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	if username != "" || password != "" {
		req.SetBasicAuth(username, password)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post graphql: %v", err)
	}
	defer resp.Body.Close()

	var gqlResp graphQLResponse
	if err := json.NewDecoder(resp.Body).Decode(&gqlResp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	return gqlResp
}

func mustCreatePet(
	t *testing.T,
	serverURL string,
	merchant string,
	password string,
	storeID string,
	name string,
	species string,
) string {
	t.Helper()

	query := fmt.Sprintf(`
		mutation {
			createPet(storeId: "%s", input: {
				name: "%s"
				species: %s
				age: 2
				pictureUrl: "https://example.com/%s.jpg"
				description: "Test pet"
			}) {
				id
				storeId
				name
			}
		}
	`, storeID, name, species, name)

	resp := postGraphQL(t, serverURL, merchant, password, query)
	if len(resp.Errors) > 0 {
		t.Fatalf("create pet errors: %+v", resp.Errors)
	}

	createPet, ok := resp.Data["createPet"].(map[string]any)
	if !ok {
		t.Fatalf("missing createPet response: %+v", resp.Data)
	}

	id, ok := createPet["id"].(string)
	if !ok || id == "" {
		t.Fatalf("missing pet id: %+v", createPet)
	}

	return id
}

func TestPublicStoresDoesNotRequireBasicAuth(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	resp := postGraphQL(t, server.URL, "", "", `
		query {
			publicStores {
				id
				name
				createdAt
			}
		}
	`)

	if len(resp.Errors) > 0 {
		t.Fatalf("expected publicStores without auth, got errors: %+v", resp.Errors)
	}

	stores := resp.Data["publicStores"].([]any)
	if len(stores) < 2 {
		t.Fatalf("expected at least 2 public stores, got %+v", stores)
	}
}

func TestPublicStorePetsDoesNotRequireBasicAuth(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	mustCreatePet(t, server.URL, "merchant1", "merchant1pass", "store_1", "Milo", "CAT")

	resp := postGraphQL(t, server.URL, "", "", `
		query {
			publicStorePets(storeId: "store_1") {
				id
				name
				storeId
			}
		}
	`)

	if len(resp.Errors) > 0 {
		t.Fatalf("expected publicStorePets without auth, got errors: %+v", resp.Errors)
	}

	pets := resp.Data["publicStorePets"].([]any)
	if len(pets) != 1 {
		t.Fatalf("expected 1 public pet, got %+v", pets)
	}
}

func TestMerchantCanCreatePet(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	resp := postGraphQL(t, server.URL, "merchant1", "merchant1pass", `
		mutation {
			createPet(storeId: "store_1", input: {
				name: "Milo"
				species: CAT
				age: 2
				pictureUrl: "https://example.com/milo.jpg"
				description: "A calm cat"
			}) {
				id
				storeId
				name
			}
		}
	`)

	if len(resp.Errors) > 0 {
		t.Fatalf("expected no errors, got %+v", resp.Errors)
	}

	createPet := resp.Data["createPet"].(map[string]any)
	if createPet["storeId"] != "store_1" {
		t.Fatalf("expected store_1, got %+v", createPet["storeId"])
	}
}

func TestMerchantCanAccessAssignedMultipleStores(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	storeOnePetID := mustCreatePet(t, server.URL, "merchant1", "merchant1pass", "store_1", "StoreOnePet", "CAT")
	storeTwoPetID := mustCreatePet(t, server.URL, "merchant1", "merchant1pass", "store_2", "StoreTwoPet", "DOG")

	if storeOnePetID == "" || storeTwoPetID == "" {
		t.Fatalf("expected merchant1 to create pets in both assigned stores")
	}
}

func TestMerchantCannotAccessUnassignedStore(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	resp := postGraphQL(t, server.URL, "merchant2", "merchant2pass", `
		mutation {
			createPet(storeId: "store_1", input: {
				name: "BlockedPet"
				species: CAT
				age: 2
				pictureUrl: "https://example.com/blocked.jpg"
				description: "Should not be created"
			}) {
				id
				name
			}
		}
	`)

	if len(resp.Errors) == 0 {
		t.Fatalf("expected forbidden error for unassigned store")
	}
}

func TestSignupCustomerWorksWithoutBasicAuth(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	resp := postGraphQL(t, server.URL, "", "", `
		mutation {
			signupCustomer(input: {
				username: "newcustomer"
				password: "newcustomerpass"
			}) {
				success
				message
			}
		}
	`)

	if len(resp.Errors) > 0 {
		t.Fatalf("expected no GraphQL errors, got %+v", resp.Errors)
	}

	payload := resp.Data["signupCustomer"].(map[string]any)
	if payload["success"] != true {
		t.Fatalf("expected signup success=true, got %+v", payload)
	}

	storeResp := postGraphQL(t, server.URL, "newcustomer", "newcustomerpass", `
		query {
			storePets(storeId: "store_1") {
				id
				name
			}
		}
	`)

	if len(storeResp.Errors) > 0 {
		t.Fatalf("expected new customer to authenticate, got %+v", storeResp.Errors)
	}
}

func TestCustomerCannotCallMerchantQuery(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	resp := postGraphQL(t, server.URL, "customer1", "customer1pass", `
		query {
			availablePets(storeId: "store_1") {
				id
				name
			}
		}
	`)

	if len(resp.Errors) == 0 {
		t.Fatalf("expected forbidden error")
	}
}

func TestMerchantCannotCallCustomerQuery(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	resp := postGraphQL(t, server.URL, "merchant1", "merchant1pass", `
		query {
			storePets(storeId: "store_1") {
				id
				name
			}
		}
	`)

	if len(resp.Errors) == 0 {
		t.Fatalf("expected forbidden error")
	}
}

func TestGlobalCustomerCanAccessSelectedStores(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	mustCreatePet(t, server.URL, "merchant1", "merchant1pass", "store_1", "StoreOnePet", "CAT")
	mustCreatePet(t, server.URL, "merchant2", "merchant2pass", "store_2", "StoreTwoPet", "DOG")

	storeOneResp := postGraphQL(t, server.URL, "customer1", "customer1pass", `
		query {
			storePets(storeId: "store_1") {
				id
				name
				storeId
			}
		}
	`)

	if len(storeOneResp.Errors) > 0 {
		t.Fatalf("expected customer to access store_1, got %+v", storeOneResp.Errors)
	}

	storeOnePets := storeOneResp.Data["storePets"].([]any)
	if len(storeOnePets) != 1 {
		t.Fatalf("expected 1 pet from store_1, got %+v", storeOnePets)
	}

	storeTwoResp := postGraphQL(t, server.URL, "customer1", "customer1pass", `
		query {
			storePets(storeId: "store_2") {
				id
				name
				storeId
			}
		}
	`)

	if len(storeTwoResp.Errors) > 0 {
		t.Fatalf("expected customer to access store_2, got %+v", storeTwoResp.Errors)
	}

	storeTwoPets := storeTwoResp.Data["storePets"].([]any)
	if len(storeTwoPets) != 1 {
		t.Fatalf("expected 1 pet from store_2, got %+v", storeTwoPets)
	}
}

func TestMerchantCannotRemoveAnotherMerchantPet(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	petID := mustCreatePet(t, server.URL, "merchant1", "merchant1pass", "store_1", "Milo", "CAT")

	resp := postGraphQL(t, server.URL, "merchant2", "merchant2pass", fmt.Sprintf(`
		mutation {
			removePet(storeId: "store_1", id: "%s")
		}
	`, petID))

	if len(resp.Errors) == 0 {
		t.Fatalf("expected cross-store remove error")
	}
}

func TestPurchaseRemovesPetFromAvailableList(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	petID := mustCreatePet(t, server.URL, "merchant1", "merchant1pass", "store_1", "Milo", "CAT")

	purchaseResp := postGraphQL(t, server.URL, "customer1", "customer1pass", fmt.Sprintf(`
		mutation {
			purchasePet(storeId: "store_1", petId: "%s") {
				success
				message
				pet {
					id
					name
					purchasedAt
				}
			}
		}
	`, petID))

	if len(purchaseResp.Errors) > 0 {
		t.Fatalf("purchase errors: %+v", purchaseResp.Errors)
	}

	purchasePet := purchaseResp.Data["purchasePet"].(map[string]any)
	if purchasePet["success"] != true {
		t.Fatalf("expected purchase success=true, got %+v", purchasePet)
	}

	availableResp := postGraphQL(t, server.URL, "merchant1", "merchant1pass", `
		query {
			availablePets(storeId: "store_1") {
				id
				name
			}
		}
	`)

	if len(availableResp.Errors) > 0 {
		t.Fatalf("availablePets errors: %+v", availableResp.Errors)
	}

	availablePets := availableResp.Data["availablePets"].([]any)
	if len(availablePets) != 0 {
		t.Fatalf("expected no available pets, got %+v", availablePets)
	}
}

func TestGlobalCustomerCanPurchaseFromSelectedStore(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	petID := mustCreatePet(t, server.URL, "merchant2", "merchant2pass", "store_2", "OtherStorePet", "DOG")

	purchaseResp := postGraphQL(t, server.URL, "customer1", "customer1pass", fmt.Sprintf(`
		mutation {
			purchasePet(storeId: "store_2", petId: "%s") {
				success
				message
				pet {
					id
					name
					storeId
				}
			}
		}
	`, petID))

	if len(purchaseResp.Errors) > 0 {
		t.Fatalf("expected purchase from selected store, got errors: %+v", purchaseResp.Errors)
	}

	purchasePet := purchaseResp.Data["purchasePet"].(map[string]any)
	if purchasePet["success"] != true {
		t.Fatalf("expected purchase success=true, got %+v", purchasePet)
	}

	pet := purchasePet["pet"].(map[string]any)
	if pet["storeId"] != "store_2" {
		t.Fatalf("expected purchased pet from store_2, got %+v", pet)
	}
}

func TestCustomerCannotPurchasePetWithWrongSelectedStore(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	petID := mustCreatePet(t, server.URL, "merchant2", "merchant2pass", "store_2", "OtherStorePet", "DOG")

	purchaseResp := postGraphQL(t, server.URL, "customer1", "customer1pass", fmt.Sprintf(`
		mutation {
			purchasePet(storeId: "store_1", petId: "%s") {
				success
				message
				pet {
					id
					name
				}
			}
		}
	`, petID))

	if len(purchaseResp.Errors) > 0 {
		t.Fatalf("purchase should return data-level failure, got errors: %+v", purchaseResp.Errors)
	}

	purchasePet := purchaseResp.Data["purchasePet"].(map[string]any)
	if purchasePet["success"] != false {
		t.Fatalf("expected wrong-store purchase success=false, got %+v", purchasePet)
	}
}

func TestCheckoutReturnsUnavailablePetNames(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	lunaID := mustCreatePet(t, server.URL, "merchant1", "merchant1pass", "store_1", "Luna", "CAT")
	ribbitID := mustCreatePet(t, server.URL, "merchant1", "merchant1pass", "store_1", "Ribbit", "FROG")

	firstCheckout := postGraphQL(t, server.URL, "customer1", "customer1pass", fmt.Sprintf(`
		mutation {
			checkoutCart(storeId: "store_1", petIds: ["%s", "%s"]) {
				success
				message
				purchasedPets {
					id
					name
				}
				unavailablePetNames
			}
		}
	`, lunaID, ribbitID))

	if len(firstCheckout.Errors) > 0 {
		t.Fatalf("first checkout errors: %+v", firstCheckout.Errors)
	}

	checkoutCart := firstCheckout.Data["checkoutCart"].(map[string]any)
	if checkoutCart["success"] != true {
		t.Fatalf("expected first checkout success=true, got %+v", checkoutCart)
	}

	secondCheckout := postGraphQL(t, server.URL, "customer1", "customer1pass", fmt.Sprintf(`
		mutation {
			checkoutCart(storeId: "store_1", petIds: ["%s", "%s"]) {
				success
				message
				purchasedPets {
					id
					name
				}
				unavailablePetNames
			}
		}
	`, lunaID, ribbitID))

	if len(secondCheckout.Errors) > 0 {
		t.Fatalf("second checkout should return data-level unavailable names, got errors: %+v", secondCheckout.Errors)
	}

	secondResult := secondCheckout.Data["checkoutCart"].(map[string]any)

	if secondResult["success"] != false {
		t.Fatalf("expected checkout success=false, got %+v", secondResult["success"])
	}

	unavailable := secondResult["unavailablePetNames"].([]any)
	if len(unavailable) != 2 {
		t.Fatalf("expected 2 unavailable pet names, got %+v", unavailable)
	}
}

func TestParallelPurchaseOnlyAllowsOneSuccess(t *testing.T) {
	server := setupTestServer(t)
	defer server.Close()

	petID := mustCreatePet(t, server.URL, "merchant1", "merchant1pass", "store_1", "RaceTest", "DOG")

	var wg sync.WaitGroup
	responses := make([]graphQLResponse, 2)

	for i := 0; i < 2; i++ {
		wg.Add(1)

		go func(index int) {
			defer wg.Done()

			responses[index] = postGraphQL(t, server.URL, "customer1", "customer1pass", fmt.Sprintf(`
				mutation {
					purchasePet(storeId: "store_1", petId: "%s") {
						success
						message
						pet {
							id
							name
							purchasedAt
						}
					}
				}
			`, petID))
		}(i)
	}

	wg.Wait()

	successCount := 0
	failureCount := 0

	for _, resp := range responses {
		if len(resp.Errors) > 0 {
			t.Fatalf("unexpected GraphQL errors: %+v", resp.Errors)
		}

		purchasePet := resp.Data["purchasePet"].(map[string]any)
		success, ok := purchasePet["success"].(bool)
		if !ok {
			t.Fatalf("missing success field: %+v", purchasePet)
		}

		if success {
			successCount++
		} else {
			failureCount++
		}
	}

	if successCount != 1 || failureCount != 1 {
		t.Fatalf("expected one success and one failure, got success=%d failure=%d", successCount, failureCount)
	}
}
