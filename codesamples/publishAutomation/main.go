package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/AhaSend/ahasend-go/api"
	"github.com/google/uuid"
)

func main() {
	client := api.NewAPIClient(api.WithAPIKey(os.Getenv("AHASEND_API_KEY")))
	accountID := uuid.MustParse(os.Getenv("AHASEND_ACCOUNT_ID"))
	ctx := context.Background()

	automationID := uuid.MustParse("11111111-1111-4111-8111-111111111111")

	// 3 is the Revision of the automation that the change is made from.
	// When a later save changed it, the API refuses the publish with 412.
	_, httpResponse, err := client.AutomationsAPI.PublishAutomation(ctx, accountID, automationID, api.WithIfMatchRevision(3))
	if err != nil {
		log.Fatalf("Error publishing automation: %v", err)
	}
	if httpResponse.StatusCode == http.StatusAccepted {
		fmt.Println("waiting for the content checks")
		return
	}
	fmt.Println("published")
}
