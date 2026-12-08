# disify.com/go

Official Go SDK for the [Disify API](https://disify.com/?utm_source=sdk-go&utm_medium=referral) - disposable email detection. Go 1.21 or later; standard library only. Full documentation: <https://docs.disify.com/guide/sdk-go.html>.

```bash
go get disify.com/go
```

```go
client := disify.New(disify.WithAPIKey(os.Getenv("DISIFY_API_KEY"))) // the key is optional for core checks

result, err := client.Email(ctx, "user@mailinator.com")
if err != nil {
	var apiErr *disify.Error
	if errors.As(err, &apiErr) {
		log.Println(apiErr.Status, apiErr.Message)
	}
	return err
}
if result.Format && result.Disposable != nil && *result.Disposable {
	// Disposable address.
}
```
