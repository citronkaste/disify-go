// Package disify is the official Go client for the Disify disposable email
// detection API.
//
// It checks a single email address or domain and uses only the standard
// library. The API key is optional for core checks; keep it server-side.
//
//	client := disify.New(disify.WithAPIKey(os.Getenv("DISIFY_API_KEY")))
//	result, err := client.Email(ctx, "user@mailinator.com")
//	if err != nil {
//		var apiErr *disify.Error
//		if errors.As(err, &apiErr) {
//			log.Println(apiErr.Status, apiErr.Message)
//		}
//		return err
//	}
//	if !result.Format {
//		// Invalid address; later fields can be absent.
//	} else if result.Disposable != nil && *result.Disposable {
//		// Disposable.
//	}
//
// Redirects are never followed, so the API key cannot reach another host.
// Every non-2xx response is returned as an *Error.
//
// Documentation: https://docs.disify.com/guide/sdk-go.html
package disify
