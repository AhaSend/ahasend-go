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

	formID := uuid.MustParse("11111111-1111-4111-8111-111111111111")

	// The form's page and embed say that sign-ups are closed.
	response, _, err := client.FormsAPI.TurnOffForm(ctx, accountID, formID)
	if err != nil {
		log.Fatalf("Error turning the form off: %v", err)
	}
	fmt.Printf("%s is %s\n", response.Name, response.State)
}
