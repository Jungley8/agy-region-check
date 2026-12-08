package proxy

import (
	"net/url"
	"strings"
	"testing"
)

func TestParseScutilHTTPS(t *testing.T) {
	fixture := `<dictionary> {
  ExceptionsList : <array> {
    0 : 127.0.0.1
  }
  HTTPEnable : 1
  HTTPPort : 7897
  HTTPProxy : 127.0.0.1
  HTTPSEnable : 1
  HTTPSPort : 7897
  HTTPSProxy : 127.0.0.1
  SOCKSEnable : 1
  SOCKSPort : 7897
  SOCKSProxy : 127.0.0.1
}`
	setting, err := parseScutil(strings.NewReader(fixture))
	if err != nil {
		t.Fatal(err)
	}
	if got := setting.String(); got != "http://127.0.0.1:7897" {
		t.Fatalf("proxy = %q", got)
	}
	if setting.Source != "macOS system proxy (HTTPS)" {
		t.Fatalf("source = %q", setting.Source)
	}
}

func TestParseScutilSOCKS(t *testing.T) {
	fixture := `<dictionary> {
  SOCKSEnable : 1
  SOCKSPort : 1080
  SOCKSProxy : 127.0.0.1
}`
	setting, err := parseScutil(strings.NewReader(fixture))
	if err != nil {
		t.Fatal(err)
	}
	if got := setting.String(); got != "socks5://127.0.0.1:1080" {
		t.Fatalf("proxy = %q", got)
	}
	if setting.Source != "macOS system proxy (SOCKS)" {
		t.Fatalf("source = %q", setting.Source)
	}
}

func TestParseURL(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"127.0.0.1:1080", "http://127.0.0.1:1080"},
		{"http://127.0.0.1:7897", "http://127.0.0.1:7897"},
		{"socks5://127.0.0.1:1080", "socks5://127.0.0.1:1080"},
	}
	for _, tc := range cases {
		u, err := ParseURL(tc.raw)
		if err != nil {
			t.Fatalf("ParseURL(%q): %v", tc.raw, err)
		}
		setting := Setting{URL: u}
		if got := setting.String(); got != tc.want {
			t.Errorf("ParseURL(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
	if _, err := ParseURL("ftp://127.0.0.1:21"); err == nil {
		t.Error("ParseURL accepted ftp")
	}
}

func TestStringRedactsCredentials(t *testing.T) {
	u, err := ParseURL("socks5://127.0.0.1:1080")
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.User("user")
	setting := Setting{URL: u}
	if got := setting.String(); strings.Contains(got, "user") {
		t.Fatalf("proxy string leaked user info: %q", got)
	}
}
