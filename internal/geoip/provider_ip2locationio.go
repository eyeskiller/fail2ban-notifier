package geoip

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

const ip2LocationIOBaseURL = "https://api.ip2location.io"

// IP2LocationIOService implements the IP2Location.io provider over HTTPS. It
// works without an API key (1,000 lookups a day); a free key raises that to
// 50,000 lookups a month.
type IP2LocationIOService struct {
	apiKey  string
	client  *http.Client
	baseURL string
}

func newIP2LocationIOService(client *http.Client, baseURL, apiKey string) *IP2LocationIOService {
	if client == nil {
		client = newHTTPClient(defaultHTTPTimeout, true)
	}
	if baseURL == "" {
		baseURL = ip2LocationIOBaseURL
	}
	return &IP2LocationIOService{apiKey: apiKey, client: client, baseURL: baseURL}
}

func (s *IP2LocationIOService) GetName() string {
	return "ip2location.io"
}

// ip2LocationIOResponse maps the fields of a lookup that a notification uses.
// A keyless answer also carries a "message" field with a quota notice; it is
// not an error. Failures are reported in the "error" object.
type ip2LocationIOResponse struct {
	IP          string  `json:"ip"`
	CountryName string  `json:"country_name"`
	RegionName  string  `json:"region_name"`
	CityName    string  `json:"city_name"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	TimeZone    string  `json:"time_zone"`
	ASN         string  `json:"asn"`
	AS          string  `json:"as"`
	Error       *struct {
		Code    int    `json:"error_code"`
		Message string `json:"error_message"`
	} `json:"error"`
}

func (s *IP2LocationIOService) Lookup(ip string) (*Info, error) {
	normalized, ok := normalizeIP(ip)
	if !ok {
		return nil, ErrInvalidIP
	}

	u, err := url.Parse(s.baseURL)
	if err != nil {
		return nil, ErrProviderUnavailable
	}
	u.Path = "/"
	query := u.Query()
	query.Set("ip", normalized)
	if s.apiKey != "" {
		query.Set("key", s.apiKey)
	}
	u.RawQuery = query.Encode()

	ctx, cancel := contextWithTimeout(defaultHTTPTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, ErrProviderUnavailable
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	var result ip2LocationIOResponse
	if err := doJSON(ctx, s.client, req, "ip2location.io", &result); err != nil {
		providerErr := &ProviderError{
			Provider: "ip2location.io",
			Message:  s.redact(err.Error()),
		}
		// Keep the HTTP status (which never contains the key) so the manager can
		// detect HTTP 429 and apply its rate-limit cooldown.
		var statusErr *HTTPStatusError
		if errors.As(err, &statusErr) {
			providerErr.Err = statusErr
		}
		return nil, providerErr
	}

	if result.Error != nil {
		return nil, &ProviderError{Provider: "ip2location.io", Message: s.redact(result.Error.Message)}
	}

	if result.IP != "" {
		responseIP, valid := normalizeIP(result.IP)
		if !valid || responseIP != normalized {
			return nil, &ProviderError{Provider: "ip2location.io", Message: "response contained an invalid or mismatched IP address"}
		}
	}
	if !validCoordinates(result.Latitude, result.Longitude) {
		return nil, &ProviderError{Provider: "ip2location.io", Message: "response contained invalid coordinates"}
	}

	info := &Info{
		IP:       normalized,
		Country:  result.CountryName,
		Region:   result.RegionName,
		City:     result.CityName,
		ISP:      result.AS,
		Timezone: ip2LocationIOTimezone(result.TimeZone),
		Lat:      result.Latitude,
		Lon:      result.Longitude,
	}
	if result.ASN != "" && result.ASN != "-" {
		info.ASN = "AS" + strings.TrimPrefix(result.ASN, "AS")
	}
	return info, nil
}

func (s *IP2LocationIOService) redact(message string) string {
	if s.apiKey == "" {
		return message
	}
	return strings.ReplaceAll(message, s.apiKey, "[REDACTED]")
}

// ip2LocationIOTimezone turns a UTC offset such as "-08:00" into "UTC-08:00".
func ip2LocationIOTimezone(offset string) string {
	offset = strings.TrimSpace(offset)
	if offset == "" || offset == "-" {
		return ""
	}
	if offset[0] == '+' || offset[0] == '-' {
		return fmt.Sprintf("UTC%s", offset)
	}
	return offset
}
