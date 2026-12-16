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

	formID := uuid.MustParse("11111111-1111-4111-8111-111111111111")

	// Only the fields you set change; this request sends
	// {"design":{"button":"#0f766e"}}. Visitors see the change after the next
	// publish.
	response, _, err := client.FormsAPI.UpdateForm(ctx, accountID, formID, requests.UpdateFormRequest{
		Design: &requests.FormDesignInput{
			Button: ahasend.String("#0f766e"),
		},
	})
	if err != nil {
		log.Fatalf("Error updating form: %v", err)
	}
	fmt.Printf("Updated form %s; unpublished changes: %t\n", response.Name, response.UnpublishedChanges)
}
