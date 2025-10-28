package internal

import (
	"encoding/json"
	"log"
	"net"
	"net/http"
	"sync"

	dtos "github.com/ChristianFanell/link-checker/pkg/models"
	"github.com/ChristianFanell/link-checker/services/linkdata-service/internal/service"
)

func FullReportHandler(w http.ResponseWriter, r *http.Request) {
	domainQuery := r.URL.Query().Get("domain")
	if domainQuery == "" {
		http.Error(w, "Missing 'domain' query parameter", http.StatusBadRequest)
		return
	}
	log.Printf("Received full report request for domain: %s", domainQuery)

	var fullReport dtos.FullResult
	var wg sync.WaitGroup

	var ip string
	ips, err := net.LookupIP(domainQuery)
	if err != nil {
		log.Printf("DNS lookup failed for %s: %v", domainQuery, err)
	} else if len(ips) > 0 {
		ip = ips[0].String()
	}

	wg.Add(4)

	go func() {
		defer wg.Done()
		if ip != "" {
			geoData, err := service.GetGeoData(ip)
			if err != nil {
				log.Printf("fullReport/getGeoData error: %v", err)
			} else {
				fullReport.GeoResponse = geoData
			}
		}
	}()

	go func() {
		defer wg.Done()
		whoisData, err := service.GetWhoisData(domainQuery)
		if err != nil {
			log.Printf("fullReport/getWhoisData error: %v", err)
		} else {
			fullReport.WhoisResponse = whoisData
		}
	}()

	go func() {
		defer wg.Done()
		url := "https://" + domainQuery
		statusData, err := service.GetStatusData(url)
		if err != nil {
			log.Printf("fullReport/getStatusData error: %v", err)
		} else {
			fullReport.StatusResponse = statusData
		}
	}()

	go func() {
		defer wg.Done()
		tlsData, _ := service.GetTLSData(domainQuery)
		fullReport.TLSResponse = tlsData
	}()

	wg.Wait()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(fullReport)
}
