package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	dtos "github.com/ChristianFanell/link-checker/pkg/models"
)

func GetGeoData(ip string) (*dtos.GeoResponse, error) {
	apiURL := fmt.Sprintf("http://ip-api.com/json/%s", ip)
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("failed to contact GeoIP service: %v", err)
	}
	defer resp.Body.Close()

	var apiResp dtos.IpAPIResponse
	err = json.NewDecoder(resp.Body).Decode(&apiResp)
	if err != nil {
		return nil, fmt.Errorf("error parsing GeoIP response: %v", err)
	}

	if apiResp.Status != "success" {
		return nil, fmt.Errorf("GeoIP API error: %s", apiResp.Message)
	}

	response := &dtos.GeoResponse{
		IP:         ip,
		Country:    apiResp.Country,
		City:       apiResp.City,
		LookupTime: time.Now().UTC(),
	}
	return response, nil
}
