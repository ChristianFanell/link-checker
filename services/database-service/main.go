package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	dtos "github.com/ChristianFanell/link-checker/pkg/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

var dbpool *pgxpool.Pool

func main() {
	var err error
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("FATAL: DATABASE_URL environment variable not set.")
	}

	// Connect 
	dbpool, err = pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer dbpool.Close()

	if err := initDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v\n", err)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "4001"
	}

	http.HandleFunc("/check", handleCheck)

	log.Printf("Database service listening on port %s...", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%s", port), nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func initDB() error {
	schema := `
	CREATE TABLE IF NOT EXISTS url_checks (
		url TEXT PRIMARY KEY,
		domain TEXT NOT NULL,
		is_safe BOOLEAN NOT NULL,
		threat_types TEXT[],
		last_checked_at TIMESTAMPTZ NOT NULL,
		full_result JSONB,
		phisher_check JSONB
	);
	CREATE INDEX IF NOT EXISTS idx_domain ON url_checks (domain);
	CREATE INDEX IF NOT EXISTS idx_last_checked_at ON url_checks (last_checked_at);
	`
	_, err := dbpool.Exec(context.Background(), schema)
	if err != nil {
		return fmt.Errorf("failed to create schema: %w", err)
	}
	log.Println("Database schema initialized successfully.")
	return nil
}

// handleCheck routes GET and POST requests
func handleCheck(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handleGetCheck(w, r)
	case http.MethodPost:
		handleUpsertCheck(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleGetCheck retrieves a cached check by URL
func handleGetCheck(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	if url == "" {
		http.Error(w, "Missing 'url' query parameter", http.StatusBadRequest)
		return
	}

	var fullResult json.RawMessage
	var phisherCheck json.RawMessage
	check := dtos.CachedCheck{}

	query := `
		SELECT url, domain, is_safe, threat_types, last_checked_at, full_result, phisher_check
		FROM url_checks WHERE url = $1
	`
	err := dbpool.QueryRow(context.Background(), query, url).Scan(
		&check.URL,
		&check.Domain,
		&check.IsSafe,
		&check.ThreatTypes,
		&check.LastCheckedAt,
		&fullResult,
		&phisherCheck,
	)

	if err != nil {
		// Use pgx.ErrNoRows to check for "not found"
		if err.Error() == "no rows in result set" {
			http.Error(w, "Check not found in cache", http.StatusNotFound)
		} else {
			log.Printf("Database query error: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
		}
		return
	}

	// Manually deserialize the JSONB fields
	if fullResult != nil {
		json.Unmarshal(fullResult, &check.FullResult)
	}
	if phisherCheck != nil {
		json.Unmarshal(phisherCheck, &check.PhisherCheck)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(check)
}

// handleUpsertCheck saves or updates a check
func handleUpsertCheck(w http.ResponseWriter, r *http.Request) {
	var check dtos.CachedCheck
	if err := json.NewDecoder(r.Body).Decode(&check); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if check.URL == "" {
		http.Error(w, "Missing 'url' in request body", http.StatusBadRequest)
		return
	}

	// Serialize JSONB fields for storage
	fullResultJSON, _ := json.Marshal(check.FullResult)
	phisherCheckJSON, _ := json.Marshal(check.PhisherCheck)

	query := `
	INSERT INTO url_checks (
		url, domain, is_safe, threat_types, last_checked_at, full_result, phisher_check
	) VALUES (
		$1, $2, $3, $4, $5, $6, $7
	)
	ON CONFLICT (url) DO UPDATE SET
		domain = EXCLUDED.domain,
		is_safe = EXCLUDED.is_safe,
		threat_types = EXCLUDED.threat_types,
		last_checked_at = EXCLUDED.last_checked_at,
		full_result = EXCLUDED.full_result,
		phisher_check = EXCLUDED.phisher_check;
	`
	_, err := dbpool.Exec(context.Background(), query,
		check.URL,
		check.Domain,
		check.IsSafe,
		check.ThreatTypes,
		check.LastCheckedAt,
		fullResultJSON,
		phisherCheckJSON,
	)

	if err != nil {
		log.Printf("Database upsert error: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(check)
}
