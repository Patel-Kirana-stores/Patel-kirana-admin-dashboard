package voice

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// CloudflareModel is the same whisper model the laptop runs, on Cloudflare
// Workers AI (ADR 0012).
const CloudflareModel = "@cf/openai/whisper-large-v3-turbo"

// CloudflareAPI is where Workers AI is called.
const CloudflareAPI = "https://api.cloudflare.com/client/v4"

// Errors from Cloudflare the UI explains.
var (
	ErrBadAccount   = errors.New("voice: cloudflare account ID not valid")
	ErrBadToken     = errors.New("voice: cloudflare token not valid")
	ErrCloudRefused = errors.New("voice: cloudflare refused the account ID or token")
	ErrCloudLimit   = errors.New("voice: cloudflare daily limit reached")
)

var (
	accountPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)
	tokenPattern   = regexp.MustCompile(`^[A-Za-z0-9_\-]{20,200}$`)
)

// Cloudflare sends a clip to Workers AI. The token goes only in the
// Authorization header and is never logged.
type Cloudflare struct {
	account, token, lang, base string
	client                     *http.Client
}

// NewCloudflare checks the account ID and token look right; it does not
// call Cloudflare. base is CloudflareAPI except in tests.
func NewCloudflare(account, token, lang, base string) (*Cloudflare, error) {
	account, token = strings.ToLower(strings.TrimSpace(account)), strings.TrimSpace(token)
	if !accountPattern.MatchString(account) {
		return nil, ErrBadAccount
	}
	if !tokenPattern.MatchString(token) {
		return nil, ErrBadToken
	}
	return &Cloudflare{
		account: account, token: token, lang: lang, base: base,
		client: &http.Client{Timeout: 25 * time.Second},
	}, nil
}

// Account is the Cloudflare account ID, which is not secret.
func (c *Cloudflare) Account() string { return c.account }

// Token is the API token, for saving in Credential Manager.
func (c *Cloudflare) Token() string { return c.token }

type cfRequest struct {
	Audio         string `json:"audio"`
	Language      string `json:"language,omitempty"`
	InitialPrompt string `json:"initial_prompt,omitempty"`
	VADFilter     bool   `json:"vad_filter"`
}

type cfResponse struct {
	Success bool `json:"success"`
	Result  struct {
		Text string `json:"text"`
	} `json:"result"`
	Errors []struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
}

// Transcribe writes what was said in pcm.
func (c *Cloudflare) Transcribe(ctx context.Context, pcm []int16, prompt string) (string, error) {
	switch {
	case len(pcm) < SampleRate/4:
		return "", ErrTooShort
	case len(pcm) > SampleRate*MaxSeconds:
		return "", ErrTooLong
	}
	body, err := json.Marshal(cfRequest{
		Audio: base64.StdEncoding.EncodeToString(WAV(pcm)), Language: c.lang, InitialPrompt: prompt, VADFilter: true,
	})
	if err != nil {
		return "", fmt.Errorf("encode clip: %w", err)
	}
	u := c.base + "/accounts/" + url.PathEscape(c.account) + "/ai/run/" + CloudflareModel
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("cloudflare request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("cloudflare: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck // read-only body
	var out cfResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil && resp.StatusCode == http.StatusOK {
		return "", fmt.Errorf("cloudflare answer: %w", err)
	}
	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return "", ErrCloudRefused
	case resp.StatusCode == http.StatusTooManyRequests:
		return "", ErrCloudLimit
	case resp.StatusCode != http.StatusOK || !out.Success:
		msg := ""
		if len(out.Errors) > 0 {
			msg = fmt.Sprintf(" (%d %s)", out.Errors[0].Code, out.Errors[0].Message)
		}
		return "", fmt.Errorf("cloudflare: status %d%s", resp.StatusCode, msg)
	}
	return clean(out.Result.Text), nil
}
