package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/ChristianFanell/link-checker/api-gateway/internal/domain"
	dtos "github.com/ChristianFanell/link-checker/pkg/models"
)

type GatewayResponse struct {
	Full      *dtos.FullResult    `json:"full_result,omitempty"`
	Phisher   *dtos.CheckResponse `json:"phisher_check,omitempty"`
	FromCache bool                `json:"from_cache"`
}

var httpClient = &http.Client{Timeout: 6 * time.Second}

var cacheTTL time.Duration

func checkHandler(linkdataBase, phisherBase, databaseBase string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		rawURL := r.URL.Query().Get("url")
		if rawURL == "" {
			http.Error(w, "missing 'url' query parameter", http.StatusBadRequest)
			return
		}
		// Strict validation of user input for security
		vo, err := domain.NewURL(rawURL)
		if err != nil {
			http.Error(w, fmt.Sprintf("invalid url: %v", err), http.StatusBadRequest)
			return
		}
		parsedURL := vo.Internal()
		domainParam := parsedURL.Hostname()
		fullURL := parsedURL.String()

		// kolla cache
		cachedResp, err := getFromCache(r.Context(), databaseBase, fullURL)
		if err == nil {
			if time.Since(cachedResp.LastCheckedAt) < cacheTTL {
				log.Printf("Cache HIT for: %s", fullURL)
				gwResp := GatewayResponse{
					Full:      cachedResp.FullResult,
					Phisher:   cachedResp.PhisherCheck,
					FromCache: true,
				}
				respondJSON(w, http.StatusOK, gwResp)
				return
			}
			log.Printf("Cache STALE for: %s", fullURL)
		} else {
			log.Printf("Cache MISS for: %s", fullURL)
		}

		ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
		defer cancel()

		var wg sync.WaitGroup
		wg.Add(2)

		var fullResp *dtos.FullResult
		var fullErr error
		var phisherResp *dtos.CheckResponse
		var phisherErr error

		go func() {
			defer wg.Done()
			endpoint := fmt.Sprintf("%s/fullreport?domain=%s", linkdataBase, url.QueryEscape(domainParam))
			fullResp, fullErr = fetchFullResult(ctx, endpoint)
		}()

		go func() {
			defer wg.Done()
			endpoint := fmt.Sprintf("%s/check?url=%s", phisherBase, url.QueryEscape(fullURL))
			phisherResp, phisherErr = fetchPhisherCheck(ctx, endpoint)
		}()

		wg.Wait()

		if fullErr != nil && phisherErr != nil {
			http.Error(w, fmt.Sprintf("both upstream services failed: linkdata: %v, phisher: %v", fullErr, phisherErr), http.StatusBadGateway)
			return
		}
		if fullErr != nil {
			log.Printf("linkdata-service failed: %v", fullErr)
		}
		if phisherErr != nil {
			log.Printf("phisher-service failed: %v", phisherErr)
		}

		if fullResp != nil {
			fullResp.Prune()
		}

		gwResp := GatewayResponse{
			Full:      fullResp,
			Phisher:   phisherResp,
			FromCache: false,
		}

		go saveToCache(databaseBase, fullURL, domainParam, gwResp)

		respondJSON(w, http.StatusOK, gwResp)
	}
}
func getFromCache(ctx context.Context, dbBase, url string) (*dtos.CachedCheck, error) {
	endpoint := fmt.Sprintf("%s/check?url=%s", dbBase, url)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("not found in cache")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("database service returned status %d", resp.StatusCode)
	}

	var cachedCheck dtos.CachedCheck
	if err := json.NewDecoder(resp.Body).Decode(&cachedCheck); err != nil {
		return nil, fmt.Errorf("failed to decode cache response: %w", err)
	}

	return &cachedCheck, nil
}

func saveToCache(dbBase, url, domain string, resp GatewayResponse) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cacheEntry := dtos.CachedCheck{
		URL:           url,
		Domain:        domain,
		LastCheckedAt: time.Now(),
		FullResult:    resp.Full,
		PhisherCheck:  resp.Phisher,
	}
	if resp.Phisher != nil {
		cacheEntry.IsSafe = resp.Phisher.IsSafe
		cacheEntry.ThreatTypes = resp.Phisher.Threats
	}

	body, err := json.Marshal(cacheEntry)
	if err != nil {
		log.Printf("ERROR: Failed to marshal for cache: %v", err)
		return
	}

	endpoint := fmt.Sprintf("%s/check", dbBase)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewBuffer(body))
	if err != nil {
		log.Printf("ERROR: Failed to create cache request: %v", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	dbResp, err := httpClient.Do(req)
	if err != nil {
		log.Printf("ERROR: Failed to save to cache: %v", err)
		return
	}
	defer dbResp.Body.Close()

	if dbResp.StatusCode >= 400 {
		log.Printf("ERROR: Database service returned %d on save", dbResp.StatusCode)
	} else {
		log.Printf("Cache SAVED for: %s", url)
	}
}
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("failed to encode response: %v", err)
	}
}

func fetchFullResult(ctx context.Context, endpoint string) (*dtos.FullResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("linkdata returned status %d: %s", resp.StatusCode, string(b))
	}

	var fr dtos.FullResult
	if err := json.NewDecoder(resp.Body).Decode(&fr); err != nil {
		return nil, err
	}
	return &fr, nil
}

func fetchPhisherCheck(ctx context.Context, endpoint string) (*dtos.CheckResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("phisher returned status %d: %s", resp.StatusCode, string(b))
	}

	var pr dtos.CheckResponse
	if err := json.NewDecoder(resp.Body).Decode(&pr); err != nil {
		return nil, err
	}
	return &pr, nil
}

func main() {
	linkdataBase := os.Getenv("LINKDATA_BASE")
	if linkdataBase == "" {
		linkdataBase = "http://linkdata-service:8081"
	}
	phisherBase := os.Getenv("PHISHER_BASE")
	if phisherBase == "" {
		phisherBase = "http://phisher-service:3001"
	}

	databaseBase := os.Getenv("DATABASE_BASE")
	if databaseBase == "" {
		databaseBase = "http://database-service:4001"
	}

	ttlMinutesStr := os.Getenv("CACHE_TTL_MINUTES")
	if ttlMinutesStr == "" {
		ttlMinutesStr = "60"
	}
	ttlMinutes, err := strconv.Atoi(ttlMinutesStr)
	if err != nil {
		log.Fatalf("Invalid CACHE_TTL_MINUTES: %v", err)
	}
	cacheTTL = time.Duration(ttlMinutes) * time.Minute

	http.HandleFunc("/check", checkHandler(linkdataBase, phisherBase, databaseBase))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := fmt.Sprintf(":%s", port)
	log.Printf("api-gateway listening on %s (cache TTL: %v)", addr, cacheTTL)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
