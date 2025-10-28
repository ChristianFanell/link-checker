package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/ChristianFanell/link-checker/services/linkdata-service/internal"
)

func main() {
	// endpoint handlers
	http.HandleFunc("/lookup", internal.LookupHandler)
	http.HandleFunc("/whois", internal.WhoisHandler)
	http.HandleFunc("/status", internal.StatusHandler)
	http.HandleFunc("/tls", internal.TlsHandler)
	http.HandleFunc("/fullreport", internal.FullReportHandler)

	port := ":8081"
	fmt.Printf("Starting multi-service on port %s\n", port)
	fmt.Println("---")
	fmt.Println("Test GeoIP:   http://localhost:8081/lookup?ip=8.8.8.8")
	fmt.Println("Test WHOIS:   http://localhost:8081/whois?domain=google.com")
	fmt.Println("Test Status:  http://localhost:8081/status?url=https://google.com")
	fmt.Println("Test TLS:     http://localhost:8081/tls?host=google.com")
	fmt.Println("Test Full:    http://localhost:8081/fullreport?domain=google.com")
	fmt.Println("---")

	// Start the HTTP server
	log.Fatal(http.ListenAndServe(port, nil))
}
