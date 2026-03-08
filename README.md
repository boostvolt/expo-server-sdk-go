# expo-server-sdk-go

[![Go Reference](https://pkg.go.dev/badge/github.com/boostvolt/expo-server-sdk-go.svg)](https://pkg.go.dev/github.com/boostvolt/expo-server-sdk-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/boostvolt/expo-server-sdk-go)](https://goreportcard.com/report/github.com/boostvolt/expo-server-sdk-go)

Go client for the [Expo push notification service](https://docs.expo.dev/push-notifications/overview/).

Zero dependencies. Stdlib only.

## Requirements

- Go 1.22 or later

## Features

- Send push notifications and retrieve delivery receipts
- Automatic chunking for large batches
- Gzip compression for large payloads
- Automatic retries on rate limits (HTTP 429)
- Concurrent request limiting
- Expo push token validation

## Installation

```bash
go get github.com/boostvolt/expo-server-sdk-go
```

## Usage

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	expo "github.com/boostvolt/expo-server-sdk-go"
)

func main() {
	client := expo.NewClient(
		expo.WithAccessToken("your-access-token"), // optional
	)

	// Validate tokens
	token := "ExpoPushToken[xxxxxxxxxxxxxxxxxxxxxx]"
	if !expo.IsExpoPushToken(token) {
		log.Fatalf("invalid token: %s", token)
	}

	// Build messages
	messages := []expo.PushMessage{
		{
			To:    []string{token},
			Body:  "Hello from Go!",
			Sound: expo.SoundDefault(),
		},
	}

	// Send in chunks
	for _, chunk := range expo.ChunkPushNotifications(messages) {
		tickets, err := client.SendPushNotifications(context.Background(), chunk)
		if err != nil {
			var apiErr *expo.APIError
			if errors.As(err, &apiErr) {
				log.Fatalf("API error %d: %s", apiErr.StatusCode, apiErr.Error())
			}
			log.Fatal(err)
		}

		// Collect receipt IDs
		var receiptIDs []string
		for _, ticket := range tickets {
			if ticket.Ok() {
				receiptIDs = append(receiptIDs, ticket.ID)
			} else {
				fmt.Printf("ticket error: %s\n", ticket.Message)
			}
		}

		// Check delivery receipts (do this after some delay in production)
		for _, idChunk := range expo.ChunkPushNotificationReceiptIDs(receiptIDs) {
			receipts, err := client.GetPushNotificationReceipts(context.Background(), idChunk)
			if err != nil {
				log.Fatal(err)
			}
			for id, receipt := range receipts {
				if !receipt.Ok() {
					fmt.Printf("receipt %s failed: %s\n", id, receipt.Message)
					if receipt.Details != nil && receipt.Details.Error == expo.PushErrorDeviceNotRegistered {
						// Remove this token from your database
					}
				}
			}
		}
	}
}
```

## Client Options

| Option | Default | Description |
|--------|---------|-------------|
| `WithAccessToken(token)` | `""` | Expo access token for authenticated requests |
| `WithHTTPClient(client)` | `http.DefaultClient` | Custom HTTP client |
| `WithMaxConcurrentRequests(n)` | `6` | Maximum concurrent API requests |
| `WithRetryMinTimeout(d)` | `1s` | Minimum timeout for first retry (exponential backoff) |
| `WithBaseURL(url)` | `https://exp.host` | Override API base URL (also reads `EXPO_BASE_URL` env) |

## Documentation

See the [full API reference on pkg.go.dev](https://pkg.go.dev/github.com/boostvolt/expo-server-sdk-go).

## Contributing

Issues and pull requests are welcome.

## License

MIT
