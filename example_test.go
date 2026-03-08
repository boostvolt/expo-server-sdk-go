package expo_test

import (
	"context"
	"fmt"
	"log"

	expo "github.com/boostvolt/expo-server-sdk-go"
)

func ExampleNewClient() {
	// Create a client with default settings.
	_ = expo.NewClient()

	// Create a client with custom options.
	_ = expo.NewClient(
		expo.WithAccessToken("your-access-token"),
		expo.WithMaxConcurrentRequests(3),
	)
}

func ExampleIsExpoPushToken() {
	fmt.Println(expo.IsExpoPushToken("ExpoPushToken[xxxxxxxxxxxxxxxxxxxxxx]"))
	fmt.Println(expo.IsExpoPushToken("not-a-token"))
	// Output:
	// true
	// false
}

func ExampleChunkPushNotifications() {
	// Build a batch of messages.
	var messages []expo.PushMessage
	for i := range 150 {
		messages = append(messages, expo.PushMessage{
			To:   []string{fmt.Sprintf("ExpoPushToken[token-%d]", i)},
			Body: "Hello!",
		})
	}

	// Split into chunks that respect the API limit.
	chunks := expo.ChunkPushNotifications(messages)
	fmt.Println(len(chunks))
	// Output:
	// 2
}

func ExampleClient_GetPushNotificationReceipts() {
	client := expo.NewClient()

	receiptIDs := []string{"XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX"}
	for _, chunk := range expo.ChunkPushNotificationReceiptIDs(receiptIDs) {
		receipts, err := client.GetPushNotificationReceipts(context.Background(), chunk)
		if err != nil {
			log.Fatal(err)
		}
		for id, receipt := range receipts {
			if !receipt.Ok() {
				fmt.Printf("receipt %s: %s\n", id, receipt.Message)
			}
		}
	}
}

func ExampleClient_SendPushNotifications() {
	client := expo.NewClient()

	messages := []expo.PushMessage{
		{
			To:   []string{"ExpoPushToken[xxxxxxxxxxxxxxxxxxxxxx]"},
			Body: "Hello from Go!",
			Sound: expo.SoundDefault(),
		},
	}

	// Chunk messages for large batches.
	for _, chunk := range expo.ChunkPushNotifications(messages) {
		tickets, err := client.SendPushNotifications(context.Background(), chunk)
		if err != nil {
			log.Fatal(err)
		}

		// Collect receipt IDs from successful tickets.
		var receiptIDs []string
		for _, ticket := range tickets {
			if ticket.Ok() {
				receiptIDs = append(receiptIDs, ticket.ID)
			}
		}

		// Later, check receipts for delivery status.
		for _, idChunk := range expo.ChunkPushNotificationReceiptIDs(receiptIDs) {
			receipts, err := client.GetPushNotificationReceipts(context.Background(), idChunk)
			if err != nil {
				log.Fatal(err)
			}
			for id, receipt := range receipts {
				if !receipt.Ok() {
					fmt.Printf("failed receipt %s: %s\n", id, receipt.Message)
				}
			}
		}
	}
}
