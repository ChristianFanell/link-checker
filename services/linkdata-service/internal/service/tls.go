package service

import (
	"crypto/tls"
	"fmt"
	"net"
	"time"

	dtos "github.com/ChristianFanell/link-checker/pkg/models"
)

func GetTLSData(host string) (*dtos.TLSResponse, error) {
	addr := fmt.Sprintf("%s:443", host)
	dialer := &net.Dialer{Timeout: 5 * time.Second}

	response := &dtos.TLSResponse{
		Host:       host,
		LookupTime: time.Now().UTC(),
	}

	conn, err := tls.DialWithDialer(dialer, "tcp", addr, &tls.Config{
		ServerName:         host,
		InsecureSkipVerify: true,
	})

	if err != nil {
		response.Connects = false
		response.ErrorMessage = err.Error()

		return response, nil
	}
	defer conn.Close()

	response.Connects = true
	certs := conn.ConnectionState().PeerCertificates
	var certList []dtos.CertDetails

	for _, cert := range certs {
		details := dtos.CertDetails{
			Subject:   cert.Subject.String(),
			Issuer:    cert.Issuer.String(),
			NotBefore: cert.NotBefore,
			NotAfter:  cert.NotAfter,
			SANs:      cert.DNSNames,
		}
		certList = append(certList, details)
	}
	response.Certificates = certList

	if len(certs) > 0 {
		expiry := certs[0].NotAfter
		durationUntilExpiry := time.Until(expiry)
		response.ExpiryDays = durationUntilExpiry.Hours() / 24
	}

	return response, nil
}
