package disify_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"

	"disify.com/go"
)

// exampleServer stands in for the API so the examples run without a network.
func exampleServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/email/user@example.com" {
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprint(w, `{"error":"Rate limit exceeded"}`)
			return
		}
		fmt.Fprint(w, `{"format":true,"domain":"mailinator.com","disposable":true,"dns":true}`)
	}))
}

func Example() {
	server := exampleServer()
	defer server.Close()

	// The key is optional for core checks. Keep it server-side.
	client := disify.New(disify.WithBaseURL(server.URL + "/api"))

	result, err := client.Email(context.Background(), "user@mailinator.com")
	if err != nil {
		fmt.Println("check failed:", err)
		return
	}
	if !result.Format {
		fmt.Println("invalid format")
	} else if result.Disposable != nil && *result.Disposable {
		fmt.Println("disposable:", result.Domain)
	}
	// Output: disposable: mailinator.com
}

func ExampleClient_Domain() {
	server := exampleServer()
	defer server.Close()

	client := disify.New(disify.WithBaseURL(server.URL + "/api"))
	result, err := client.Domain(context.Background(), "mailinator.com",
		disify.WithFeatures(disify.FeatureSPF, disify.FeatureDMARC),
		disify.WithBlockPrivacyRelays(true),
	)
	if err != nil {
		fmt.Println("check failed:", err)
		return
	}
	fmt.Println(result.Format, *result.Disposable)
	// Output: true true
}

func ExampleError() {
	server := exampleServer()
	defer server.Close()

	client := disify.New(disify.WithBaseURL(server.URL + "/api"))
	_, err := client.Email(context.Background(), "user@example.com")

	var apiErr *disify.Error
	if errors.As(err, &apiErr) {
		fmt.Println(apiErr.Status, apiErr.Message)
	}
	// Output: 429 Rate limit exceeded
}
