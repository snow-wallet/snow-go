// Package snow is a client for the Snow API (https://docs.snowsign.io).
//
// A client acts for one vault with one API key: an ECDSA P-384 key whose
// public half was added to the vault and approved by its owner. Every
// request is signed with the private key.
//
//	key, err := snow.LoadPrivateKey("snow-api-key.pem")
//	client, err := snow.New(vaultID, keyID, key)
//	pong, err := client.Ping(ctx)
//
// A request Snow refuses returns an *Error carrying Snow's response code.
package snow

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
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

// DefaultBaseURL is the Snow API's origin.
const DefaultBaseURL = "https://api.snowsign.io"

// Client calls the Snow API for one vault with one API key. It is safe for
// concurrent use.
type Client struct {
	vault, key string
	priv       *ecdsa.PrivateKey
	base       string
	http       *http.Client
	userAgent  string
	now        func() time.Time
}

// Option changes a Client's defaults.
type Option func(*Client) error

// WithBaseURL sets the API's origin (default DefaultBaseURL): scheme and
// host, without a path.
func WithBaseURL(base string) Option {
	return func(c *Client) error {
		u, err := url.Parse(base)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			return fmt.Errorf("snow: base URL %q is not an http(s) origin", base)
		}
		if strings.Trim(u.Path, "/") != "" || u.RawQuery != "" || u.Fragment != "" {
			return fmt.Errorf("snow: base URL %q must not have a path or query", base)
		}
		c.base = u.Scheme + "://" + u.Host
		return nil
	}
}

// WithHTTPClient sets the HTTP client requests are sent with (default: one
// with a 30 second timeout).
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) error {
		if h == nil {
			return errors.New("snow: nil HTTP client")
		}
		c.http = h
		return nil
	}
}

// WithUserAgent adds a product token before the client's own in the
// User-Agent header, e.g. "my-bot/1.2".
func WithUserAgent(product string) Option {
	return func(c *Client) error {
		c.userAgent = strings.TrimSpace(product) + " " + defaultUserAgent
		return nil
	}
}

const defaultUserAgent = "snow-go/" + Version

var uuidForm = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// New returns a client for the vault vaultID that signs with key, the
// private half of the API key keyID. Both IDs are lowercase UUIDs, as the
// vault's Connections page shows them.
func New(vaultID, keyID string, key *ecdsa.PrivateKey, opts ...Option) (*Client, error) {
	if !uuidForm.MatchString(vaultID) {
		return nil, fmt.Errorf("snow: vault ID %q is not a lowercase UUID", vaultID)
	}
	if !uuidForm.MatchString(keyID) {
		return nil, fmt.Errorf("snow: key ID %q is not a lowercase UUID", keyID)
	}
	if key == nil || key.Curve != elliptic.P384() {
		return nil, errors.New("snow: the private key must be an ECDSA P-384 key")
	}
	c := &Client{
		vault: vaultID, key: keyID, priv: key,
		base:      DefaultBaseURL,
		http:      &http.Client{Timeout: 30 * time.Second},
		userAgent: defaultUserAgent,
		now:       time.Now,
	}
	for _, o := range opts {
		if err := o(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// VaultID is the vault the client acts for.
func (c *Client) VaultID() string { return c.vault }

// KeyID is the API key the client signs with.
func (c *Client) KeyID() string { return c.key }

// envelope is the wrapper around every response.
type envelope struct {
	Success *bool           `json:"success"`
	Code    Code            `json:"code"`
	Error   string          `json:"error"`
	Data    json.RawMessage `json:"data"`
}

// Call sends a signed request and decodes the response's data into out.
// It is what the endpoint methods use, and reaches an endpoint this
// version of the client has no method for.
//
// target is the path with its query, as sent: "/v1/ping". body, unless
// nil, is sent as JSON. out, unless nil, receives the data. A response
// that isn't a success is returned as an *Error.
func (c *Client) Call(ctx context.Context, method, target string, body, out any) error {
	if !strings.HasPrefix(target, "/") {
		return fmt.Errorf("snow: target %q must start with /", target)
	}
	var raw []byte
	if body != nil {
		var err error
		if raw, err = json.Marshal(body); err != nil {
			return fmt.Errorf("snow: encode the request body: %w", err)
		}
		if len(raw) > MaxBodyBytes {
			return fmt.Errorf("snow: the request body is %d bytes, over the limit of %d", len(raw), MaxBodyBytes)
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+target, bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("snow: %w", err)
	}
	// Sign what is sent: the URL as the HTTP client writes it.
	if err := c.sign(req, method, req.URL.RequestURI(), raw); err != nil {
		return err
	}
	if raw != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)

	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("snow: %w", err)
	}
	defer res.Body.Close()
	// A response is small; refuse to read one without end.
	answer, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes+1))
	if err != nil {
		return fmt.Errorf("snow: read the response: %w", err)
	}
	requestID := res.Header.Get(HeaderRequestID)
	var env envelope
	if len(answer) > maxResponseBytes || json.Unmarshal(answer, &env) != nil || env.Success == nil {
		return &Error{Status: res.StatusCode, RequestID: requestID, Code: CodeUnknown,
			Message: "the response is not a Snow API response"}
	}
	if !*env.Success {
		e := &Error{Status: res.StatusCode, RequestID: requestID, Code: env.Code, Message: env.Error}
		if len(env.Data) > 0 && string(env.Data) != "null" {
			e.Data = env.Data
		}
		return e
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(env.Data, out); err != nil {
		return fmt.Errorf("snow: decode the response data: %w", err)
	}
	return nil
}

const maxResponseBytes = 16 << 20
