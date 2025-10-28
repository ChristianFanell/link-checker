package service

import (
	"fmt"
	"time"

	dtos "github.com/ChristianFanell/link-checker/pkg/models"
	whois "github.com/likexian/whois"
)

func GetWhoisData(domain string) (*dtos.WhoisResponse, error) {
	rawText, err := whois.Whois(domain)
	if err != nil {
		return nil, fmt.Errorf("WHOIS lookup failed: %v", err)
	}

	response := &dtos.WhoisResponse{
		Domain:     domain,
		RawText:    rawText,
		LookupTime: time.Now().UTC(),
		// Todo:
		// ExpiresAt:  time.Time{},
		// Registrar: ,
	}
	return response, nil
}
