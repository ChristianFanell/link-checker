package service

import (
	"fmt"
	"net/http"
	"time"

	dtos "github.com/ChristianFanell/link-checker/pkg/models"
)

func GetStatusData(url string) (*dtos.StatusResponse, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Head(url)
	if err != nil {
		return nil, fmt.Errorf("failed to request URL: %v", err)
	}
	defer resp.Body.Close()

	isAlive := resp.StatusCode >= 200 && resp.StatusCode < 400
	response := &dtos.StatusResponse{
		URL:        url,
		StatusCode: resp.StatusCode,
		Status:     resp.Status,
		IsAlive:    isAlive,
		LookupTime: time.Now().UTC(),
	}
	return response, nil
}
