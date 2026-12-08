package proxy

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

type Setting struct {
	URL    *url.URL
	Source string
}

func (s Setting) String() string {
	if s.URL == nil {
		return "direct"
	}
	u := *s.URL
	u.User = nil
	return u.String()
}

func Detect(flagValue string, direct bool) (Setting, error) {
	if direct {
		return Setting{Source: "direct"}, nil
	}
	if flagValue != "" {
		u, err := ParseURL(flagValue)
		if err != nil {
			return Setting{}, err
		}
		return Setting{URL: u, Source: "--proxy"}, nil
	}
	for _, key := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "ALL_PROXY", "all_proxy"} {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			u, err := ParseURL(value)
			if err != nil {
				return Setting{}, fmt.Errorf("%s: %w", key, err)
			}
			return Setting{URL: u, Source: key}, nil
		}
	}
	if runtime.GOOS == "darwin" {
		if setting, err := scutil(); err == nil && setting.URL != nil {
			return setting, nil
		}
	}
	return Setting{Source: "direct"}, nil
}

func ParseURL(raw string) (*url.URL, error) {
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if u.Host == "" {
		return nil, fmt.Errorf("proxy URL has no host")
	}
	switch u.Scheme {
	case "http", "https", "socks5", "socks5h":
	default:
		return nil, fmt.Errorf("unsupported proxy scheme %q", u.Scheme)
	}
	return u, nil
}

func (s Setting) Transport(timeout time.Duration) *http.Transport {
	tr := &http.Transport{
		ForceAttemptHTTP2:     true,
		TLSHandshakeTimeout:   timeout,
		ResponseHeaderTimeout: timeout,
		IdleConnTimeout:       30 * time.Second,
	}
	if s.URL == nil {
		return tr
	}
	if strings.HasPrefix(s.URL.Scheme, "socks5") {
		proxyAddr := s.URL.Host
		auth := s.URL.User
		tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			return dialSOCKS5(ctx, proxyAddr, auth, network, addr)
		}
		return tr
	}
	tr.Proxy = http.ProxyURL(s.URL)
	return tr
}

func scutil() (Setting, error) {
	out, err := exec.Command("scutil", "--proxy").Output()
	if err != nil {
		return Setting{}, err
	}
	return parseScutil(strings.NewReader(string(out)))
}

func parseScutil(r io.Reader) (Setting, error) {
	values := map[string]string{}
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "ExceptionsList") {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		values[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
	}
	if err := scanner.Err(); err != nil {
		return Setting{}, err
	}
	if values["HTTPSEnable"] == "1" && values["HTTPSProxy"] != "" && values["HTTPSPort"] != "" {
		return Setting{URL: &url.URL{Scheme: "http", Host: net.JoinHostPort(values["HTTPSProxy"], values["HTTPSPort"])}, Source: "macOS system proxy (HTTPS)"}, nil
	}
	if values["HTTPEnable"] == "1" && values["HTTPProxy"] != "" && values["HTTPPort"] != "" {
		return Setting{URL: &url.URL{Scheme: "http", Host: net.JoinHostPort(values["HTTPProxy"], values["HTTPPort"])}, Source: "macOS system proxy (HTTP)"}, nil
	}
	if values["SOCKSEnable"] == "1" && values["SOCKSProxy"] != "" && values["SOCKSPort"] != "" {
		return Setting{URL: &url.URL{Scheme: "socks5", Host: net.JoinHostPort(values["SOCKSProxy"], values["SOCKSPort"])}, Source: "macOS system proxy (SOCKS)"}, nil
	}
	return Setting{Source: "direct"}, nil
}
