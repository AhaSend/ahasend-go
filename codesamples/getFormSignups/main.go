package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/AhaSend/ahasend-go"
	"github.com/AhaSend/ahasend-go/api"
	"github.com/AhaSend/ahasend-go/models/common"
	"github.com/AhaSend/ahasend-go/models/requests"
	"github.com/google/uuid"
)

func main() {
	client := api.NewAPIClient(api.WithAPIKey(os.Getenv("AHASEND_API_KEY")))
	accountID := uuid.MustParse(os.Getenv("AHASEND_ACCOUNT_ID"))
	ctx := context.Background()

	formID := uuid.MustParse("11111111-1111-4111-8111-111111111111")

	// The people who signed up and have not confirmed. Leave Status nil for
	// all sign-ups.
	params := requests.GetFormSignupsParams{Status: ahasend.String(common.FormSignupStatusWaiting)}
	for {
		response, _, err := client.FormsAPI.GetFormSignups(ctx, accountID, formID, params)
		if err != nil {
			log.Fatalf("Error listing form sign-ups: %v", err)
		}
		for _, signup := range response.Data {
			fmt.Printf("%s signed up on %s\n", signup.Email, signup.SignedUpAt.Format("2006-01-02"))
			if email := signup.LastConfirmationEmail; email != nil && email.Reason != nil {
				fmt.Printf("  confirmation email %s: %s\n", email.Status, *email.Reason)
			}
		}
		if !response.Pagination.HasMore || response.Pagination.NextCursor == nil {
			break
		}
		params.After = response.Pagination.NextCursor
	}
}
