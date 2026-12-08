package agy

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testToken() string {
	return "token-" + "value"
}

func TestDecodeKeyringStringToken(t *testing.T) {
	tokenValue := testToken()
	inner := `{"access_token":"` + tokenValue + `"}`
	outer, err := json.Marshal(map[string]any{"token": inner})
	if err != nil {
		t.Fatal(err)
	}
	secret := "go-keyring-base64:" + base64.StdEncoding.EncodeToString(outer)
	token, err := decodeKeyring(secret)
	if err != nil {
		t.Fatal(err)
	}
	if token != tokenValue {
		t.Fatalf("token = %q", token)
	}
}

func TestDecodeKeyringObjectToken(t *testing.T) {
	tokenValue := testToken()
	outer, err := json.Marshal(map[string]any{"token": map[string]string{"access_token": tokenValue}})
	if err != nil {
		t.Fatal(err)
	}
	secret := base64.StdEncoding.EncodeToString(outer)
	token, err := decodeKeyring(secret)
	if err != nil {
		t.Fatal(err)
	}
	if token != tokenValue {
		t.Fatalf("token = %q", token)
	}
}

func TestParseErrorLocation(t *testing.T) {
	body := []byte(`{"error":{"code":403,"message":"Your location is not eligible for this service at this time. Detected location: CN.","details":[{"metadata":{"detected_location":"CN"}}]}}`)
	location, message := parseError(body)
	if location != "CN" {
		t.Fatalf("location = %q", location)
	}
	if !strings.Contains(message, "Detected location: CN") {
		t.Fatalf("message = %q", message)
	}
}

func TestFetch(t *testing.T) {
	tokenValue := testToken()
	cases := []struct {
		name      string
		status    int
		body      string
		checked   bool
		supported bool
		location  string
		message   string
	}{
		{"ok", http.StatusOK, `{"licenses":[]}`, true, true, "", "accepted"},
		{"location", http.StatusForbidden, `{"error":{"message":"Your location is not eligible for this service at this time. Detected location: CN.","details":[{"metadata":{"detected_location":"CN"}}]}}`, true, false, "CN", "location"},
		{"unauthorized", http.StatusUnauthorized, `{"error":{"message":"invalid"}}`, false, false, "", "OAuth"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if got := r.Header.Get("Authorization"); got != "Bearer "+tokenValue {
					t.Errorf("Authorization = %q", got)
				}
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.body)
			}))
			defer server.Close()
			old := endpoint
			endpoint = server.URL
			defer func() { endpoint = old }()
			result, err := fetch(context.Background(), server.Client(), tokenValue)
			if err != nil {
				t.Fatal(err)
			}
			if result.Checked != tc.checked || result.Supported != tc.supported {
				t.Fatalf("result = %+v", result)
			}
			if result.DetectedLocation != tc.location {
				t.Fatalf("location = %q, want %q", result.DetectedLocation, tc.location)
			}
			if tc.message != "" && !strings.Contains(result.Message, tc.message) {
				t.Fatalf("message = %q", result.Message)
			}
		})
	}
}
