package geoip

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Shape of a keyless lookup (trimmed). The "message" field is a quota notice,
// not an error.
const ip2LocationIOKeylessBody = `{
	"ip":"8.8.8.8","country_code":"US","country_name":"United States of America",
	"region_name":"California","city_name":"Mountain View",
	"latitude":37.38605,"longitude":-122.08385,"zip_code":"94043",
	"time_zone":"-08:00","asn":"15169","as":"Google LLC","is_proxy":false,
	"message":"Limit to 1,000 queries per day. Sign up for a Free plan at https://www.ip2location.io to get 50K queries per month."
}`

func TestIP2LocationIOLookupWithoutKey(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("ip") != "8.8.8.8" {
			t.Errorf("unexpected IP query: %s", r.URL.Query().Get("ip"))
		}
		if r.URL.Query().Has("key") {
			t.Errorf("no key should be sent when none is configured")
		}
		writeJSON(w, ip2LocationIOKeylessBody)
	}))
	defer server.Close()

	info, err := newIP2LocationIOService(testClient(server, true), server.URL, "").Lookup("8.8.8.8")
	if err != nil {
		t.Fatalf("Lookup failed: %v", err)
	}
	if info.Country != "United States of America" || info.Region != "California" || info.City != "Mountain View" {
		t.Errorf("unexpected mapping: %+v", info)
	}
	if info.ISP != "Google LLC" || info.ASN != "AS15169" || info.Timezone != "UTC-08:00" {
		t.Errorf("unexpected ISP/ASN/timezone mapping: %+v", info)
	}
	if info.Lat != 37.38605 || info.Lon != -122.08385 {
		t.Errorf("unexpected coordinates: %v, %v", info.Lat, info.Lon)
	}
}

func TestIP2LocationIOLookupWithKey(t *testing.T) {
	const apiKey = "super-secret-key"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("key") != apiKey {
			t.Errorf("api key was not sent as a query parameter")
		}
		writeJSON(w, `{"ip":"2001:4860:4860::8888","country_name":"United States of America","region_name":"California","city_name":"Mountain View","latitude":37.38605,"longitude":-122.08385,"time_zone":"+05:30","asn":"-","as":"-"}`)
	}))
	defer server.Close()

	info, err := newIP2LocationIOService(testClient(server, true), server.URL, apiKey).Lookup("2001:4860:4860:0:0:0:0:8888")
	if err != nil {
		t.Fatalf("Lookup failed: %v", err)
	}
	if info.ASN != "" || info.Timezone != "UTC+05:30" {
		t.Errorf("unexpected ASN/timezone mapping: %+v", info)
	}
}

func TestIP2LocationIOErrorBody(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, `{"error":{"error_code":10001,"error_message":"Invalid API key."}}`)
	}))
	defer server.Close()

	if _, err := newIP2LocationIOService(testClient(server, true), server.URL, "key").Lookup("8.8.8.8"); err == nil {
		t.Fatal("expected an error body to fail the lookup")
	}
}

func TestIP2LocationIOInvalidCoordinates(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, `{"ip":"8.8.8.8","latitude":123,"longitude":1}`)
	}))
	defer server.Close()

	if _, err := newIP2LocationIOService(testClient(server, true), server.URL, "").Lookup("8.8.8.8"); err == nil {
		t.Fatal("expected invalid coordinates to fail")
	}
}

func TestIP2LocationIORateLimitIsDetected(t *testing.T) {
	const apiKey = "super-secret-key"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()

	_, err := newIP2LocationIOService(testClient(server, true), server.URL, apiKey).Lookup("8.8.8.8")
	if _, limited := rateLimitCooldown(err); !limited {
		t.Fatalf("expected HTTP 429 to be detected as a rate limit, got %v", err)
	}
	if strings.Contains(err.Error(), apiKey) {
		t.Fatalf("API key leaked in error: %v", err)
	}
}

func TestIP2LocationIONetworkErrorDoesNotLeakAPIKey(t *testing.T) {
	const apiKey = "super-secret-key"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	client := testClient(server, true)
	baseURL := server.URL
	server.Close()

	_, err := newIP2LocationIOService(client, baseURL, apiKey).Lookup("8.8.8.8")
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), apiKey) {
		t.Fatalf("error leaked API key: %v", err)
	}
}

func TestIP2LocationIOInvalidIP(t *testing.T) {
	if _, err := newIP2LocationIOService(nil, "", "").Lookup("not-an-ip"); err != ErrInvalidIP {
		t.Fatalf("expected ErrInvalidIP, got %v", err)
	}
}
