package pgk

import "time"

type FullResult struct {
	GeoResponse    *GeoResponse    `json:"geoResponse,omitempty"`
	WhoisResponse  *WhoisResponse  `json:"whoisResponse,omitempty"`
	StatusResponse *StatusResponse `json:"statusResponse,omitempty"`
	TLSResponse    *TLSResponse    `json:"tlsResponse,omitempty"`
}

func (fr *FullResult) Prune() {
	if fr.WhoisResponse != nil {
		fr.WhoisResponse.RawText = "" // Remove large raw text
	}
	if fr.TLSResponse != nil {
		// Only keep the first (leaf) certificate
		if len(fr.TLSResponse.Certificates) > 0 {
			fr.TLSResponse.Certificates = fr.TLSResponse.Certificates[:1]
		}
	}
}

// --- Structs for /lookup ---
type GeoResponse struct {
	IP         string    `json:"ip"`
	Country    string    `json:"country"`
	City       string    `json:"city"`
	LookupTime time.Time `json:"lookupTime"`
}
type IpAPIResponse struct {
	Status  string `json:"status"`
	Country string `json:"country"`
	City    string `json:"city"`
	Message string `json:"message"`
}

// --- Struct for /whois ---
type WhoisResponse struct {
	Domain     string    `json:"domain"`
	RawText    string    `json:"rawText"`
	LookupTime time.Time `json:"lookupTime"`
	Registrar  string    `json:"registrar,omitempty"`
	ExpiresAt  time.Time `json:"expires_at,omitempty"`
}

type StatusResponse struct {
	URL        string    `json:"url"`
	StatusCode int       `json:"statusCode"`
	Status     string    `json:"status"`
	IsAlive    bool      `json:"isAlive"`
	LookupTime time.Time `json:"lookupTime"`
}

type CertDetails struct {
	Subject   string    `json:"subject"`
	Issuer    string    `json:"issuer"`
	NotBefore time.Time `json:"notBefore"`
	NotAfter  time.Time `json:"notAfter"`
	SANs      []string  `json:"sans"`
}

type TLSResponse struct {
	Host         string        `json:"host"`
	Connects     bool          `json:"connects"`
	ErrorMessage string        `json:"errorMessage,omitempty"`
	ExpiryDays   float64       `json:"expiryDays"`
	Certificates []CertDetails `json:"certificates,omitempty"`
	LookupTime   time.Time     `json:"lookupTime"`
}

type SafeBrowsingRequest struct {
	Client     *ClientInfo `json:"client"`
	ThreatInfo *ThreatInfo `json:"threatInfo"`
}

type ClientInfo struct {
	ClientId      string `json:"clientId"`
	ClientVersion string `json:"clientVersion"`
}

type ThreatInfo struct {
	ThreatTypes      []string       `json:"threatTypes"`
	PlatformTypes    []string       `json:"platformTypes"`
	ThreatEntryTypes []string       `json:"threatEntryTypes"`
	ThreatEntries    []*ThreatEntry `json:"threatEntries"`
}

type ThreatEntry struct {
	Url string `json:"url"`
}

type CheckResponse struct {
	URL     string   `json:"url"`
	IsSafe  bool     `json:"is_safe"`
	Threats []string `json:"threats,omitempty"`
}

type CachedCheck struct {
	URL           string         `json:"url"`
	Domain        string         `json:"domain"`
	IsSafe        bool           `json:"is_safe"`
	ThreatTypes   []string       `json:"threat_types"`
	LastCheckedAt time.Time      `json:"last_checked_at"`
	FullResult    *FullResult    `json:"full_result,omitempty"`
	PhisherCheck  *CheckResponse `json:"phisher_check,omitempty"`
}
