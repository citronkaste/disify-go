package disify

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Version is the release version of this module; its tag is sdk-go-v<Version>.
const Version = "1.0.1"

const (
	// DefaultBaseURL is the production API.
	DefaultBaseURL = "https://disify.com/api"
	// DefaultTimeout bounds each request unless WithTimeout says otherwise.
	DefaultTimeout = 30 * time.Second

	// maxBody caps how much of a response is read.
	maxBody = 4 << 20
)

// Feature is an optional paid check requested with WithFeatures.
type Feature string

// The features the API accepts for single checks.
const (
	FeatureSPF            Feature = "spf"
	FeatureDKIM           Feature = "dkim"
	FeatureDMARC          Feature = "dmarc"
	FeatureDomainAge      Feature = "domain_age"
	FeatureInboxProvider  Feature = "inbox_provider"
	FeatureDeliverability Feature = "deliverability"
)

// Client calls the Disify API. It is safe for concurrent use.
type Client struct {
	apiKey  string
	baseURL string
	timeout time.Duration
	http    *http.Client
}

// Option configures a Client.
type Option func(*Client)

// WithAPIKey sends the key as the X-Api-Key header.
func WithAPIKey(key string) Option {
	return func(c *Client) { c.apiKey = key }
}

// WithBaseURL replaces DefaultBaseURL. A trailing slash is ignored.
func WithBaseURL(base string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(base, "/") }
}

// WithTimeout sets the per-request timeout. Zero or negative keeps DefaultTimeout.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) {
		if d > 0 {
			c.timeout = d
		}
	}
}

// WithHTTPClient sets the HTTP client, for tests or proxies. The client is
// copied and its redirect policy replaced, so the caller's value is not
// changed and redirects are still never followed.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.http = hc
		}
	}
}

// New returns a Client. Without options it calls DefaultBaseURL anonymously.
func New(opts ...Option) *Client {
	c := &Client{baseURL: DefaultBaseURL, timeout: DefaultTimeout, http: http.DefaultClient}
	for _, opt := range opts {
		opt(c)
	}
	hc := *c.http
	// A redirect is returned as it is and becomes an *Error, so the API key is
	// never forwarded to another host.
	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	c.http = &hc
	return c
}

// CheckOption adjusts a single check.
type CheckOption func(*checkParams)

type checkParams struct {
	features           []Feature
	blockPrivacyRelays *bool
}

// WithFeatures requests optional paid checks. Features the plan lacks are
// listed in Result.RequiresUpgrade.
func WithFeatures(features ...Feature) CheckOption {
	return func(p *checkParams) { p.features = append(p.features, features...) }
}

// WithBlockPrivacyRelays overrides the paid privacy relay policy. Without it
// the key or account default applies.
func WithBlockPrivacyRelays(block bool) CheckOption {
	return func(p *checkParams) { p.blockPrivacyRelays = &block }
}

// Error is returned for every non-2xx response.
type Error struct {
	// Status is the HTTP status code.
	Status int
	// Message is the API's error text, or the status text when the body had none.
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("disify: HTTP %d: %s", e.Status, e.Message)
}

// Email validates a single email address.
//
// Check Result.Format first: a result with Format false can omit the later
// fields. A nil or null Blocked is not an allow verdict.
func (c *Client) Email(ctx context.Context, address string, opts ...CheckOption) (*Result, error) {
	return c.check(ctx, "/email/", address, opts)
}

// Domain checks a domain. Domain checks do not evaluate individual mailboxes
// or plus-aliases.
func (c *Client) Domain(ctx context.Context, name string, opts ...CheckOption) (*Result, error) {
	return c.check(ctx, "/domain/", name, opts)
}

func (c *Client) check(ctx context.Context, prefix, value string, opts []CheckOption) (*Result, error) {
	var p checkParams
	for _, opt := range opts {
		opt(&p)
	}
	query := url.Values{}
	if len(p.features) > 0 {
		names := make([]string, len(p.features))
		for i, f := range p.features {
			names[i] = string(f)
		}
		query.Set("features", strings.Join(names, ","))
	}
	if p.blockPrivacyRelays != nil {
		query.Set("block_privacy_relays", strconv.FormatBool(*p.blockPrivacyRelays))
	}

	target := c.baseURL + prefix + escapeSegment(value)
	if len(query) > 0 {
		target += "?" + query.Encode()
	}

	var result Result
	if err := c.get(ctx, target, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// escapeSegment escapes everything but unreserved characters, like
// encodeURIComponent, so "+", "@" and "/" in the input stay inside one path
// segment and cannot change the route.
func escapeSegment(s string) string {
	// QueryEscape writes a space as "+" and a literal "+" as "%2B".
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

func (c *Client) get(ctx context.Context, target string, out any) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "disify-go/"+Version)
	if c.apiKey != "" {
		req.Header.Set("X-Api-Key", c.apiKey)
	}

	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(io.LimitReader(res.Body, maxBody))
	if err != nil {
		return err
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return &Error{Status: res.StatusCode, Message: errorMessage(res, body)}
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("disify: invalid JSON in HTTP %d response: %w", res.StatusCode, err)
	}
	return nil
}

// errorMessage reads the API's error text. Error bodies can be JSON, HTML or empty.
func errorMessage(res *http.Response, body []byte) string {
	var parsed struct {
		Error   string `json:"error"`
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &parsed) == nil {
		if parsed.Error != "" {
			return parsed.Error
		}
		if parsed.Message != "" {
			return parsed.Message
		}
	}
	if text := http.StatusText(res.StatusCode); text != "" {
		return text
	}
	return "HTTP " + strconv.Itoa(res.StatusCode)
}
