package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"os"
)

type Role string

const (
	RoleMerchant Role = "MERCHANT"
	RoleCustomer Role = "CUSTOMER"
)

type Principal struct {
	Username string
	Role     Role
	StoreID  string
}

type Credential struct {
	Username string
	Password string
	Role     Role
	StoreID  string
}

type contextKey string

const principalKey contextKey = "principal"

func LoadCredentialsFromEnv() []Credential {
	return []Credential{
		{
			Username: getEnv("MERCHANT1_USERNAME", "merchant1"),
			Password: getEnv("MERCHANT1_PASSWORD", "merchant1pass"),
			Role:     RoleMerchant,
			StoreID:  getEnv("MERCHANT1_STORE_ID", "store_1"),
		},
		{
			Username: getEnv("MERCHANT2_USERNAME", "merchant2"),
			Password: getEnv("MERCHANT2_PASSWORD", "merchant2pass"),
			Role:     RoleMerchant,
			StoreID:  getEnv("MERCHANT2_STORE_ID", "store_2"),
		},
		{
			Username: getEnv("CUSTOMER1_USERNAME", "customer1"),
			Password: getEnv("CUSTOMER1_PASSWORD", "customer1pass"),
			Role:     RoleCustomer,
			StoreID:  "",
		},
	}
}

func Middleware(credentials []Credential, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		username, password, ok := r.BasicAuth()
		if !ok {
			unauthorized(w)
			return
		}

		for _, cred := range credentials {
			usernameMatch := subtle.ConstantTimeCompare([]byte(username), []byte(cred.Username)) == 1
			passwordMatch := subtle.ConstantTimeCompare([]byte(password), []byte(cred.Password)) == 1

			if usernameMatch && passwordMatch {
				principal := &Principal{
					Username: cred.Username,
					Role:     cred.Role,
					StoreID:  cred.StoreID,
				}

				ctx := context.WithValue(r.Context(), principalKey, principal)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}
		}

		unauthorized(w)
	})
}

func FromContext(ctx context.Context) (*Principal, bool) {
	principal, ok := ctx.Value(principalKey).(*Principal)
	return principal, ok
}

func RequireMerchant(ctx context.Context) (*Principal, error) {
	principal, ok := FromContext(ctx)
	if !ok || principal.Role != RoleMerchant {
		return nil, ErrForbidden
	}
	return principal, nil
}

func RequireCustomer(ctx context.Context) (*Principal, error) {
	principal, ok := FromContext(ctx)
	if !ok || principal.Role != RoleCustomer {
		return nil, ErrForbidden
	}
	return principal, nil
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Basic realm="pet-store"`)
	http.Error(w, "unauthorized", http.StatusUnauthorized)
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

var ErrForbidden = errors.New("forbidden: insufficient permissions")
