package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMiddlewareAcceptsValidCredentials(t *testing.T) {
	credentials := []Credential{
		{
			Username: "merchant1",
			Password: "merchant1pass",
			Role:     RoleMerchant,
			StoreID:  "store_1",
		},
	}

	nextCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true

		principal, ok := FromContext(r.Context())
		if !ok {
			t.Fatalf("expected principal in context")
		}

		if principal.Username != "merchant1" || principal.Role != RoleMerchant || principal.StoreID != "store_1" {
			t.Fatalf("unexpected principal: %+v", principal)
		}

		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodPost, "/query", nil)
	req.SetBasicAuth("merchant1", "merchant1pass")

	rec := httptest.NewRecorder()

	Middleware(credentials, next).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	if !nextCalled {
		t.Fatalf("expected next handler to be called")
	}
}

func TestMiddlewareRejectsInvalidCredentials(t *testing.T) {
	credentials := []Credential{
		{
			Username: "merchant1",
			Password: "merchant1pass",
			Role:     RoleMerchant,
			StoreID:  "store_1",
		},
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("next should not be called")
	})

	req := httptest.NewRequest(http.MethodPost, "/query", nil)
	req.SetBasicAuth("merchant1", "wrong-password")

	rec := httptest.NewRecorder()

	Middleware(credentials, next).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestRequireMerchantRejectsCustomer(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/query", nil)
	req.SetBasicAuth("customer1", "customer1pass")

	credentials := []Credential{
		{
			Username: "customer1",
			Password: "customer1pass",
			Role:     RoleCustomer,
		},
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := RequireMerchant(r.Context()); err == nil {
			t.Fatalf("expected customer to be rejected by RequireMerchant")
		}
	})

	Middleware(credentials, next).ServeHTTP(httptest.NewRecorder(), req)
}
