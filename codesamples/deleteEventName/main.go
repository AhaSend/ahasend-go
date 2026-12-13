package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/AhaSend/ahasend-go/api"
	"github.com/google/uuid"
)

func main() {
	client := api.NewAPIClient(api.WithAPIKey(os.Getenv("AHASEND_API_KEY")))
	accountID := uuid.MustParse(os.Getenv("AHASEND_ACCOUNT_ID"))
	ctx := context.Background()

	// A name with the day of a last event cannot be deleted yet.
	response, _, err := client.EventsAPI.DeleteEventName(ctx, accountID, "order.created")
	if err != nil {
		log.Fatalf("Error deleting event name: %v", err)
	}
	fmt.Println(response.Message)
}
