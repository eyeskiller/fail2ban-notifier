package geoip

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInternetDataLookupWithoutKey(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/8.8.8.8" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "" {
			t.Errorf("no key should send no Authorization header, got %q", got)
		}
		// Shape of a keyless response (trimmed).
		writeJSON(w, `{
			"ip":"8.8.8.8","is_tor":false,
			"location":{"continent":"NA","country":"US","country_name":"United States","timezone":"America/Chicago"},
			"asn":{"asn":15169,"name":"Google LLC","domain":"google.com","prefix":"8.8.8.0/24"},
			"hostname":"dns.google"
		}`)
	}))
	defer server.Close()

	info, err := newInternetDataService(testClient(server, true), server.URL, "").Lookup("8.8.8.8")
	if err != nil {
		t.Fatalf("Lookup failed: %v", err)
	}
	if info.Country != "United States" || info.Timezone != "America/Chicago" {
		t.Errorf("unexpected location mapping: %+v", info)
	}
	if info.ISP != "Google LLC" || info.ASN != "AS15169" {
		t.Errorf("unexpected ISP/ASN mapping: %+v", info)
	}
	if info.City != "" || info.Lat != 0 || info.Lon != 0 {
		t.Errorf("keyless answer should leave city and coordinates empty: %+v", info)
	}
}

func TestInternetDataLookupWithKey(t *testing.T) {
	const apiKey = "super-secret-key"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+apiKey {
			t.Errorf("api key was not sent as a Bearer token, got %q", got)
		}
		if r.URL.RawQuery != "" {
			t.Errorf("api key must not be sent in the query string: %s", r.URL.RawQuery)
		}
		writeJSON(w, `{
			"ip":"8.8.8.8",
			"location":{"country_name":"United States","region":"California","city":"Mountain View",
				"timezone":"America/Los_Angeles","latitude":37.4224,"longitude":-122.0842},
			"asn":{"asn":15169,"name":"Google LLC"}
		}`)
	}))
	defer server.Close()

	info, err := newInternetDataService(testClient(server, true), server.URL, apiKey).Lookup("8.8.8.8")
	if err != nil {
		t.Fatalf("Lookup failed: %v", err)
	}
	if info.Region != "California" || info.City != "Mountain View" {
		t.Errorf("unexpected region/city mapping: %+v", info)
	}
	if info.Lat != 37.4224 || info.Lon != -122.0842 {
		t.Errorf("unexpected coordinates: %v, %v", info.Lat, info.Lon)
	}
}

func TestInternetDataRateLimit(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()

	_, err := newInternetDataService(testClient(server, true), server.URL, "").Lookup("8.8.8.8")
	var statusErr *HTTPStatusError
	if !errors.As(err, &statusErr) || !statusErr.IsRateLimit() {
		t.Fatalf("expected a rate-limit HTTPStatusError, got %v", err)
	}
	if cooldown, limited := rateLimitCooldown(err); !limited || cooldown.Seconds() != 60 {
		t.Errorf("cooldown = %v, %v; want 60s, true", cooldown, limited)
	}
}

func TestInternetDataMismatchedIP(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, `{"ip":"1.1.1.1","location":{"country_name":"Australia"}}`)
	}))
	defer server.Close()

	if _, err := newInternetDataService(testClient(server, true), server.URL, "").Lookup("8.8.8.8"); err == nil {
		t.Fatal("expected a mismatched IP to fail")
	}
}

func TestInternetDataInvalidCoordinates(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, `{"ip":"8.8.8.8","location":{"latitude":91,"longitude":0}}`)
	}))
	defer server.Close()

	_, err := newInternetDataService(testClient(server, true), server.URL, "").Lookup("8.8.8.8")
	var providerErr *ProviderError
	if !errors.As(err, &providerErr) || providerErr.Message != "response contained invalid coordinates" {
		t.Fatalf("expected invalid coordinates to fail, got %v", err)
	}
}

func TestInternetDataQuotaExhausted(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A used quota answers 429 without Retry-After.
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()

	_, err := newInternetDataService(testClient(server, true), server.URL, "").Lookup("8.8.8.8")
	if cooldown, limited := rateLimitCooldown(err); !limited || cooldown != rateLimitMaximumCooldown {
		t.Fatalf("cooldown = %v, %v; want %v, true", cooldown, limited, rateLimitMaximumCooldown)
	}
}

func TestInternetDataServiceDefaults(t *testing.T) {
	service := newInternetDataService(nil, "", "")
	if got := service.GetName(); got != "internetdata.io" {
		t.Errorf("GetName() = %q, want internetdata.io", got)
	}
	if service.baseURL != internetDataBaseURL {
		t.Errorf("baseURL = %q, want %q", service.baseURL, internetDataBaseURL)
	}
	if service.client == nil {
		t.Error("default client was not created")
	}
	if got := service.CacheFingerprint(); got != "anonymous" {
		t.Errorf("keyless CacheFingerprint() = %q, want anonymous", got)
	}
	if got := newInternetDataService(nil, "", "key").CacheFingerprint(); got != "keyed" {
		t.Errorf("keyed CacheFingerprint() = %q, want keyed", got)
	}
}
