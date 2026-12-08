package regions

import "testing"

func TestLoadAndSupported(t *testing.T) {
	table, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if table.Source != "https://antigravity.google/docs/faq" {
		t.Fatalf("source = %q", table.Source)
	}
	if table.Updated != "2026-12-03" {
		t.Fatalf("updated = %q", table.Updated)
	}
	cases := []struct {
		code string
		want bool
	}{
		{"US", true},
		{"JP", true},
		{"SG", true},
		{"TW", true},
		{"HK", true},
		{"MO", true},
		{"CN", false},
		{"RU", false},
		{"KP", false},
		{"", false},
		{"ZZ", false},
	}
	for _, tc := range cases {
		if got := table.Supported(tc.code); got != tc.want {
			t.Errorf("Supported(%q) = %v, want %v", tc.code, got, tc.want)
		}
	}
	if got := table.Name("CN"); got != "China" {
		t.Errorf("Name(CN) = %q", got)
	}
	if got := table.Name("HK"); got != "Hong Kong" {
		t.Errorf("Name(HK) = %q", got)
	}
	if got := table.Name("MO"); got != "Macau" {
		t.Errorf("Name(MO) = %q", got)
	}
}
