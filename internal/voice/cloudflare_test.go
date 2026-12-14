package voice

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const (
	testAccount = "0123456789abcdef0123456789abcdef"
	testToken   = "tok_EXAMPLE-only-for-tests-123"
)

func TestNewCloudflare_ChecksKey(t *testing.T) {
	t.Parallel()
	if _, err := NewCloudflare("not-an-account", testToken, "hi", ""); !errors.Is(err, ErrBadAccount) {
		t.Errorf("bad account: %v", err)
	}
	if _, err := NewCloudflare(testAccount, "short", "hi", ""); !errors.Is(err, ErrBadToken) {
		t.Errorf("bad token: %v", err)
	}
	c, err := NewCloudflare("  "+strings.ToUpper(testAccount)+" ", " "+testToken+"\n", "hi", "")
	if err != nil || c.Account() != testAccount || c.Token() != testToken {
		t.Fatalf("trimmed key: %v %+v", err, c)
	}
}

func TestCloudflare_Transcribe(t *testing.T) {
	t.Parallel()
	var got cfRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/accounts/"+testAccount+"/ai/run/"+CloudflareModel {
			t.Errorf("request %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer "+testToken {
			t.Error("missing bearer token")
		}
		body, _ := io.ReadAll(r.Body) //nolint:errcheck // test server
		if err := json.Unmarshal(body, &got); err != nil {
			t.Error(err)
		}
		_, _ = io.WriteString(w, `{"success":true,"result":{"text":" Ramesh 50 udhaar. Ramesh 50 udhaar."},"errors":[]}`) //nolint:errcheck // test server
	}))
	defer srv.Close()
	c, err := NewCloudflare(testAccount, testToken, "hi", srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	text, err := c.Transcribe(context.Background(), make([]int16, SampleRate), "Ramesh Kumar")
	if err != nil || text != "Ramesh 50 udhaar." {
		t.Fatalf("text %q, err %v", text, err)
	}
	wav, err := base64.StdEncoding.DecodeString(got.Audio)
	if err != nil || !strings.HasPrefix(string(wav), "RIFF") || len(wav) != 44+2*SampleRate {
		t.Errorf("audio is not the clip as WAV: %d bytes, %v", len(wav), err)
	}
	if got.Language != "hi" || got.InitialPrompt != "Ramesh Kumar" || !got.VADFilter {
		t.Errorf("request = %+v", got)
	}
}

func TestCloudflare_Failures(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		status int
		body   string
		want   error
		text   string
	}{
		{"bad token", http.StatusUnauthorized, `{"success":false,"errors":[{"code":10000,"message":"Authentication error"}]}`, ErrCloudRefused, ""},
		{"no permission", http.StatusForbidden, `{}`, ErrCloudRefused, ""},
		{"daily limit", http.StatusTooManyRequests, `{}`, ErrCloudLimit, ""},
		{"server error", http.StatusInternalServerError, `{"success":false,"errors":[{"code":3040,"message":"Capacity"}]}`, nil, "3040 Capacity"},
		{"not success", http.StatusOK, `{"success":false,"errors":[]}`, nil, "status 200"},
		{"garbled", http.StatusOK, `{"success":`, nil, "cloudflare answer"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body) //nolint:errcheck // test server
			}))
			defer srv.Close()
			c, err := NewCloudflare(testAccount, testToken, "hi", srv.URL)
			if err != nil {
				t.Fatal(err)
			}
			_, err = c.Transcribe(context.Background(), make([]int16, SampleRate), "")
			if err == nil || tc.want != nil && !errors.Is(err, tc.want) || !strings.Contains(err.Error(), tc.text) {
				t.Errorf("err = %v, want %v / %q", err, tc.want, tc.text)
			}
			if err != nil && strings.Contains(err.Error(), testToken) {
				t.Error("error shows the token")
			}
		})
	}
}

func TestCloudflare_RefusesBadClipsWithoutCalling(t *testing.T) {
	t.Parallel()
	c, err := NewCloudflare(testAccount, testToken, "hi", "http://127.0.0.1:1")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := c.Transcribe(ctx, make([]int16, 10), ""); !errors.Is(err, ErrTooShort) {
		t.Errorf("short: %v", err)
	}
	if _, err := c.Transcribe(ctx, make([]int16, SampleRate*(MaxSeconds+1)), ""); !errors.Is(err, ErrTooLong) {
		t.Errorf("long: %v", err)
	}
	if _, err := c.Transcribe(ctx, make([]int16, SampleRate), ""); err == nil {
		t.Error("unreachable: want an error")
	}
}

func TestEngine_Warm(t *testing.T) {
	t.Parallel()
	if err := NewEngine(t.TempDir(), "hi").Warm(); !errors.Is(err, ErrNotInstalled) {
		t.Errorf("warm empty: %v", err)
	}
}
