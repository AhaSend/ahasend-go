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

	// The records of one address, also those of a deleted contact.
	params := requests.GetConsentRecordsParams{Email: ahasend.String("ada@example.com")}
	for {
		response, _, err := client.ConsentRecordsAPI.GetConsentRecords(ctx, accountID, params)
		if err != nil {
			log.Fatalf("Error listing consent records: %v", err)
		}
		for _, record := range response.Data {
			fmt.Printf("%s: %s on %s\n", record.ID, record.Source, record.SignedUpAt.Format("2006-01-02"))
		}
		if !response.Pagination.HasMore || response.Pagination.NextCursor == nil {
			break
		}
		params.After = response.Pagination.NextCursor
	}
}
