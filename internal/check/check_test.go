package check

import (
	"testing"

	"github.com/Jungley8/agy-region-check/internal/agy"
	"github.com/Jungley8/agy-region-check/internal/geo"
	"github.com/Jungley8/agy-region-check/internal/regions"
)

func TestCountryFromGoogleHost(t *testing.T) {
	cases := []struct {
		host string
		want string
	}{
		{"www.google.com.hk", "HK"},
		{"google.co.jp", "JP"},
		{"www.google.com.sg", "SG"},
		{"www.google.com.tw", "TW"},
		{"www.google.co.uk", "GB"},
		{"www.google.com", ""},
		{"consent.google.com", ""},
		{"example.com", ""},
	}
	for _, tc := range cases {
		if got := countryFromGoogleHost(tc.host); got != tc.want {
			t.Errorf("countryFromGoogleHost(%q) = %q, want %q", tc.host, got, tc.want)
		}
	}
}

func TestDecide(t *testing.T) {
	table, err := regions.Load()
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name      string
		result    Result
		supported bool
		uncertain bool
		country   string
	}{
		{"deep supported", Result{Deep: &agy.Result{Checked: true, Supported: true}, table: table}, true, false, ""},
		{"deep CN", Result{Deep: &agy.Result{Checked: true, Supported: false, DetectedLocation: "CN"}, table: table}, false, false, "CN"},
		{"google HK", Result{Google: GoogleCountry{CountryCode: "HK"}, table: table}, true, true, "HK"},
		{"google JP", Result{Google: GoogleCountry{CountryCode: "JP"}, table: table}, true, false, "JP"},
		{"google CN", Result{Google: GoogleCountry{CountryCode: "CN"}, table: table}, false, true, "CN"},
		{"ip US", Result{IP: []geo.Result{{CountryCode: "US"}}, table: table}, true, true, "US"},
		{"unknown", Result{table: table}, false, true, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := tc.result
			result.decide()
			if result.Supported != tc.supported {
				t.Fatalf("supported = %v, want %v", result.Supported, tc.supported)
			}
			if result.Uncertain != tc.uncertain {
				t.Fatalf("uncertain = %v, want %v", result.Uncertain, tc.uncertain)
			}
			if result.CountryCode != tc.country {
				t.Fatalf("country = %q, want %q", result.CountryCode, tc.country)
			}
		})
	}
}
