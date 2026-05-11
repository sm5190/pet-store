//go:build integration

package store

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pet-store/backend/internal/db"
)

func setupUserStoreTest(t *testing.T) (*UserStore, string) {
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

	if err := db.RunMigrations(context.Background(), pool, findMigrationsPath(t)); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	username := uniqueTestUsername(t)

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()

		_, _ = pool.Exec(cleanupCtx, "DELETE FROM merchant_stores WHERE merchant_username = $1", username)
		_, _ = pool.Exec(cleanupCtx, "DELETE FROM users WHERE username = $1", username)
	})

	return NewUserStore(pool), username
}

func findMigrationsPath(t *testing.T) string {
	t.Helper()

	candidates := []string{
		"migrations",
		"../../migrations",
	}

	for _, candidate := range candidates {
		if _, err := os.Stat(filepath.Join(candidate)); err == nil {
			return candidate
		}
	}

	t.Fatal("could not find migrations directory")
	return ""
}

func uniqueTestUsername(t *testing.T) string {
	t.Helper()

	cleanName := strings.NewReplacer(
		"/", "_",
		" ", "_",
		"-", "_",
	).Replace(t.Name())

	return fmt.Sprintf("test_%s_%d", cleanName, time.Now().UnixNano())
}

func TestAddMerchantToStoreAndMerchantCanAccessStore(t *testing.T) {
	userStore, username := setupUserStoreTest(t)

	ctx := context.Background()

	_, err := userStore.CreateUser(ctx, username, "merchantpass", RoleMerchant, "GLOBAL")
	if err != nil {
		t.Fatalf("create merchant user: %v", err)
	}

	if err := userStore.AddMerchantToStore(ctx, username, "store_1"); err != nil {
		t.Fatalf("add merchant to store: %v", err)
	}

	canAccess, err := userStore.MerchantCanAccessStore(ctx, username, "store_1")
	if err != nil {
		t.Fatalf("check merchant store access: %v", err)
	}

	if !canAccess {
		t.Fatal("expected merchant to access store_1")
	}
}

func TestMerchantCanAccessStoreReturnsFalseForUnassignedStore(t *testing.T) {
	userStore, username := setupUserStoreTest(t)

	ctx := context.Background()

	_, err := userStore.CreateUser(ctx, username, "merchantpass", RoleMerchant, "GLOBAL")
	if err != nil {
		t.Fatalf("create merchant user: %v", err)
	}

	if err := userStore.AddMerchantToStore(ctx, username, "store_1"); err != nil {
		t.Fatalf("add merchant to store: %v", err)
	}

	canAccess, err := userStore.MerchantCanAccessStore(ctx, username, "store_3")
	if err != nil {
		t.Fatalf("check merchant store access: %v", err)
	}

	if canAccess {
		t.Fatal("expected merchant to be denied access to unassigned store_3")
	}
}

func TestAddMerchantToStoreDuplicateAssignmentDoesNotError(t *testing.T) {
	userStore, username := setupUserStoreTest(t)

	ctx := context.Background()

	_, err := userStore.CreateUser(ctx, username, "merchantpass", RoleMerchant, "GLOBAL")
	if err != nil {
		t.Fatalf("create merchant user: %v", err)
	}

	if err := userStore.AddMerchantToStore(ctx, username, "store_1"); err != nil {
		t.Fatalf("first merchant store assignment failed: %v", err)
	}

	if err := userStore.AddMerchantToStore(ctx, username, "store_1"); err != nil {
		t.Fatalf("duplicate merchant store assignment should not fail: %v", err)
	}

	canAccess, err := userStore.MerchantCanAccessStore(ctx, username, "store_1")
	if err != nil {
		t.Fatalf("check merchant store access: %v", err)
	}

	if !canAccess {
		t.Fatal("expected merchant to access store_1 after duplicate assignment")
	}
}

func TestMerchantCanAccessStoreReturnsFalseForUnknownMerchant(t *testing.T) {
	userStore, _ := setupUserStoreTest(t)

	canAccess, err := userStore.MerchantCanAccessStore(context.Background(), "missing-merchant", "store_1")
	if err != nil {
		t.Fatalf("check missing merchant access: %v", err)
	}

	if canAccess {
		t.Fatal("expected missing merchant to be denied access")
	}
}
