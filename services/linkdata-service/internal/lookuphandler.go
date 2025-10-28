package internal

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/ChristianFanell/link-checker/services/linkdata-service/internal/service"
)

func LookupHandler(w http.ResponseWriter, r *http.Request) {
	ipQuery := r.URL.Query().Get("ip")
	if ipQuery == "" {
		http.Error(w, "Missing 'ip' query parameter", http.StatusBadRequest)
		return
	}
	log.Printf("Received lookup request for IP: %s", ipQuery)

	response, err := service.GetGeoData(ipQuery)
	if err != nil {
		log.Printf("Error in lookupHandler: %v", err)
		if strings.Contains(err.Error(), "GeoIP API error") {
			http.Error(w, err.Error(), http.StatusBadRequest)
		} else {
			http.Error(w, err.Error(), http.StatusBadGateway)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
