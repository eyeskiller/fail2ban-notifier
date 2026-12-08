package geoip

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

const internetDataBaseURL = "https://api.internetdata.io"

// InternetDataService implements the InternetData provider over HTTPS. It works
// without an API key (country, time zone and ASN); a paid key adds the region,
// city and coordinates.
type InternetDataService struct {
	apiKey  string
	client  *http.Client
	baseURL string
}

func newInternetDataService(client *http.Client, baseURL, apiKey string) *InternetDataService {
	if client == nil {
		client = newHTTPClient(defaultHTTPTimeout, true)
	}
	if baseURL == "" {
		baseURL = internetDataBaseURL
	}
	return &InternetDataService{apiKey: apiKey, client: client, baseURL: baseURL}
}

func (s *InternetDataService) GetName() string {
	return "internetdata.io"
}

// CacheFingerprint distinguishes keyless answers, which lack the region, city
// and coordinates, from keyed ones, so adding a key does not serve cached
// keyless entries until they expire.
func (s *InternetDataService) CacheFingerprint() string {
	if s.apiKey != "" {
		return "keyed"
	}
	return "anonymous"
}

// internetDataResponse maps the fields of an address lookup that a
// notification uses. Region, city and coordinates are only present with a
// paid key.
type internetDataResponse struct {
	IP       string `json:"ip"`
	Location struct {
		CountryName string  `json:"country_name"`
		Region      string  `json:"region"`
		City        string  `json:"city"`
		Timezone    string  `json:"timezone"`
		Latitude    float64 `json:"latitude"`
		Longitude   float64 `json:"longitude"`
	} `json:"location"`
	ASN struct {
		ASN  int    `json:"asn"`
		Name string `json:"name"`
	} `json:"asn"`
}

func (s *InternetDataService) Lookup(ip string) (*Info, error) {
	normalized, ok := normalizeIP(ip)
	if !ok {
		return nil, ErrInvalidIP
	}

	u, err := url.Parse(s.baseURL)
	if err != nil {
		return nil, ErrProviderUnavailable
	}
	u.Path = "/" + normalized

	ctx, cancel := contextWithTimeout(defaultHTTPTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, ErrProviderUnavailable
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	if s.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+s.apiKey)
	}

	var result internetDataResponse
	if err := doJSON(ctx, s.client, req, "internetdata.io", &result); err != nil {
		// InternetData answers a used quota with 429 and no Retry-After, and
		// lookups stay refused until the quota resets. Apply the longest
		// cooldown the rate limiter supports rather than retrying on the
		// generic fallback interval.
		var statusErr *HTTPStatusError
		if errors.As(err, &statusErr) && statusErr.IsRateLimit() && statusErr.RetryAfter <= 0 {
			statusErr.RetryAfter = rateLimitMaximumCooldown
		}
		return nil, err
	}

	if result.IP != "" {
		responseIP, valid := normalizeIP(result.IP)
		if !valid || responseIP != normalized {
			return nil, &ProviderError{Provider: "internetdata.io", Message: "response contained an invalid or mismatched IP address"}
		}
	}
	if !validCoordinates(result.Location.Latitude, result.Location.Longitude) {
		return nil, &ProviderError{Provider: "internetdata.io", Message: "response contained invalid coordinates"}
	}

	info := &Info{
		IP:       normalized,
		Country:  result.Location.CountryName,
		Region:   result.Location.Region,
		City:     result.Location.City,
		ISP:      result.ASN.Name,
		Timezone: result.Location.Timezone,
		Lat:      result.Location.Latitude,
		Lon:      result.Location.Longitude,
	}
	if result.ASN.ASN > 0 {
		info.ASN = fmt.Sprintf("AS%d", result.ASN.ASN)
	}
	return info, nil
}
