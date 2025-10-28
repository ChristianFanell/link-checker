package internal

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/ChristianFanell/link-checker/services/linkdata-service/internal/service"
)

func TlsHandler(w http.ResponseWriter, r *http.Request) {
	hostQuery := r.URL.Query().Get("host")
	if hostQuery == "" {
		http.Error(w, "Missing 'host' query parameter (e.g., ?host=google.com)", http.StatusBadRequest)
		return
	}
	log.Printf("Received TLS check for host: %s", hostQuery)

	response, _ := service.GetTLSData(hostQuery)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
