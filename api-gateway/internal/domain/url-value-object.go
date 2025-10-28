package domain

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	MaxURLLength       = 2048
	MinURLLength       = 10
	MaxPathSegments    = 10
	MaxQueryParameters = 20
)

var (
	validURLCharRegex = regexp.MustCompile(`^[a-zA-Z0-9-._~:/?#\[\]@!$&'()*+,;%=\s]*$`)
	validHostRegex    = regexp.MustCompile(`^(([a-zA-Z0-9]|[a-zA-Z0-9][a-zA-Z0-9\-]*[a-zA-Z0-9])\.)*([A-Za-z0-9]|[A-Za-z0-9][A-Za-z0-9\-]*[A-Za-z0-9])$|^\[([0-9a-fA-F]{1,4}:){7}([0-9a-fA-F]{1,4}|:)$|^\[([0-9a-fA-F]{1,4}:){6}:[0-9a-fA-F]{1,4}$|^\[([0-9a-fA-F]{1,4}:){5}(:[0-9a-fA-F]{1,4}){1,2}$|^\[([0-9a-fA-F]{1,4}:){4}(:[0-9a-fA-F]{1,4}){1,3}$|^\[([0-9a-fA-F]{1,4}:){3}(:[0-9a-fA-F]{1,4}){1,4}$|^\[([0-9a-fA-F]{1,4}:){2}(:[0-9a-fA-F]{1,4}){1,5}$|^\[([0-9a-fA-F]{1,4}:){1}(:[0-9a-fA-F]{1,4}){1,6}$|^\[:((:[0-9a-fA-F]{1,4}){1,7}|:)$|^fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}$|^::(ffff(:0{1,4}){0,1}:){0,1}[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}$|^([0-9]{1,3}\.){3}[0-9]{1,3}$`)
)

type urlVO struct {
	parsedURL *url.URL
}

func NewURL(rawURL string) (urlVO, error) {
	rawURL = strings.TrimSpace(rawURL)

	if utf8.RuneCountInString(rawURL) < MinURLLength {
		return urlVO{}, fmt.Errorf("URL is too short (min %d characters)", MinURLLength)
	}
	if utf8.RuneCountInString(rawURL) > MaxURLLength {
		return urlVO{}, fmt.Errorf("URL exceeds maximum length of %d characters", MaxURLLength)
	}

	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return urlVO{}, fmt.Errorf("invalid URL format: %w", err)
	}

	switch parsed.Scheme {
	case "http", "https", "ftp":

	default:
		return urlVO{}, fmt.Errorf("unsupported URL scheme: %s", parsed.Scheme)
	}
	if parsed.Host == "" {
		return urlVO{}, errors.New("URL must contain a host")
	}

	if !validHostRegex.MatchString(parsed.Hostname()) {
		return urlVO{}, fmt.Errorf("invalid host format: %s", parsed.Hostname())
	}

	if parsed.Path != "" {
		segments := strings.Split(strings.Trim(parsed.Path, "/"), "/")
		if len(segments) > MaxPathSegments {
			return urlVO{}, fmt.Errorf("URL path exceeds maximum segments of %d", MaxPathSegments)
		}
	}

	if parsed.RawQuery != "" {
		query, err := url.ParseQuery(parsed.RawQuery)
		if err != nil {
			return urlVO{}, fmt.Errorf("invalid URL query parameters: %w", err)
		}
		if len(query) > MaxQueryParameters {
			return urlVO{}, fmt.Errorf("URL has too many query parameters (max %d)", MaxQueryParameters)
		}
	}

	recomposedURL := parsed.String()
	if !validURLCharRegex.MatchString(recomposedURL) {
		return urlVO{}, fmt.Errorf("URL contains disallowed characters after parsing")
	}

	return urlVO{parsedURL: parsed}, nil
}

func (u urlVO) String() string {
	return u.parsedURL.String()
}

func (u urlVO) IsSecure() bool {
	return u.parsedURL.Scheme == "https"
}

func (u urlVO) Internal() *url.URL {
	return u.parsedURL
}
