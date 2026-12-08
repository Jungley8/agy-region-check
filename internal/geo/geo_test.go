package geo

import "testing"

func TestParseTrace(t *testing.T) {
	result, err := parseTrace("ip=203.0.113.7\nloc=JP\ncolo=NRT\n")
	if err != nil {
		t.Fatal(err)
	}
	if result.IP != "203.0.113.7" || result.CountryCode != "JP" || result.Source != "cloudflare" {
		t.Fatalf("result = %+v", result)
	}
	if result.Detail != "NRT" {
		t.Fatalf("detail = %q", result.Detail)
	}
}

func TestParseTraceMissingFields(t *testing.T) {
	if _, err := parseTrace("ip=203.0.113.7\n"); err == nil {
		t.Fatal("parseTrace accepted a response without loc")
	}
}

func TestParseIPInfo(t *testing.T) {
	result, err := parseIPInfo([]byte(`{"ip":"203.0.113.8","country":"US","city":"San Jose","org":"Example"}`))
	if err != nil {
		t.Fatal(err)
	}
	if result.IP != "203.0.113.8" || result.CountryCode != "US" || result.City != "San Jose" || result.Org != "Example" {
		t.Fatalf("result = %+v", result)
	}
	if result.Source != "ipinfo" {
		t.Fatalf("source = %q", result.Source)
	}
}

func TestParseIPInfoMissingFields(t *testing.T) {
	if _, err := parseIPInfo([]byte(`{"ip":"203.0.113.8"}`)); err == nil {
		t.Fatal("parseIPInfo accepted a response without country")
	}
}
