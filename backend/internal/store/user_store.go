package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type UserRole string

const (
	RoleMerchant UserRole = "MERCHANT"
	RoleCustomer UserRole = "CUSTOMER"
)

type User struct {
	ID           string
	Username     string
	PasswordHash string
	Role         UserRole
	StoreID      string
}

type UserStore struct {
	pool *pgxpool.Pool
}

func NewUserStore(pool *pgxpool.Pool) *UserStore {
	return &UserStore{pool: pool}
}

func (s *UserStore) CreateUser(ctx context.Context, username, password string, role UserRole, storeID string) (*User, error) {
	username = strings.TrimSpace(username)
	storeID = strings.TrimSpace(storeID)

	if username == "" {
		return nil, errors.New("username is required")
	}

	if password == "" {
		return nil, errors.New("password is required")
	}

	if len(password) < 6 {
		return nil, errors.New("password must be at least 6 characters")
	}

	if role != RoleMerchant && role != RoleCustomer {
		return nil, errors.New("invalid user role")
	}

	if storeID == "" {
		return nil, errors.New("store ID is required")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &User{}

	err = s.pool.QueryRow(ctx, `
		INSERT INTO users (username, password_hash, role, store_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id, username, password_hash, role, store_id
	`, username, string(passwordHash), string(role), storeID).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.Role,
		&user.StoreID,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, errors.New("username is already taken")
		}

		return nil, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

func (s *UserStore) CreateCustomer(ctx context.Context, username, password string) (*User, error) {
	return s.CreateUser(ctx, username, password, RoleCustomer, "GLOBAL")
}

func (s *UserStore) Authenticate(ctx context.Context, username, password string) (*User, error) {
	username = strings.TrimSpace(username)

	if username == "" || password == "" {
		return nil, errors.New("invalid username or password")
	}

	user := &User{}

	err := s.pool.QueryRow(ctx, `
		SELECT id, username, password_hash, role, store_id
		FROM users
		WHERE username = $1
	`, username).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.Role,
		&user.StoreID,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("invalid username or password")
	}

	if err != nil {
		return nil, fmt.Errorf("authenticate user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, errors.New("invalid username or password")
	}

	return user, nil
}

func (s *UserStore) AddMerchantToStore(ctx context.Context, username string, storeID string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO merchant_stores (merchant_username, store_id)
		VALUES ($1, $2)
		ON CONFLICT (merchant_username, store_id) DO NOTHING
	`, username, storeID)

	return err
}

func (s *UserStore) MerchantCanAccessStore(ctx context.Context, username string, storeID string) (bool, error) {
	var exists bool

	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM merchant_stores
			WHERE merchant_username = $1
			  AND store_id = $2
		)
	`, username, storeID).Scan(&exists)

	if err != nil {
		return false, err
	}

	return exists, nil
}