package auth

import (
	"context"
	"crypto/subtle"
	"net/http"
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

type contextKey string

const principalKey contextKey = "principal"

type Credential struct {
	Username string
	Password string
	Role     Role
	StoreID  string
}

var credentials = []Credential{
	{
		Username: "merchant1",
		Password: "merchant1pass",
		Role:     RoleMerchant,
		StoreID:  "store_1",
	},
	{
		Username: "merchant2",
		Password: "merchant2pass",
		Role:     RoleMerchant,
		StoreID:  "store_2",
	},
	{
		Username: "customer1",
		Password: "customer1pass",
		Role:     RoleCustomer,
		StoreID:  "",
	},
}

func Middleware(next http.Handler) http.Handler {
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