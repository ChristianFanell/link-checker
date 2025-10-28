package internal

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/ChristianFanell/link-checker/services/linkdata-service/internal/service"
)

func StatusHandler(w http.ResponseWriter, r *http.Request) {
	urlQuery := r.URL.Query().Get("url")
	if urlQuery == "" {
		http.Error(w, "Missing 'url' query parameter (e.g., ?url=https://google.com)", http.StatusBadRequest)
		return
	}
	log.Printf("Received status check for URL: %s", urlQuery)

	response, err := service.GetStatusData(urlQuery)
	if err != nil {
		log.Printf("Error in statusHandler: %v", err)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
