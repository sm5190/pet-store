package auth

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pet-store/backend/internal/store"
)

type fakeUserStore struct {
	user *store.User
	err  error
}

func (f *fakeUserStore) Authenticate(ctx context.Context, username, password string) (*store.User, error) {
	if f.err != nil {
		return nil, f.err
	}

	return f.user, nil
}

func TestMiddlewareAllowsSignupCustomerWithoutBasicAuth(t *testing.T) {
	userStore := &fakeUserStore{
		err: errors.New("should not authenticate signup"),
	}

	nextCalled := false

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
		w.WriteHeader(http.StatusOK)
	})

	handler := Middleware(userStore, next)

	body := `{"query":"mutation { signupCustomer(input: { username: \"customer3\", password: \"customer3pass\" }) { success message } }"}`

	req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if !nextCalled {
		t.Fatal("expected next handler to be called for signupCustomer")
	}

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
}

func TestMiddlewareAllowsPublicStoresWithoutBasicAuth(t *testing.T) {
	userStore := &fakeUserStore{
		err: errors.New("should not authenticate publicStores"),
	}

	nextCalled := false

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
		w.WriteHeader(http.StatusOK)
	})

	handler := Middleware(userStore, next)

	body := `{"query":"query { publicStores { id name createdAt } }"}`

	req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if !nextCalled {
		t.Fatal("expected next handler to be called for publicStores")
	}

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
}

func TestMiddlewareAllowsPublicStorePetsWithoutBasicAuth(t *testing.T) {
	userStore := &fakeUserStore{
		err: errors.New("should not authenticate publicStorePets"),
	}

	nextCalled := false

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
		w.WriteHeader(http.StatusOK)
	})

	handler := Middleware(userStore, next)

	body := `{"query":"query { publicStorePets(storeId: \"store_1\") { id name storeId } }"}`

	req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if !nextCalled {
		t.Fatal("expected next handler to be called for publicStorePets")
	}

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
}

func TestMiddlewareRejectsMissingBasicAuth(t *testing.T) {
	userStore := &fakeUserStore{
		user: &store.User{
			Username: "customer1",
			Role:     store.RoleCustomer,
			StoreID:  "GLOBAL",
		},
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("next handler should not be called")
	})

	handler := Middleware(userStore, next)

	body := `{"query":"query { storePets(storeId: \"store_1\") { id name } }"}`

	req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", rec.Code)
	}

	if got := rec.Header().Get("WWW-Authenticate"); got == "" {
		t.Fatal("expected WWW-Authenticate header to be set")
	}
}

func TestMiddlewareRejectsInvalidBasicAuth(t *testing.T) {
	userStore := &fakeUserStore{
		err: errors.New("invalid username or password"),
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("next handler should not be called")
	})

	handler := Middleware(userStore, next)

	body := `{"query":"query { storePets(storeId: \"store_1\") { id name } }"}`

	req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth("customer1", "wrongpass")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status 401, got %d", rec.Code)
	}
}

func TestMiddlewareAddsAuthenticatedUserToContext(t *testing.T) {
	expectedUser := &store.User{
		Username: "customer1",
		Role:     store.RoleCustomer,
		StoreID:  "GLOBAL",
	}

	userStore := &fakeUserStore{
		user: expectedUser,
	}

	nextCalled := false

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true

		user, ok := UserFromContext(r.Context())
		if !ok {
			t.Fatal("expected authenticated user in context")
		}

		if user.Username != expectedUser.Username {
			t.Fatalf("expected username %q, got %q", expectedUser.Username, user.Username)
		}

		if user.Role != store.RoleCustomer {
			t.Fatalf("expected role CUSTOMER, got %q", user.Role)
		}

		if user.StoreID != "GLOBAL" {
			t.Fatalf("expected GLOBAL, got %q", user.StoreID)
		}

		w.WriteHeader(http.StatusOK)
	})

	handler := Middleware(userStore, next)

	body := `{"query":"query { storePets(storeId: \"store_1\") { id name } }"}`

	req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth("customer1", "customer1pass")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if !nextCalled {
		t.Fatal("expected next handler to be called")
	}

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
}

func TestRequireMerchant(t *testing.T) {
	ctx := context.WithValue(context.Background(), authenticatedUserKey, &store.User{
		Username: "merchant1",
		Role:     store.RoleMerchant,
		StoreID:  "GLOBAL",
	})

	user, ok := RequireMerchant(ctx)
	if !ok {
		t.Fatal("expected merchant role to be accepted")
	}

	if user.Username != "merchant1" {
		t.Fatalf("expected merchant1, got %q", user.Username)
	}
}

func TestRequireMerchantRejectsCustomer(t *testing.T) {
	ctx := context.WithValue(context.Background(), authenticatedUserKey, &store.User{
		Username: "customer1",
		Role:     store.RoleCustomer,
		StoreID:  "GLOBAL",
	})

	_, ok := RequireMerchant(ctx)
	if ok {
		t.Fatal("expected customer role to be rejected by RequireMerchant")
	}
}

func TestRequireCustomer(t *testing.T) {
	ctx := context.WithValue(context.Background(), authenticatedUserKey, &store.User{
		Username: "customer1",
		Role:     store.RoleCustomer,
		StoreID:  "GLOBAL",
	})

	user, ok := RequireCustomer(ctx)
	if !ok {
		t.Fatal("expected customer role to be accepted")
	}

	if user.Username != "customer1" {
		t.Fatalf("expected customer1, got %q", user.Username)
	}
}

func TestRequireCustomerRejectsMerchant(t *testing.T) {
	ctx := context.WithValue(context.Background(), authenticatedUserKey, &store.User{
		Username: "merchant1",
		Role:     store.RoleMerchant,
		StoreID:  "GLOBAL",
	})

	_, ok := RequireCustomer(ctx)
	if ok {
		t.Fatal("expected merchant role to be rejected by RequireCustomer")
	}
}

func TestPublicGraphQLDetectionRestoresRequestBody(t *testing.T) {
	body := `{"query":"query { publicStores { id name createdAt } }"}`

	req := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	isPublic, err := isPublicGraphQLRequest(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !isPublic {
		t.Fatal("expected publicStores request to be detected as public")
	}

	restoredBody, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatalf("expected body to be restored, got error: %v", err)
	}

	if string(restoredBody) != body {
		t.Fatalf("expected restored body %q, got %q", body, string(restoredBody))
	}
}