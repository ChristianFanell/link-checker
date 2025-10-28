package internal

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/ChristianFanell/link-checker/services/linkdata-service/internal/service"
)

func WhoisHandler(w http.ResponseWriter, r *http.Request) {
	domainQuery := r.URL.Query().Get("domain")
	if domainQuery == "" {
		http.Error(w, "Missing 'domain' query parameter", http.StatusBadRequest)
		return
	}
	log.Printf("Received WHOIS request for domain: %s", domainQuery)

	response, err := service.GetWhoisData(domainQuery)
	if err != nil {
		log.Printf("Error in whoisHandler: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// "github.com/ChristianFanell/link-checker/services/linkdata-service/types"
