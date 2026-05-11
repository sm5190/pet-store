package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"pet-store/backend/internal/store"
)

type UserAuthenticator interface {
	Authenticate(ctx context.Context, username, password string) (*store.User, error)
}

type contextKey string

const authenticatedUserKey contextKey = "authenticatedUser"

type graphQLRequest struct {
	Query string `json:"query"`
}

func Middleware(userStore UserAuthenticator, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}

		isPublicRequest, err := isPublicGraphQLRequest(r)
		if err != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		if isPublicRequest {
			next.ServeHTTP(w, r)
			return
		}

		username, password, ok := r.BasicAuth()
		if !ok {
			writeUnauthorized(w)
			return
		}

		user, err := userStore.Authenticate(r.Context(), username, password)
		if err != nil {
			writeUnauthorized(w)
			return
		}

		ctx := context.WithValue(r.Context(), authenticatedUserKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func UserFromContext(ctx context.Context) (*store.User, bool) {
	user, ok := ctx.Value(authenticatedUserKey).(*store.User)
	return user, ok
}

func RequireMerchant(ctx context.Context) (*store.User, bool) {
	user, ok := UserFromContext(ctx)
	if !ok {
		return nil, false
	}

	if user.Role != store.RoleMerchant {
		return nil, false
	}

	return user, true
}

func RequireCustomer(ctx context.Context) (*store.User, bool) {
	user, ok := UserFromContext(ctx)
	if !ok {
		return nil, false
	}

	if user.Role != store.RoleCustomer {
		return nil, false
	}

	return user, true
}

func isPublicGraphQLRequest(r *http.Request) (bool, error) {
	if r.Method != http.MethodPost {
		return false, nil
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		return false, err
	}

	r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	var body graphQLRequest
	if err := json.Unmarshal(bodyBytes, &body); err != nil {
		return false, nil
	}

	return strings.Contains(body.Query, "signupCustomer") ||
		strings.Contains(body.Query, "publicStores") ||
		strings.Contains(body.Query, "publicStorePets"), nil
}
func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", `Basic realm="Pet Store"`)
	http.Error(w, "unauthorized", http.StatusUnauthorized)
}