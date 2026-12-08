package check

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Jungley8/agy-region-check/internal/agy"
	"github.com/Jungley8/agy-region-check/internal/geo"
	"github.com/Jungley8/agy-region-check/internal/proxy"
	"github.com/Jungley8/agy-region-check/internal/regions"
)

type Options struct {
	ProxyFlag string
	Direct    bool
	Deep      bool
	Timeout   time.Duration
}

type DeepResult = agy.Result

type GoogleCountry struct {
	CountryCode string `json:"country_code,omitempty"`
	Host        string `json:"host,omitempty"`
	Note        string `json:"note,omitempty"`
}

type Result struct {
	ProxyURL      string        `json:"proxy"`
	ProxySource   string        `json:"proxy_source"`
	Google        GoogleCountry `json:"google"`
	IP            []geo.Result  `json:"ip"`
	Deep          *agy.Result   `json:"deep,omitempty"`
	CountryCode   string        `json:"country_code,omitempty"`
	CountryName   string        `json:"country_name,omitempty"`
	Supported     bool          `json:"supported"`
	Source        string        `json:"source"`
	Uncertain     bool          `json:"uncertain"`
	Notes         []string      `json:"notes,omitempty"`
	RegionSource  string        `json:"region_source"`
	RegionUpdated string        `json:"region_updated"`
	table         *regions.Table
}

func Run(ctx context.Context, opts Options) (*Result, error) {
	setting, err := proxy.Detect(opts.ProxyFlag, opts.Direct)
	if err != nil {
		return nil, err
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	client := &http.Client{Transport: setting.Transport(timeout), Timeout: timeout}
	table, err := regions.Load()
	if err != nil {
		return nil, err
	}
	result := &Result{
		ProxyURL:      setting.String(),
		ProxySource:   setting.Source,
		table:         table,
		RegionSource:  table.Source,
		RegionUpdated: table.Updated,
	}
	result.Google = googleCountry(ctx, client)
	if ips, err := geo.Lookup(ctx, client); err == nil {
		result.IP = ips
	} else {
		result.Notes = append(result.Notes, "IP lookup failed: "+err.Error())
	}
	if opts.Deep {
		deep, err := agy.Check(ctx, client)
		if err != nil {
			result.Notes = append(result.Notes, "deep check unavailable: "+err.Error())
		} else {
			result.Deep = &deep
		}
	}
	result.decide()
	return result, nil
}

func (r *Result) decide() {
	if r.Deep != nil && r.Deep.Checked {
		r.Supported = r.Deep.Supported
		r.Source = "agy API (aicode.googleapis.com)"
		if r.Deep.DetectedLocation != "" {
			r.CountryCode = r.Deep.DetectedLocation
		}
		r.CountryName = r.table.Name(r.CountryCode)
		return
	}
	if r.Google.CountryCode != "" {
		r.CountryCode = r.Google.CountryCode
		r.Supported = r.table.Supported(r.CountryCode)
		r.Source = "Google web redirect"
		if r.CountryCode == "HK" || r.CountryCode == "CN" {
			r.Uncertain = true
			r.Notes = append(r.Notes, "google.com.hk is also returned for mainland China exits; use --deep to confirm")
		}
		r.CountryName = r.table.Name(r.CountryCode)
		return
	}
	if len(r.IP) > 0 && r.IP[0].CountryCode != "" {
		r.CountryCode = r.IP[0].CountryCode
		r.Supported = r.table.Supported(r.CountryCode)
		r.Source = "IP geolocation (proxy rules may route this differently)"
		r.Uncertain = true
		r.CountryName = r.table.Name(r.CountryCode)
		return
	}
	r.Source = "unknown"
	r.Uncertain = true
}

func googleCountry(ctx context.Context, client *http.Client) GoogleCountry {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://www.google.com/", nil)
	if err != nil {
		return GoogleCountry{Note: err.Error()}
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36")
	noRedirect := *client
	noRedirect.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}
	resp, err := noRedirect.Do(req)
	if err != nil {
		return GoogleCountry{Note: err.Error()}
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		location := resp.Header.Get("Location")
		parsed, err := url.Parse(location)
		if err != nil {
			return GoogleCountry{Note: "redirect without a valid location"}
		}
		host := parsed.Hostname()
		return GoogleCountry{CountryCode: countryFromGoogleHost(host), Host: host, Note: "redirect"}
	}
	if resp.StatusCode == http.StatusOK {
		return GoogleCountry{Note: "no country redirect"}
	}
	return GoogleCountry{Note: fmt.Sprintf("HTTP %d", resp.StatusCode)}
}

func countryFromGoogleHost(host string) string {
	host = strings.TrimPrefix(strings.ToLower(host), "www.")
	if !strings.HasPrefix(host, "google.") {
		return ""
	}
	suffix := strings.TrimPrefix(host, "google.")
	if suffix == "com" {
		return ""
	}
	parts := strings.Split(suffix, ".")
	code := strings.ToUpper(parts[len(parts)-1])
	if code == "UK" {
		return "GB"
	}
	if len(code) != 2 {
		return ""
	}
	return code
}
