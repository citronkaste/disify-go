package disify

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type seen struct {
	requestURI string
	header     http.Header
	method     string
}

// serve answers every request with status and body and records the last one.
func serve(t *testing.T, status int, contentType, body string) (*httptest.Server, *seen) {
	t.Helper()
	got := &seen{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.requestURI, got.header, got.method = r.RequestURI, r.Header.Clone(), r.Method
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return server, got
}

func TestEmailSendsEncodedAddressFeaturesAndKey(t *testing.T) {
	server, got := serve(t, 200, "application/json",
		`{"format":true,"disposable":true,"dns":true,"blocked":true,"forwarding":{"detected":false,"type":null,"provider":null,"matched_by":null}}`)
	client := New(WithAPIKey("k"), WithBaseURL(server.URL+"/api/"))

	result, err := client.Email(context.Background(), "a+b@mailinator.com",
		WithFeatures(FeatureSPF, FeatureDMARC), WithBlockPrivacyRelays(false))
	if err != nil {
		t.Fatal(err)
	}
	if result.Blocked == nil || !*result.Blocked {
		t.Fatalf("blocked = %v, want true", result.Blocked)
	}
	if result.Forwarding == nil || result.Forwarding.Detected == nil || *result.Forwarding.Detected {
		t.Fatalf("forwarding = %+v, want detected=false", result.Forwarding)
	}
	if want := "/api/email/a%2Bb%40mailinator.com?block_privacy_relays=false&features=spf%2Cdmarc"; got.requestURI != want {
		t.Fatalf("request URI = %q, want %q", got.requestURI, want)
	}
	if got.method != http.MethodGet {
		t.Fatalf("method = %s", got.method)
	}
	if got.header.Get("X-Api-Key") != "k" {
		t.Fatalf("X-Api-Key = %q", got.header.Get("X-Api-Key"))
	}
	if got.header.Get("Accept") != "application/json" {
		t.Fatalf("Accept = %q", got.header.Get("Accept"))
	}
	if want := "disify-go/" + Version; got.header.Get("User-Agent") != want {
		t.Fatalf("User-Agent = %q, want %q", got.header.Get("User-Agent"), want)
	}
}

func TestAnonymousDomainCheckHasNoKeyHeaderAndNoQuery(t *testing.T) {
	server, got := serve(t, 200, "application/json", `{"format":true}`)
	if _, err := New(WithBaseURL(server.URL+"/api")).Domain(context.Background(), "tempmail.com"); err != nil {
		t.Fatal(err)
	}
	if got.requestURI != "/api/domain/tempmail.com" {
		t.Fatalf("request URI = %q", got.requestURI)
	}
	if _, ok := got.header["X-Api-Key"]; ok {
		t.Fatal("anonymous request sent X-Api-Key")
	}
}

func TestPathLikeInputCannotChangeTheRoute(t *testing.T) {
	server, got := serve(t, 200, "application/json", `{"format":false}`)
	if _, err := New(WithBaseURL(server.URL+"/api")).Email(context.Background(), "../view/x?y#z w"); err != nil {
		t.Fatal(err)
	}
	if want := "/api/email/..%2Fview%2Fx%3Fy%23z%20w"; got.requestURI != want {
		t.Fatalf("request URI = %q, want %q", got.requestURI, want)
	}
}

func TestAPIErrorsBecomeErrorWithStatus(t *testing.T) {
	server, _ := serve(t, 429, "application/json", `{"error":"Rate limit exceeded","retry_after":60}`)
	_, err := New(WithBaseURL(server.URL)).Email(context.Background(), "a@x.com")

	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v, want *Error", err)
	}
	if apiErr.Status != 429 || apiErr.Message != "Rate limit exceeded" {
		t.Fatalf("error = %+v", apiErr)
	}
}

func TestErrorMessageFallbacks(t *testing.T) {
	cases := []struct {
		name, body, want string
	}{
		{"message field", `{"message":"Unauthenticated."}`, "Unauthenticated."},
		{"html body", `<html>nope</html>`, "Not Found"},
		{"empty body", ``, "Not Found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server, _ := serve(t, 404, "text/html", tc.body)
			_, err := New(WithBaseURL(server.URL)).Domain(context.Background(), "x.com")
			var apiErr *Error
			if !errors.As(err, &apiErr) || apiErr.Status != 404 || apiErr.Message != tc.want {
				t.Fatalf("err = %v, want 404 %q", err, tc.want)
			}
		})
	}
}

func TestRedirectsAreNotFollowedAndNeverForwardTheKey(t *testing.T) {
	elsewhereHit := false
	elsewhere := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { elsewhereHit = true }))
	defer elsewhere.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, elsewhere.URL, http.StatusFound)
	}))
	defer server.Close()

	_, err := New(WithAPIKey("secret"), WithBaseURL(server.URL)).Email(context.Background(), "a@x.com")
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusFound {
		t.Fatalf("err = %v, want *Error with status 302", err)
	}
	if elsewhereHit {
		t.Fatal("redirect target was requested")
	}
}

func TestWithHTTPClientIsCopiedNotMutated(t *testing.T) {
	custom := &http.Client{Timeout: time.Minute}
	New(WithHTTPClient(custom))
	if custom.CheckRedirect != nil {
		t.Fatal("caller's client was modified")
	}
}

func TestTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer server.Close()

	start := time.Now()
	_, err := New(WithBaseURL(server.URL), WithTimeout(50*time.Millisecond)).Email(context.Background(), "a@x.com")
	if err == nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want deadline exceeded", err)
	}
	if time.Since(start) > 5*time.Second {
		t.Fatal("timeout was not applied")
	}
}

func TestInvalidJSONIsAnError(t *testing.T) {
	server, _ := serve(t, 200, "text/html", `<html>maintenance</html>`)
	_, err := New(WithBaseURL(server.URL)).Email(context.Background(), "a@x.com")
	if err == nil || !strings.Contains(err.Error(), "invalid JSON") {
		t.Fatalf("err = %v", err)
	}
	var apiErr *Error
	if errors.As(err, &apiErr) {
		t.Fatal("a malformed success body must not look like an API error")
	}
}

func TestDefaults(t *testing.T) {
	c := New()
	if c.baseURL != "https://disify.com/api" || c.timeout != 30*time.Second {
		t.Fatalf("defaults: %s %s", c.baseURL, c.timeout)
	}
	if New(WithTimeout(0)).timeout != DefaultTimeout {
		t.Fatal("zero timeout must keep the default")
	}
}
