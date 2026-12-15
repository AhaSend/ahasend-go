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

	listID := uuid.MustParse("11111111-1111-4111-8111-111111111111")

	// Fields you leave nil come from your Branding and the first texts of the
	// form's language. The new form is off until you publish it.
	response, _, err := client.FormsAPI.CreateForm(ctx, accountID, requests.CreateFormRequest{
		Name:    "Newsletter sign-up",
		ListIDs: []uuid.UUID{listID},
		From: requests.FormSenderInput{
			Email: ahasend.String("news@example.com"),
			Name:  ahasend.String("Example News"),
		},
		Content: &requests.FormContentInput{
			Heading:    ahasend.String("Get our monthly news"),
			PrivacyURL: ahasend.String("https://example.com/privacy"),
		},
	})
	if err != nil {
		log.Fatalf("Error creating form: %v", err)
	}
	fmt.Printf("Created form %s (%s)\n", response.ID, response.State)
}
