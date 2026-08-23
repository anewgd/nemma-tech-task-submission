package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/anewgd/lostfound/internal/api"
	"github.com/anewgd/lostfound/internal/database"
	"github.com/anewgd/lostfound/internal/matching"
	"github.com/anewgd/lostfound/internal/reports"
	"github.com/anewgd/lostfound/migrations"
	"github.com/anewgd/lostfound/seed"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("startup error: %v", err)
	}
}

func run() error {
	ctx := context.Background()

	// Configuration from environment.
	databaseURL := requireEnv("DATABASE_URL")
	port := envOrDefault("PORT", "8080")
	seedOnStart := strings.EqualFold(envOrDefault("SEED_ON_START", "false"), "true")

	// Connect to database.
	log.Println("connecting to database...")
	pool, err := database.Connect(ctx, databaseURL)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()
	log.Println("database connected")

	// Apply migrations via golang-migrate (iofs source + pgx/v5 driver).
	log.Println("applying migrations...")
	if err := database.Migrate(databaseURL, migrations.FS); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	log.Println("migrations applied")

	// Optionally seed demo data.
	if seedOnStart {
		log.Println("seeding demo data...")
		if err := seed.Run(ctx, pool); err != nil {
			return fmt.Errorf("seed: %w", err)
		}
		log.Println("seed complete")
	}

	// Wire up dependencies.
	repo := reports.NewRepository(pool)
	reportSvc := reports.NewService(repo)
	matchSvc := matching.NewService(reportSvc)

	router := api.NewRouter(reportSvc, matchSvc)

	addr := ":" + port
	log.Printf("starting server on %s", addr)

	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	return srv.ListenAndServe()
}

func requireEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("required environment variable %s is not set", key)
	}
	return v
}

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
