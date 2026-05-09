package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"pet-store/backend/graph"
	"pet-store/backend/internal/auth"
	"pet-store/backend/internal/config"
	"pet-store/backend/internal/db"
	"pet-store/backend/internal/store"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer pool.Close()

	if err := db.RunMigrations(context.Background(), pool, "migrations"); err != nil {
		log.Fatalf("database migration failed: %v", err)
	}

	petStore := store.NewPetStore(pool)

	srv := handler.NewDefaultServer(graph.NewExecutableSchema(graph.Config{
		Resolvers: &graph.Resolver{
			PetStore: petStore,
		},
	}))

	credentials := auth.LoadCredentialsFromEnv()

	http.Handle("/", auth.Middleware(credentials, playground.Handler("Pet Store GraphQL", "/query")))
	http.Handle("/query", auth.Middleware(credentials, srv))

	log.Printf("GraphQL server running at http://localhost:%s/", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, nil))
}
