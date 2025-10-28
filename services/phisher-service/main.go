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
	"time"

	dtos "github.com/ChristianFanell/link-checker/pkg/models"
)

type Checker struct {
	apiKey    string
	client    *http.Client
	googleURL string
}

type GoogleResponse struct {
	Matches []struct {
		ThreatType string `json:"threatType"`
	} `json:"matches"`
}

func NewChecker(apiKey string) *Checker {
	return &Checker{
		apiKey: apiKey,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		googleURL: "https://safebrowsing.googleapis.com/v4/threatMatches:find?key=" + apiKey,
	}
}

func (c *Checker) handleCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	urlToCheck := r.URL.Query().Get("url")
	if urlToCheck == "" {
		http.Error(w, "Missing 'url' query parameter", http.StatusBadRequest)
		return
	}

	parsedURL, err := url.ParseRequestURI(urlToCheck)
	if err != nil || (parsedURL.Scheme != "http" && parsedURL.Scheme != "https") {
		http.Error(w, "Invalid URL format. Must be a valid http or https URL.", http.StatusBadRequest)

		return
	}

	reqBody := &dtos.SafeBrowsingRequest{
		Client: &dtos.ClientInfo{
			ClientId:      "phisher-service",
			ClientVersion: "1.0.0",
		},
		ThreatInfo: &dtos.ThreatInfo{
			ThreatTypes:      []string{"MALWARE", "SOCIAL_ENGINEERING", "UNWANTED_SOFTWARE"},
			PlatformTypes:    []string{"ANY_PLATFORM"},
			ThreatEntryTypes: []string{"URL"},
			ThreatEntries:    []*dtos.ThreatEntry{{Url: parsedURL.String()}},
		},
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		log.Printf("Error marshalling request: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.googleURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		log.Printf("Error creating new request: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		log.Printf("Error calling Google API: %v", err)
		http.Error(w, "Bad gateway", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	var googleResp GoogleResponse
	if err := json.NewDecoder(resp.Body).Decode(&googleResp); err != nil {
		if err != io.EOF {
			log.Printf("Error decoding Google response: %v", err)
			http.Error(w, "Bad gateway", http.StatusBadGateway)
			return
		}
	}

	finalResponse := dtos.CheckResponse{
		URL:    parsedURL.String(),
		IsSafe: true,
	}

	if len(googleResp.Matches) > 0 {
		finalResponse.IsSafe = false
		for _, match := range googleResp.Matches {
			finalResponse.Threats = append(finalResponse.Threats, match.ThreatType)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(finalResponse); err != nil {
		log.Printf("Error encoding response to client: %v", err)
	}
}

func main() {
	apiKey := os.Getenv("SAFE_BROWSING_API_KEY")
	if apiKey == "" {
		log.Fatal("FATAL: SAFE_BROWSING_API_KEY environment variable not set.")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}

	checker := NewChecker(apiKey)

	http.HandleFunc("/check", checker.handleCheck)

	log.Printf("Starting secure URL checker on port %s...", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%s", port), nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
