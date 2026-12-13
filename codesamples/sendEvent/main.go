package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/AhaSend/ahasend-go"
	"github.com/AhaSend/ahasend-go/api"
	"github.com/AhaSend/ahasend-go/models/requests"
	"github.com/google/uuid"
)

func main() {
	client := api.NewAPIClient(api.WithAPIKey(os.Getenv("AHASEND_API_KEY")))
	accountID := uuid.MustParse(os.Getenv("AHASEND_ACCOUNT_ID"))
	ctx := context.Background()

	// An email that the account does not have makes the contact. The SDK
	// sends a fresh Idempotency-Key with this POST and reuses it on its own
	// retries, so a retried request stores the event once.
	response, _, err := client.EventsAPI.SendEvent(ctx, accountID, requests.SendEventRequest{
		Event: "order.created",
		Email: ahasend.String("ada@example.com"),
		Data: map[string]any{
			"order_id": "A-1042",
			"total":    129.5,
		},
	})
	if err != nil {
		log.Fatalf("Error sending event: %v", err)
	}
	fmt.Printf("Stored event %s of contact %s (dispatched: %t)\n", response.ID, response.ContactID, response.Dispatched)
}
