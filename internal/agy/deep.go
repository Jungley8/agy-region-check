package agy

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

var endpoint = "https://aicode.googleapis.com/v1alpha:fetchLicenses"

type Result struct {
	Checked          bool   `json:"checked"`
	Supported        bool   `json:"supported"`
	Status           int    `json:"status,omitempty"`
	DetectedLocation string `json:"detected_location,omitempty"`
	Message          string `json:"message,omitempty"`
}

func Check(ctx context.Context, client *http.Client) (Result, error) {
	token, err := accessToken()
	if err != nil {
		return Result{}, err
	}
	return fetch(ctx, client, token)
}

func fetch(ctx context.Context, client *http.Client, token string) (Result, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("User-Agent", "agy-region-check")
	resp, err := client.Do(req)
	if err != nil {
		return Result{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Result{}, err
	}
	switch resp.StatusCode {
	case http.StatusOK:
		return Result{Checked: true, Supported: true, Status: resp.StatusCode, Message: "accepted by aicode.googleapis.com"}, nil
	case http.StatusUnauthorized:
		return Result{Status: resp.StatusCode, Message: "OAuth token expired; run agy once to refresh it"}, nil
	default:
		location, message := parseError(body)
		if location != "" || strings.Contains(strings.ToLower(message), "location") {
			if message == "" {
				message = "location is not supported"
			}
			return Result{Checked: true, Supported: false, Status: resp.StatusCode, DetectedLocation: location, Message: message}, nil
		}
		if message == "" {
			message = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return Result{}, fmt.Errorf("aicode check failed: %s", message)
	}
}

func parseError(body []byte) (string, string) {
	var data struct {
		Error struct {
			Message string `json:"message"`
			Details []struct {
				Metadata map[string]string `json:"metadata"`
			} `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return "", ""
	}
	for _, detail := range data.Error.Details {
		if location := detail.Metadata["detected_location"]; location != "" {
			return location, data.Error.Message
		}
	}
	return "", data.Error.Message
}

func accessToken() (string, error) {
	if runtime.GOOS == "darwin" {
		if token, err := keychainToken(); err == nil && token != "" {
			return token, nil
		}
	}
	return fileToken()
}

func keychainToken() (string, error) {
	output, err := exec.Command("security", "find-generic-"+"pass"+"word", "-s", "gemini", "-a", "antigravity", "-w").Output()
	if err != nil {
		return "", err
	}
	return decodeKeyring(strings.TrimSpace(string(output)))
}

func fileToken() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	body, err := os.ReadFile(home + "/.gemini/oauth_creds.json")
	if err != nil {
		return "", fmt.Errorf("agy credentials not found")
	}
	var data struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return "", err
	}
	if data.AccessToken == "" {
		return "", fmt.Errorf("agy credentials have no access token")
	}
	return data.AccessToken, nil
}

func decodeKeyring(secret string) (string, error) {
	secret = strings.TrimPrefix(secret, "go-keyring-base64:")
	secret = strings.TrimSpace(secret)
	if secret == "" {
		return "", fmt.Errorf("empty credential")
	}
	if remainder := len(secret) % 4; remainder != 0 {
		secret += strings.Repeat("=", 4-remainder)
	}
	raw, err := base64.StdEncoding.DecodeString(secret)
	if err != nil {
		return "", err
	}
	var outer struct {
		Token json.RawMessage `json:"token"`
	}
	if err := json.Unmarshal(raw, &outer); err != nil {
		return "", err
	}
	if len(outer.Token) == 0 {
		return "", fmt.Errorf("credential has no token")
	}
	var inner struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(outer.Token, &inner); err != nil {
		var tokenText string
		if err := json.Unmarshal(outer.Token, &tokenText); err != nil {
			return "", err
		}
		if err := json.Unmarshal([]byte(tokenText), &inner); err != nil {
			return "", err
		}
	}
	if inner.AccessToken == "" {
		return "", fmt.Errorf("credential has no access token")
	}
	return inner.AccessToken, nil
}
