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

	params := requests.GetFormsParams{Limit: ahasend.Int32(50)}
	for {
		response, _, err := client.FormsAPI.GetForms(ctx, accountID, params)
		if err != nil {
			log.Fatalf("Error listing forms: %v", err)
		}
		for _, form := range response.Data {
			fmt.Printf("%s %s: %d sign-ups, %d confirmed\n", form.Name, form.State, form.Signups, form.Confirmations)
		}
		if !response.Pagination.HasMore || response.Pagination.NextCursor == nil {
			break
		}
		params.After = response.Pagination.NextCursor
	}
}
