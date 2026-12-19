//go:build ignore

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/AhaSend/ahasend-go/webhooks"
)

func main() {
	// Get webhook secret from environment variable
	webhookSecret := os.Getenv("AHASEND_WEBHOOK_SECRET")
	if webhookSecret == "" {
		log.Fatal("AHASEND_WEBHOOK_SECRET environment variable is required")
	}

	// Create webhook verifier
	verifier, err := webhooks.NewWebhookVerifier(webhookSecret)
	if err != nil {
		log.Fatalf("Failed to create webhook verifier: %v", err)
	}

	// Create HTTP handler for webhook endpoint
	http.HandleFunc("/webhooks/ahasend", webhookHandler(verifier))

	// Start the server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting webhook server on port %s", port)
	log.Printf("Webhook endpoint: http://localhost:%s/webhooks/ahasend", port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// webhookHandler creates an HTTP handler function for processing AhaSend webhooks
func webhookHandler(verifier *webhooks.WebhookVerifier) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only accept POST requests
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Parse and verify the webhook
		event, err := verifier.ParseRequest(r)
		if err != nil {
			// The SDK wraps these errors, so match them with errors.Is.
			switch {
			case errors.Is(err, webhooks.ErrUnknownEventType):
				// The request is signed, but this SDK version does not know the
				// event type. Acknowledge it: AhaSend can add event types at any
				// time, and when more than 100 attempts in a row fail, retries
				// included, the webhook or route is automatically disabled.
				log.Printf("Ignoring webhook: %v", err)
				w.WriteHeader(http.StatusOK)
			case errors.Is(err, webhooks.ErrMissingHeaders), errors.Is(err, webhooks.ErrInvalidSignature),
				errors.Is(err, webhooks.ErrExpiredTimestamp), errors.Is(err, webhooks.ErrInvalidTimestamp):
				log.Printf("Failed to verify webhook: %v", err)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
			case errors.Is(err, webhooks.ErrInvalidPayload):
				log.Printf("Failed to parse webhook: %v", err)
				http.Error(w, "Bad Request", http.StatusBadRequest)
			default:
				log.Printf("Failed to read webhook: %v", err)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
			return
		}

		// Process the event based on its type
		if err := processWebhookEvent(event); err != nil {
			log.Printf("Failed to process webhook event: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// Return success response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "success"})
	}
}

// processWebhookEvent handles different types of webhook events
func processWebhookEvent(event webhooks.WebhookEvent) error {
	// Log the event type and timestamp
	log.Printf("Received webhook event: %s at %s", event.GetType(), event.GetTimestamp())

	// Handle different event types
	switch e := event.(type) {
	case *webhooks.MessageReceptionEvent:
		return handleMessageReception(e)

	case *webhooks.MessageDeliveredEvent:
		return handleMessageDelivered(e)

	case *webhooks.MessageTransientErrorEvent:
		return handleMessageTransientError(e)

	case *webhooks.MessageFailedEvent:
		return handleMessageFailed(e)

	case *webhooks.MessageBouncedEvent:
		return handleMessageBounced(e)

	case *webhooks.MessageSuppressedEvent:
		return handleMessageSuppressed(e)

	case *webhooks.MessageOpenedEvent:
		return handleMessageOpened(e)

	case *webhooks.MessageClickedEvent:
		return handleMessageClicked(e)

	case *webhooks.MessageUnsubscribedEvent:
		return handleMessageUnsubscribed(e)

	case *webhooks.MessageComplainedEvent:
		return handleMessageComplained(e)

	case *webhooks.SuppressionCreatedEvent:
		return handleSuppressionCreated(e)

	case *webhooks.SuppressionDeletedEvent:
		return handleSuppressionDeleted(e)

	case *webhooks.DomainDNSErrorEvent:
		return handleDomainDNSError(e)

	case *webhooks.DomainSendingTypeChangedEvent:
		return handleDomainSendingTypeChanged(e)

	case *webhooks.ContactCreatedEvent:
		return handleContactCreated(e)

	case *webhooks.ContactUpdatedEvent:
		return handleContactUpdated(e)

	case *webhooks.ContactDeletedEvent:
		return handleContactDeleted(e)

	case *webhooks.ContactAddedToListEvent:
		return handleContactMembership("Contact added to list", e.Data)

	case *webhooks.ContactRemovedFromListEvent:
		return handleContactMembership("Contact removed from list", e.Data)

	case *webhooks.ContactSubscribedEvent:
		return handleContactMembership("Contact subscribed", e.Data)

	case *webhooks.ContactUnsubscribedEvent:
		return handleContactMembership("Contact unsubscribed", e.Data)

	case *webhooks.ContactComplainedEvent:
		return handleContactComplained(e)

	case *webhooks.RouteMessageEvent:
		return handleRouteMessage(e)

	default:
		log.Printf("Unhandled event type: %s", event.GetType())
		return nil
	}
}

// Message event handlers

func handleMessageReception(event *webhooks.MessageReceptionEvent) error {
	log.Printf("📬 Email queued for delivery:")
	log.Printf("  From: %s", event.Data.From)
	log.Printf("  To: %s", event.Data.Recipient)
	log.Printf("  Subject: %s", event.Data.Subject)
	log.Printf("  ID: %s", event.Data.ID)

	// TODO: Add your business logic here
	// For example, update message status in database

	return nil
}

func handleMessageDelivered(event *webhooks.MessageDeliveredEvent) error {
	log.Printf("✅ Email delivered successfully:")
	log.Printf("  To: %s", event.Data.Recipient)
	log.Printf("  Subject: %s", event.Data.Subject)
	log.Printf("  ID: %s", event.Data.ID)

	// TODO: Add your business logic here
	// For example, mark message as delivered in your system

	return nil
}

func handleMessageTransientError(event *webhooks.MessageTransientErrorEvent) error {
	log.Printf("⚠️ Temporary delivery issue (will retry):")
	log.Printf("  To: %s", event.Data.Recipient)
	log.Printf("  Subject: %s", event.Data.Subject)

	// TODO: Add your business logic here
	// For example, log the temporary failure for monitoring

	return nil
}

func handleMessageFailed(event *webhooks.MessageFailedEvent) error {
	log.Printf("❌ Email delivery failed permanently:")
	log.Printf("  To: %s", event.Data.Recipient)
	log.Printf("  Subject: %s", event.Data.Subject)
	log.Printf("  ID: %s", event.Data.ID)

	// TODO: Add your business logic here
	// For example, notify the sender or update customer records

	return nil
}

func handleMessageBounced(event *webhooks.MessageBouncedEvent) error {
	log.Printf("🔙 Email bounced:")
	log.Printf("  To: %s", event.Data.Recipient)
	log.Printf("  Subject: %s", event.Data.Subject)

	// The delivery attempt is optional and nil more often than not: no object
	// is sent when no SMTP attempt was recorded, and an explicit null means the
	// same as a missing field. Never treat the absence as an error.
	if attempt := event.Data.DeliveryAttempt; attempt != nil {
		// 0 is a real code — it means response content was recorded without an
		// SMTP code — so report it rather than testing for truthiness.
		log.Printf("  SMTP code: %d", attempt.SMTPCode)
		if attempt.EnhancedStatusCode != nil {
			log.Printf("  Enhanced status code: %s", *attempt.EnhancedStatusCode)
		}

		// The set of classifications is open, so handle the buckets you care
		// about and keep a fallback for values this SDK predates.
		if attempt.Classification != nil {
			switch *attempt.Classification {
			case webhooks.ClassificationInvalidRecipient, webhooks.ClassificationBadDomain:
				log.Printf("  Permanent addressing failure — stop sending to this address")
			case webhooks.ClassificationQuotaIssues:
				log.Printf("  Mailbox is full — worth retrying later")
			default:
				log.Printf("  Classification: %s", *attempt.Classification)
			}
		}

		// Response and Description are deliberately not logged: they are
		// free-form diagnostic text that routinely embeds the recipient and
		// parts of the message. Branch on the codes and the classification.
	} else {
		log.Printf("  No delivery attempt was recorded for this bounce")
	}

	// TODO: Add your business logic here
	// For example, mark email address as invalid

	return nil
}

func handleMessageSuppressed(event *webhooks.MessageSuppressedEvent) error {
	log.Printf("🚫 Email suppressed (not sent):")
	log.Printf("  To: %s", event.Data.Recipient)
	log.Printf("  Subject: %s", event.Data.Subject)

	// TODO: Add your business logic here
	// For example, log why the email was suppressed

	return nil
}

func handleMessageOpened(event *webhooks.MessageOpenedEvent) error {
	log.Printf("👀 Email opened:")
	log.Printf("  By: %s", event.Data.Recipient)
	log.Printf("  Subject: %s", event.Data.Subject)

	if event.Data.UserAgent != nil {
		log.Printf("  User Agent: %s", *event.Data.UserAgent)
	}
	if event.Data.IP != nil {
		log.Printf("  IP: %s", *event.Data.IP)
	}
	log.Printf("  Is Bot: %v", event.Data.IsBot)

	// TODO: Add your business logic here
	// For example, track engagement metrics

	return nil
}

func handleMessageClicked(event *webhooks.MessageClickedEvent) error {
	log.Printf("🔗 Link clicked in email:")
	log.Printf("  By: %s", event.Data.Recipient)
	log.Printf("  URL: %s", event.Data.URL)
	log.Printf("  Subject: %s", event.Data.Subject)
	log.Printf("  User Agent: %s", event.Data.UserAgent)
	log.Printf("  IP: %s", event.Data.IP)
	log.Printf("  Is Bot: %v", event.Data.IsBot)

	// TODO: Add your business logic here
	// For example, track click-through rates

	return nil
}

func handleMessageUnsubscribed(event *webhooks.MessageUnsubscribedEvent) error {
	log.Printf("👋 Recipient unsubscribed from an email:")
	log.Printf("  Email: %s", event.Data.Recipient)
	if event.Data.Unsubscribe != nil {
		log.Printf("  Method: %s", event.Data.Unsubscribe.Method)
	}
	if event.Data.CampaignID != nil {
		log.Printf("  Campaign: %s", *event.Data.CampaignID)
	}
	// ListID and SegmentID are nil when the campaign did not reach the
	// recipient through a list or a segment.
	if event.Data.ListID != nil {
		log.Printf("  List: %s", *event.Data.ListID)
	}
	if event.Data.SegmentID != nil {
		log.Printf("  Segment: %s", *event.Data.SegmentID)
	}
	// AutomationID and StepID are set for an email of an automation.
	if event.Data.AutomationID != nil {
		log.Printf("  Automation: %s", *event.Data.AutomationID)
	}
	if event.Data.StepID != nil {
		log.Printf("  Step: %s", *event.Data.StepID)
	}

	// The event repeats for every unsubscribe request AhaSend accepts, so
	// drop repeats by event type and Data.ID.

	// TODO: Add your business logic here

	return nil
}

func handleMessageComplained(event *webhooks.MessageComplainedEvent) error {
	log.Printf("🚩 Email reported as spam:")
	log.Printf("  Email: %s", event.Data.Recipient)
	logComplaint(event.Data.Complaint)

	// TODO: Add your business logic here
	// For example, review the email's content and audience

	return nil
}

// logComplaint logs a spam complaint report. The set of reporters is open,
// so keep a fallback for mailbox providers this SDK predates.
func logComplaint(complaint *webhooks.WebhookComplaint) {
	if complaint == nil {
		return
	}
	log.Printf("  Feedback type: %s", complaint.FeedbackType)
	switch complaint.Reporter {
	case webhooks.ComplaintReporterYahoo, webhooks.ComplaintReporterMicrosoft, webhooks.ComplaintReporterComcast,
		webhooks.ComplaintReporterTelenet, webhooks.ComplaintReporterValidity:
		log.Printf("  Reporter: %s", complaint.Reporter)
	default:
		log.Printf("  Reporter (not known to this SDK version): %s", complaint.Reporter)
	}
}

// Suppression event handlers

func handleSuppressionCreated(event *webhooks.SuppressionCreatedEvent) error {
	log.Printf("⛔ Email address suppressed:")
	log.Printf("  Email: %s", event.Data.Recipient)
	log.Printf("  Reason: %s", event.Data.Reason)
	log.Printf("  Domain: %s", event.Data.SendingDomain)
	log.Printf("  Expires: %s", event.Data.ExpiresAt)

	// TODO: Add your business logic here
	// For example, update your email list to avoid sending to this address

	return nil
}

func handleSuppressionDeleted(event *webhooks.SuppressionDeletedEvent) error {
	log.Printf("♻️ Suppression deleted:")
	log.Printf("  Email: %s", event.Data.Recipient)
	log.Printf("  Domain: %s", event.Data.SendingDomain)
	log.Printf("  Deleted by: %s", event.Data.Origin)

	// TODO: Add your business logic here
	// For example, allow sending to this address again

	return nil
}

// Domain event handlers

func handleDomainDNSError(event *webhooks.DomainDNSErrorEvent) error {
	log.Printf("🔴 Domain DNS configuration error:")
	log.Printf("  Domain: %s", event.Data.Domain)
	log.Printf("  SPF Valid: %v", event.Data.SPFValid)
	log.Printf("  DKIM Valid: %v", event.Data.DKIMValid)
	log.Printf("  DMARC Valid: %v", event.Data.DMARCValid)
	log.Printf("  Last Checked: %s", event.Data.DNSLastCheckedAt)

	// TODO: Add your business logic here
	// For example, alert your operations team

	return nil
}

func handleDomainSendingTypeChanged(event *webhooks.DomainSendingTypeChangedEvent) error {
	log.Printf("🔀 Domain sending type changed:")
	log.Printf("  Domain: %s", event.Data.Domain)
	log.Printf("  Previous sending type: %s", event.Data.PreviousSendingType)
	log.Printf("  Sending type: %s", event.Data.SendingType)

	// The set of sources is open, so keep a fallback for sources this SDK
	// predates.
	switch event.Data.Source {
	case webhooks.DomainSendingTypeChangeSourceCustomer:
		log.Printf("  Changed by: you, in the dashboard or through the API")
	case webhooks.DomainSendingTypeChangeSourceAdmin:
		log.Printf("  Changed by: AhaSend support")
	case webhooks.DomainSendingTypeChangeSourceAutomatic:
		log.Printf("  Changed by: AhaSend, because the domain sent marketing email")
	default:
		log.Printf("  Source (not known to this SDK version): %s", event.Data.Source)
	}

	// TODO: Add your business logic here
	// For example, record the new sending type of the domain

	return nil
}

// Contact event handlers

func handleContactCreated(event *webhooks.ContactCreatedEvent) error {
	log.Printf("👤 Contact created:")
	log.Printf("  Email: %s", event.Data.Contact.Email)
	log.Printf("  Origin: %s", event.Data.Origin)

	// Attribute values can be any JSON value, so check their type.
	if plan, ok := event.Data.Contact.Attributes["plan"].(string); ok {
		log.Printf("  Plan: %s", plan)
	}

	// TODO: Add your business logic here

	return nil
}

func handleContactUpdated(event *webhooks.ContactUpdatedEvent) error {
	log.Printf("✏️ Contact updated:")
	log.Printf("  Email: %s", event.Data.Contact.Email)
	log.Printf("  Origin: %s", event.Data.Origin)

	// The set of changed fields is open, so keep a fallback.
	for _, field := range event.Data.ChangedFields {
		switch field {
		case webhooks.ChangedFieldEmail:
			log.Printf("  New email: %s", event.Data.Contact.Email)
		case webhooks.ChangedFieldAttributes:
			log.Printf("  Attributes changed")
		default:
			log.Printf("  Changed: %s", field)
		}
	}

	// A handler that writes the contact back through the API receives its
	// own write as a new contact.updated with origin "api". Skip the write
	// when the contact already has the values you want.
	if event.Data.Origin == webhooks.OriginAPI {
		log.Printf("  Changed through the API")
	}

	// TODO: Add your business logic here

	return nil
}

func handleContactDeleted(event *webhooks.ContactDeletedEvent) error {
	log.Printf("🗑️ Contact deleted:")
	log.Printf("  Email: %s", event.Data.Contact.Email)
	log.Printf("  Origin: %s", event.Data.Origin)

	// TODO: Add your business logic here
	// The contact's list memberships are deleted with it

	return nil
}

// handleContactMembership handles the contact events that can be about a list
// membership.
func handleContactMembership(title string, data webhooks.ContactListEventData) error {
	log.Printf("📋 %s:", title)
	log.Printf("  Email: %s", data.Contact.Email)
	log.Printf("  Origin: %s", data.Origin)

	// List is nil when the event is about the contact's unsubscribe from all
	// lists, rather than about one list.
	if data.List == nil {
		log.Printf("  All lists (unsubscribed from all: %v)", data.Contact.Unsubscribed)
	} else {
		log.Printf("  List: %s (%s)", data.List.Name, data.List.ID)
		if data.ListContact != nil {
			log.Printf("  Status: %s", data.ListContact.SubscriptionStatus)
		}
		if data.PreviousSubscriptionStatus != nil {
			log.Printf("  Previous status: %s", *data.PreviousSubscriptionStatus)
		}
	}
	if data.CampaignID != nil {
		log.Printf("  Campaign: %s", *data.CampaignID)
	}
	if data.AutomationID != nil {
		log.Printf("  Automation: %s", *data.AutomationID)
	}

	// TODO: Add your business logic here
	// For example, sync the membership to your CRM

	return nil
}

func handleContactComplained(event *webhooks.ContactComplainedEvent) error {
	if err := handleContactMembership("Contact reported an email as spam", event.Data); err != nil {
		return err
	}
	logComplaint(event.Data.Complaint)

	return nil
}

// Route event handler (for inbound emails)

func handleRouteMessage(event *webhooks.RouteMessageEvent) error {
	log.Printf("📨 Inbound email received:")
	log.Printf("  From: %s", event.Data.From)
	log.Printf("  To: %s", event.Data.To)
	log.Printf("  Subject: %s", event.Data.Subject)
	log.Printf("  Size: %d bytes", event.Data.Size)

	if event.Data.SpamScore != nil {
		log.Printf("  Spam Score: %.2f", *event.Data.SpamScore)
	}

	log.Printf("  Bounce: %v", event.Data.Bounce)

	// Process attachments if any
	if len(event.Data.Attachments) > 0 {
		log.Printf("  Attachments: %d", len(event.Data.Attachments))
		for i, attachment := range event.Data.Attachments {
			log.Printf("    [%d] %s (%s, disposition: %q)", i+1, attachment.Filename, attachment.ContentType, attachment.Disposition)
		}
	}

	// TODO: Add your business logic here
	// For example, create a support ticket, process an auto-reply, etc.

	return nil
}

// Example: Advanced webhook processing with database integration
func exampleEventTypeChecks(event webhooks.WebhookEvent) {
	// This is a placeholder to show how you might integrate with a database

	// Check if it's a message event
	if webhooks.IsMessageEvent(event) {
		// Extract common message data
		if messageData := webhooks.GetMessageEventData(event); messageData != nil {
			// Update your database. messageData.ID is the message's ID, which
			// GetMessageByAPIID takes. For a message sent through the API it
			// is the ID that the send returned; for a campaign message it
			// only identifies that message's events.
			// db.UpdateMessageStatus(messageData.ID, event.GetType(), event.GetTimestamp())
			fmt.Printf("Would update message %s with status %s\n", messageData.ID, event.GetType())
		}
	}

	// Keep your contact records in sync
	if webhooks.IsContactEvent(event) {
		fmt.Printf("Would sync contact after %s\n", event.GetType())
	}

	// Handle suppression events specially
	if webhooks.IsSuppressionEvent(event) {
		if suppEvent, ok := event.(*webhooks.SuppressionCreatedEvent); ok {
			// Update your email list
			// db.MarkEmailAsSuppressed(suppEvent.Data.Recipient, suppEvent.Data.Reason)
			fmt.Printf("Would mark %s as suppressed\n", suppEvent.Data.Recipient)
		}
	}
}

// Example: Webhook endpoint with custom error handling and logging
func exampleAdvancedWebhookHandler(verifier *webhooks.WebhookVerifier) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Add request ID for tracing
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = fmt.Sprintf("webhook-%d", time.Now().UnixNano())
		}

		log.Printf("[%s] Received webhook request from %s", requestID, r.RemoteAddr)

		// Parse and verify
		event, err := verifier.ParseRequest(r)
		if err != nil {
			log.Printf("[%s] Webhook verification failed: %v", requestID, err)

			// Return appropriate status codes. The SDK wraps these errors, so
			// match them with errors.Is.
			switch {
			case errors.Is(err, webhooks.ErrUnknownEventType):
				// Signed, but unknown to this SDK version: acknowledge it.
				w.WriteHeader(http.StatusOK)
			case errors.Is(err, webhooks.ErrExpiredTimestamp):
				// A timestamp outside tolerance is usually clock skew on either
				// side, but it can also be a replay probe - this check runs
				// before signature verification, so there is no event to
				// process. Widen the tolerance with SetTolerance if your clock
				// drifts.
				log.Printf("[%s] WARNING: webhook timestamp outside tolerance", requestID)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
			case errors.Is(err, webhooks.ErrInvalidSignature), errors.Is(err, webhooks.ErrMissingHeaders),
				errors.Is(err, webhooks.ErrInvalidTimestamp):
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
			default:
				http.Error(w, "Bad Request", http.StatusBadRequest)
			}
			return
		}

		// Log successful verification
		log.Printf("[%s] Webhook verified: type=%s timestamp=%s",
			requestID, event.GetType(), event.GetTimestamp())

		// Process asynchronously to return quickly
		go func() {
			if err := processWebhookEvent(event); err != nil {
				log.Printf("[%s] Failed to process event: %v", requestID, err)
				// Could add retry logic or dead letter queue here
			}
		}()

		// Return success immediately
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":     "accepted",
			"request_id": requestID,
		})
	}
}
