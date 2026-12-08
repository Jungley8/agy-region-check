package geo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Result struct {
	Source      string `json:"source"`
	IP          string `json:"ip"`
	CountryCode string `json:"country_code"`
	City        string `json:"city,omitempty"`
	Org         string `json:"org,omitempty"`
	Detail      string `json:"detail,omitempty"`
}

func Lookup(ctx context.Context, client *http.Client) ([]Result, error) {
	var results []Result
	var failures []string
	if result, err := cloudflare(ctx, client); err == nil {
		results = append(results, result)
	} else {
		failures = append(failures, "cloudflare: "+err.Error())
	}
	if result, err := ipinfo(ctx, client); err == nil {
		results = append(results, result)
	} else {
		failures = append(failures, "ipinfo: "+err.Error())
	}
	if len(results) == 0 {
		return nil, fmt.Errorf("%s", strings.Join(failures, "; "))
	}
	return results, nil
}

func cloudflare(ctx context.Context, client *http.Client) (Result, error) {
	body, err := get(ctx, client, "https://www.cloudflare.com/cdn-cgi/trace")
	if err != nil {
		return Result{}, err
	}
	return parseTrace(string(body))
}

func parseTrace(body string) (Result, error) {
	values := map[string]string{}
	for _, line := range strings.Split(body, "\n") {
		parts := strings.SplitN(strings.TrimSpace(line), "=", 2)
		if len(parts) == 2 {
			values[parts[0]] = parts[1]
		}
	}
	if values["ip"] == "" || values["loc"] == "" {
		return Result{}, fmt.Errorf("trace response is missing ip or loc")
	}
	return Result{Source: "cloudflare", IP: values["ip"], CountryCode: values["loc"], Detail: values["colo"]}, nil
}

func ipinfo(ctx context.Context, client *http.Client) (Result, error) {
	body, err := get(ctx, client, "https://ipinfo.io/json")
	if err != nil {
		return Result{}, err
	}
	return parseIPInfo(body)
}

func parseIPInfo(body []byte) (Result, error) {
	var data struct {
		IP      string `json:"ip"`
		Country string `json:"country"`
		City    string `json:"city"`
		Org     string `json:"org"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return Result{}, err
	}
	if data.IP == "" || data.Country == "" {
		return Result{}, fmt.Errorf("ipinfo response is missing ip or country")
	}
	return Result{Source: "ipinfo", IP: data.IP, CountryCode: data.Country, City: data.City, Org: data.Org}, nil
}

func get(ctx context.Context, client *http.Client, target string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "agy-region-check")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return body, nil
}
