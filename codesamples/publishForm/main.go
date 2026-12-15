package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/AhaSend/ahasend-go/api"
	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/google/uuid"
)

func main() {
	client := api.NewAPIClient(api.WithAPIKey(os.Getenv("AHASEND_API_KEY")))
	accountID := uuid.MustParse(os.Getenv("AHASEND_ACCOUNT_ID"))
	ctx := context.Background()

	formID := uuid.MustParse("11111111-1111-4111-8111-111111111111")

	response, _, err := client.FormsAPI.PublishForm(ctx, accountID, formID)
	if err != nil {
		log.Fatalf("Error publishing form: %v", err)
	}
	// A form that needs a content check goes online when it passes. Call
	// GetForm later to see the result.
	if response.Publish != nil && response.Publish.Status == common.FormPublishStatusPublishing {
		fmt.Println("The form goes online when it passes the content check")
		return
	}
	fmt.Printf("The form is %s at %s\n", response.State, response.URLs.Page)
}
