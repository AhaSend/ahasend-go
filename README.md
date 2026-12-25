# AhaSend Go SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/AhaSend/ahasend-go.svg)](https://pkg.go.dev/github.com/AhaSend/ahasend-go)
[![License: MIT](https://img.shields.io/github/license/ahasend/ahasend-go)](https://opensource.org/licenses/MIT)

The Go SDK for the [AhaSend](https://ahasend.com) API. Use it to send email and custom events, and to manage templates, contacts, contact fields, lists, sign-up forms, consent records, segments, campaigns, automations, domains, webhooks, routes, suppressions and sub accounts.

It also:

- Keeps under the API's rate limits.
- Retries failed requests, waiting longer between each try.
- Adds an idempotency key to every create request, so a retried request is not applied twice.
- Checks and reads webhook requests.

## Install

```bash
go get github.com/AhaSend/ahasend-go
```

Requires Go 1.18 or later.

## Send an email

```go
package main

import (
    "context"
    "log"
    "os"

    "github.com/AhaSend/ahasend-go"
    "github.com/AhaSend/ahasend-go/api"
    "github.com/AhaSend/ahasend-go/models/common"
    "github.com/AhaSend/ahasend-go/models/requests"
    "github.com/google/uuid"
)

func main() {
    accountID, err := uuid.Parse(os.Getenv("AHASEND_ACCOUNT_ID"))
    if err != nil {
        log.Fatalf("invalid AHASEND_ACCOUNT_ID: %v", err)
    }

    client := api.NewAPIClient(api.WithAPIKey(os.Getenv("AHASEND_API_KEY")))

    message := requests.CreateMessageRequest{
        From:        common.SenderAddress{Email: "sender@yourdomain.com"},
        Recipients:  []common.Recipient{{Email: "recipient@example.com"}},
        Subject:     "Hello from AhaSend",
        HtmlContent: ahasend.String("<h1>Welcome</h1>"),
        TextContent: ahasend.String("Welcome"),
    }

    response, _, err := client.MessagesAPI.CreateMessage(context.Background(), accountID, message)
    if err != nil {
        log.Fatal(err)
    }

    if len(response.Data) > 0 && response.Data[0].ID != nil {
        log.Printf("sent, message ID %s", *response.Data[0].ID)
    }
}
```

Every message is checked before it is sent, by `CreateMessage`, `CreateConversationMessage` and `CreateTemplateMessage` alike:

- A message whose content cannot be rendered with a recipient's values, calls `random`, `randrange`, `lipsum` or `now`, uses `namespace`, passes a work, output, memory or time limit, or has a recipient address the check cannot read is refused with 400, and nothing of the request is sent. The message reads `<email>: the message could not be rendered: <reason>`, or has no `<email>: ` when no recipient had started rendering.
- When the check cannot run, or when a request with an idempotency key has a result that is not known yet, the API answers 503 with a `Retry-After`. The SDK sends the request again with the same idempotency key, as [Settings](#settings) describes for retries. A retry with the same key sends each message at most one time.

## Send from a template

A transactional template, made in the dashboard or through the API, holds the subject, the preview text and both bodies. `CreateTemplateMessage` names the template, and each recipient gives values for its variables:

```go
// Read the published copy, which sends use, to see which variables a send must give.
template, _, err := client.TemplatesAPI.GetPublishedTemplate(ctx, accountID, templateID)
if err != nil {
    log.Fatal(err)
}
for _, variable := range template.Variables {
    log.Printf("%s (required: %t, kind: %s)", variable.Name, variable.Required, variable.Kind)
}

message := requests.CreateTemplateMessageRequest{
    TemplateID: templateID,
    From:       &common.SenderAddress{Email: "sender@yourdomain.com"},
    Recipients: []common.Recipient{
        {
            Email:         "recipient@example.com",
            Substitutions: map[string]interface{}{"first_name": "Pat"},
        },
    },
}

response, _, err := client.MessagesAPI.CreateTemplateMessage(ctx, accountID, message)
```

Each variable's `Kind` says what shape of value to send:

- `responses.TemplateVariableKindValue`: text or a number that appears in the email, such as a first name.
- `responses.TemplateVariableKindCondition`: used only to decide whether a part of the email is shown. Send a value that is not empty, such as `true`, to make it set. Leave it out, or send `""`, `false`, `0`, `nil`, an empty slice or an empty map, to make it not set. The strings `"false"` and `"0"` make it set.
- `responses.TemplateVariableKindList`: a slice. A section of the email is repeated once for each element. `ItemFields` names the fields each element should have.

For example, if `items` has `ItemFields` `["name", "price"]`, send:

```go
Substitutions: map[string]interface{}{
    "items": []map[string]interface{}{
        {"name": "Linen shirt", "price": "€49"},
        {"name": "Canvas tote", "price": "€19"},
    },
},
```

A field an element does not have is taken from the recipient's substitution of the same name. If `ItemFields` is `["value"]`, the section shows each element as it is, so you can send plain values such as `[]string{"new", "sale"}`. A version published before kinds were recorded shows every variable as `value`.

A template can also hold a default sender and reply-to address: `template.From` and `template.ReplyTo`, each nil when the template has none. A send from a template with a sender can leave `From` nil:

```go
message := requests.CreateTemplateMessageRequest{
    TemplateID: templateID,
    // No From: the send uses the template's sender.
    Recipients: []common.Recipient{
        {
            Email:         "recipient@example.com",
            Substitutions: map[string]interface{}{"first_name": "Pat"},
        },
    },
}
```

- The template supplies the body. The request has no content fields and no request-level `Substitutions`.
- Leave `Subject` empty to use the template's published subject, or set it to replace it.
- Leave `From` nil to use the template's sender. A `From` replaces the template's sender and must have an `Email`.
- The template's reply-to applies to every send from it, with or without `From`, unless the request sets `ReplyTo` or a `reply-to` entry in `Headers`; either one replaces it.
- The template's sender is checked as a sender in the request is: its domain must be in your account, have valid DNS records and not be paused.
- Variable values come only from each recipient's `Substitutions`. Every recipient must give a value for each required variable.
- AhaSend fills in `email` and `unsubscribe_url` itself.
- In the HTML body, each value is HTML-escaped. Write `{{ name|safe }}` in the design to insert a value as HTML. The subject and the text body get values as they are.
- The send fails with:
  - 404 when the template does not exist.
  - 400 when neither the request nor the template has a subject, or the template has no published content.
  - 400 when neither the request nor the template has a sender.
  - 400 `template's published design holds a {{, {% or {# that cannot be rendered, fix it and publish it` when the published design cannot be rendered.
  - 400 `the template's default sender or reply-to is not valid, edit it on the template page and publish it` when a published value the send uses no longer passes the address checks.
  - 403 `this api key is not authorized to send messages` when the request has no sender and the API key cannot send from any domain.
  - 400 for the whole request when any recipient is missing a required variable.
  - 400 `<email>: the message could not be rendered: <reason>` when the check before sending refuses a message, and 503 when the check cannot run or the result of the request is not known yet, as for any send.
- Sending from a template needs only the normal send scope.

`client.TemplatesAPI.GetTemplates(ctx, accountID, requests.GetTemplatesParams{})` lists the account's templates, newest first. For the next page, pass the response's `Pagination.NextCursor` as `After`. For the previous page, pass `Pagination.PreviousCursor` as `Before`.

## Manage templates

A template has a published copy, which sends use, and can have a draft: changes that are not published yet. `TemplatesAPI` writes go to the draft, the same draft the dashboard edits. Set `Publish` to publish the draft in the same request, or call `PublishTemplate`:

```go
template, _, err := client.TemplatesAPI.CreateTemplate(ctx, accountID, requests.CreateTemplateRequest{
    Name:    "Password reset",
    Subject: ahasend.String("Reset your password, {{ first_name }}"),
    From:    &common.SenderAddress{Email: "hello@yourdomain.com"},
    Content: &requests.TemplateContentInput{
        HTML: ahasend.String(`<p>Hi {{ first_name }}, <a href="{{ reset_url }}">reset your password</a>.</p>`),
    },
    Publish: true,
})
```

- `Content.Markup` makes a `simple` template, `Content.MJML` an `advanced` template and `Content.HTML` an `html` template. A template with none of them must set `Editor`. The editor never changes after create.
- The design of a `simple` template is read and written as AhaSend Markup (AhaML), described in the [AhaML reference](https://ahasend.com/docs/send-api/ahaml). A read of one template or version, and the answer to a write, give it in `Content.Markup`; when AhaML cannot be made, `Content.Markup` is nil and `Content.MarkupError` says why. A write sets it with `Content.Markup`, and its HTML is made from the design. The answer to such a write lists warnings in `MarkupWarnings`, and refused AhaML gives an `*api.APIError` whose `Errors` list each problem with its line, column and path.
- MJML is compiled in strict mode. Images and stylesheets must use `https://` URLs, such as `https://example.com/logo.png`: the API cannot upload files. A template variable such as `{{ logo_url }}` is fine.
- Beside a new Markup, MJML or HTML, a nil `Content.Text` keeps a custom text, which must still render, and otherwise makes the text from the new HTML. Point `Content.Text` at `""` to make the text again from the new HTML.
- `UpdateTemplate` changes only the fields you set; the name changes at once. To clear a field, point it at the empty value: `ahasend.String("")` for `Subject` and `Preheader`, `&common.SenderAddress{}` for `From` (which also clears the reply-to) and `ReplyTo`. `Content.Text` pointing at `""` makes the text again from the HTML.
- A publish publishes the whole draft, including changes made in the dashboard.
- `GetTemplate` and every write return the working copy: the draft while one exists, and the published copy otherwise. So a template read, changed and sent back with `UpdateTemplate` builds on what was read. `GetPublishedTemplate` returns the published copy, which sends use, and `GetTemplates` lists the published copies. `Template.HasDraft` tells whether a draft exists, and `DiscardTemplateDraft` drops it.
- `GetTemplateVersions` lists the published versions, newest first, and `GetTemplateVersion` returns one with its content. `RestoreTemplateVersion` copies a version into the draft; set `Publish` to publish it too.
- The SDK sends an `Idempotency-Key` with `CreateTemplate`, `UpdateTemplate`, `PublishTemplate` and `RestoreTemplateVersion`, so a retried request is not applied twice.
- A write returns 503 when the template keeps changing while the request writes it, or when its AhaML cannot be read now. The SDK retries it a limited number of times, and a request with an idempotency key keeps the same key.
- Reads need the `templates:read` scope, writes `templates:write`, and `DeleteTemplate` needs `templates:delete`.

## Campaign templates

A campaign template is a design that a campaign copies when it is made from it. It is a different resource from a transactional template: it has no draft, no versions, no subject and no sender. `CampaignTemplatesAPI` writes change it at once:

```go
template, _, err := client.CampaignTemplatesAPI.CreateCampaignTemplate(ctx, accountID, requests.CreateCampaignTemplateRequest{
    Name: "Monthly newsletter",
    Content: &requests.TemplateContentInput{
        HTML: ahasend.String(`<p>Hi {{ first_name }}</p><p><a href="{{ unsubscribe_url }}">Unsubscribe</a></p>`),
    },
})
```

- `Content` follows the rules of transactional templates: `Content.Markup` makes a `simple` campaign template, `Content.MJML` an `advanced` one and `Content.HTML` an `html` one, a campaign template with none of them must set `Editor`, and the editor never changes. Without `Content`, the campaign template gets an empty design that the dashboard's editor opens.
- `UpdateCampaignTemplate` changes only the fields you set. Campaigns already made from the template keep their own copies.
- `ListCampaignTemplates` lists campaign templates without their content; `GetCampaignTemplate` returns it. A campaign can be made from a campaign template only when it has HTML.
- The SDK sends an `Idempotency-Key` with `CreateCampaignTemplate` and `UpdateCampaignTemplate`, so a retried request is not applied twice.
- A write that carries `Content.Markup` returns 503 when its AhaML cannot be read now. The SDK retries it a limited number of times with the same key; after that, retry after `RetryAfter` seconds.
- Campaign templates use the template scopes: `templates:read`, `templates:write` and `templates:delete`.

## Campaigns

A campaign sends a design to an audience: the lists in `ListIDs` and the segments in `SegmentIDs`, less the contacts of the lists in `ExcludeListIDs` and the members of the segments in `ExcludeSegmentIDs`. `CreateCampaign` makes a draft. Every field but `Name` can be set later, and the draft's `Issues` tell what is missing before it can be sent:

```go
campaign, _, err := client.CampaignsAPI.CreateCampaign(ctx, accountID, requests.CreateCampaignRequest{
    Name:              "October newsletter",
    Subject:           ahasend.String("Our news for October"),
    Preheader:         ahasend.String("Three things we shipped this month"),
    From:              &common.SenderAddress{Email: "news@yourdomain.com"},
    ListIDs:           []uuid.UUID{listID},
    SegmentIDs:        []uuid.UUID{segmentID},
    ExcludeListIDs:    []uuid.UUID{excludedListID},
    ExcludeSegmentIDs: []uuid.UUID{excludedSegmentID},
    TemplateID:        &campaignTemplateID,
})
if err != nil {
    log.Fatal(err)
}
for _, issue := range campaign.Issues {
    log.Printf("%s: %s", issue.Code, issue.Message)
}

_, _, err = client.CampaignsAPI.SendCampaign(ctx, accountID, campaign.ID, requests.SendCampaignRequest{})
if notReady, ok := api.AsCampaignNotReady(err); ok {
    for _, issue := range notReady.Issues {
        log.Printf("%s: %s", issue.Code, issue.Message)
    }
}
```

- The design comes from `Content`, from `Editor` alone (an empty design), or from a campaign template named by `TemplateID`. The copy is the campaign's own.
- An audience that is set needs at least one list or segment to send to, so `ListIDs` can be empty when `SegmentIDs` is set. A contact reached through a list and a segment gets one message. An exclusion wins: a contact with any membership of an excluded list, whatever its status, gets no message, and neither does a member of an excluded segment. A list or segment cannot be both included and excluded. See [Segments](#segments) for how segments behave.
- Only a draft (`common.CampaignStatusDraft`) can be changed or deleted. `UpdateCampaign` changes only the fields you set. To clear a field, point it at the empty value: `ahasend.String("")` for `Subject`, `Preheader` and `ReplyTo`, and `&common.SenderAddress{}` for `From`. The SDK sends each of them as `null`.
- A field that the API sends as `null` is nil: a campaign's `Subject`, `Preheader`, `From` and `ReplyTo` until they are set, and `Ready` and `Issues` unless the campaign is a draft. A draft that is ready has an empty `Issues`.
- `SendCampaign` sends now, or at `SendAt`. The campaign goes to `validating` and then through list validation and review, as a send from the dashboard does; read its `Status` and `StatusReason` with `GetCampaign`. The response's `Warnings` tell what the send accepted but you should know. To change the send time, call `UnscheduleCampaign` and send again.
- `SendCampaign` refuses a campaign with any issue with 400, and `TestCampaign` refuses a campaign with any issue but `unsubscribe_link_missing`. `api.AsCampaignNotReady(err)` returns the issues; every other refusal has only a message. The issue `text_unchecked` means the API could not check the text right now and clears by itself; the SDK does not retry a 400, so call again in a moment.
- A 409 means the campaign's status does not allow the request, a segment of the audience is being rebuilt, a segment refers to the draft you delete, or an earlier request with the same idempotency key is still running. The last case has the type `ErrorTypeIdempotencyConflict` and a `RetryAfter`; retry with the same key after it. A new call makes a new key, so to retry by hand, pass the key yourself with `api.WithIdempotencyKey` on both calls. `CreateCampaign`, `DuplicateCampaign` and an `UpdateCampaign` that changes the audience get the audience refusal while a segment of the audience is being rebuilt. That refusal is not stored for the key, so a retry with the same key runs again; call again in a minute.
- `TestCampaign` sends a test to up to 5 addresses. Its subject starts with `[TEST] `. An address that is one of your contacts gets that contact's fields; any other address gets placeholders. An account can send 50 test emails per day (UTC). Past that, the API answers 429; its message currently reads `daily test send limit reached`. The limit clears only when the UTC day changes, and the SDK retries the 429 as it retries any 429. A test is checked before it is sent as a message send is: a test the check refuses gets 400 with a message and nothing is sent, and a 503 when the check cannot run is retried with the same key. When `ResultUnknown` is true, the test may have gone out: the mail server's answer was lost, or an earlier request with the same idempotency key did not finish, and this request sent nothing. Check the inboxes before you send another.
- `DuplicateCampaign` makes a new draft from a campaign in any status.
- `GetCampaignStats` returns live counters and a stored report that is counted again from time to time. `Report` is nil until the first count, and each rate is nil while it has no base. `ListCampaignRecipients` lists the recipients in one `Status` or one `BounceClassification`, each a key of the report's `ByStatus` or `ByBounceClassification`.
- The SDK sends an `Idempotency-Key` with `CreateCampaign`, `UpdateCampaign`, `DuplicateCampaign`, `SendCampaign`, `UnscheduleCampaign` and `TestCampaign`, so a retried request is not applied twice.
- `Content` follows the rules of transactional templates: a `simple` design is written as AhaML in `Content.Markup`. `CreateCampaign` and `UpdateCampaign` return 503 when that AhaML cannot be read now. The SDK retries it a limited number of times with the same key; after that, retry after `RetryAfter` seconds.
- Scopes: `campaigns:read` to read campaigns, their stats and their recipients, `campaigns:write` to create, update and duplicate them, `campaigns:delete` to delete drafts, and `campaigns:send` to send, unschedule and test them.

## Segments

A segment is a saved set of rules over the account's contacts: their fields, their list memberships, and the campaigns they received, opened or clicked. AhaSend keeps its members up to date as that data changes. A definition holds conditions and groups of conditions. A condition on `attributes.<key>` needs a contact field with that key. `PreviewSegment` tries a definition without saving it, and `CreateSegment` saves it:

```go
definition := common.SegmentDefinition{
    SchemaVersion: common.SegmentSchemaVersion,
    Match:         common.SegmentMatchAll,
    Conditions: []common.SegmentRule{
        {Condition: &common.SegmentCondition{
            Field: common.SegmentFieldList,
            Op:    common.SegmentOpIn,
            Value: &common.SegmentValue{String: ahasend.String(listID.String())},
        }},
        {Group: &common.SegmentGroup{
            Match: common.SegmentMatchAny,
            Conditions: []common.SegmentCondition{
                {
                    Field: "attributes.country",
                    Op:    common.SegmentOpEqual,
                    Value: &common.SegmentValue{String: ahasend.String("DE")},
                },
                {
                    Field: common.SegmentFieldCampaignCount,
                    Op:    common.SegmentOpOpenedAtLeast,
                    Value: &common.SegmentValue{Count: &common.SegmentCampaignCount{Count: 3, Since: "90 days ago"}},
                },
            },
        }},
    },
}

preview, _, err := client.SegmentsAPI.PreviewSegment(ctx, accountID, requests.PreviewSegmentRequest{
    Definition: definition,
    Timezone:   ahasend.String("Europe/Berlin"),
})
if err != nil {
    log.Fatal(err)
}
if preview.Count != nil {
    log.Printf("%d contacts match", *preview.Count)
}

segment, _, err := client.SegmentsAPI.CreateSegment(ctx, accountID, requests.CreateSegmentRequest{
    Name:       "Engaged customers",
    Definition: definition,
    Timezone:   ahasend.String("Europe/Berlin"),
})
if err != nil {
    log.Fatal(err)
}

// Later, when the segment is ready:
detail, _, err := client.SegmentsAPI.GetSegment(ctx, accountID, segment.ID)
if err != nil {
    log.Fatal(err)
}
if detail.MarketableCount != nil {
    log.Printf("A campaign to %s reaches %d contacts", detail.Name, *detail.MarketableCount)
}

members, _, err := client.SegmentsAPI.GetSegmentContacts(ctx, accountID, segment.ID, requests.GetSegmentContactsParams{})
if err != nil {
    log.Fatal(err)
}
for _, member := range members.Data {
    log.Println(member.Email)
}
```

- A segment's `State` is `common.SegmentStateBuilding` while its members are found: after `CreateSegment`, and after an `UpdateSegment` that changes `Definition` or `Timezone`. A large account can take some minutes. A campaign that uses a segment cannot be sent until the segment is ready. While a segment is building, `GetSegmentContacts` may still return the members of its previous rules. A segment in `common.SegmentStateFailed` has a `FailureReason`; any `UpdateSegment`, an empty one included, builds it again.
- `MemberCount` and `GetSegmentContacts` include every contact that matches the rules, whatever its consent. `MarketableCount` counts the members a campaign to the segment alone would reach, It is nil unless the segment is ready, and also when they cannot be counted within 10 seconds.
- On `UpdateCampaign`, each of `ListIDs`, `SegmentIDs`, `ExcludeListIDs` and `ExcludeSegmentIDs` is left as it is when it is nil, and replaced when it is not. A non-nil empty slice empties it: `ExcludeSegmentIDs: []uuid.UUID{}` removes every segment exclusion. The result needs at least one list or segment to send to.
- `CampaignRecipient.ListName` is a `*string`. It is nil when the contact was sent to from a segment, and then `SegmentID` and `SegmentName` name the segment. A contact reached through a list and a segment is recorded under the list.
- Scopes: `segments:read` to list and read segments, preview a definition, and list a segment's members or a contact's segments, `segments:write` to create and update segments, and `segments:delete` to delete them. `PreviewSegment`, `GetSegmentContacts` and `GetContactSegments` also need `contacts:read`.
- `CreateSegment` returns 409 when the account already has 100 segments, or when a list or campaign that the definition names is being changed. Unlike most writes, that refusal is not stored for the idempotency key, so a retry with the same key runs again, for example after you delete a segment. A 409 of type `ErrorTypeIdempotencyConflict` means an earlier request with the same key is still running; retry with the same key after its `RetryAfter`. `UpdateSegment` returns 409 while the segment is being changed, and `DeleteSegment` while the segment is being changed or a campaign still needs it. These refusals change nothing; call again later, or after the campaign no longer needs the segment.

## Events

A custom event is something that a contact did, such as `order.created`, with optional `Data`. An automation's run starts, waits for or ends on an event. No event needs a saved name, but `SaveEventName` gives the fields of a name's data their types, and each event of that name is then stored in those types:

```go
_, _, err := client.EventsAPI.SaveEventName(ctx, accountID, "order.created", requests.SaveEventNameRequest{
    Fields: common.EventNameFields{"total": common.EventFieldTypeNumber},
})
if err != nil {
    log.Fatal(err)
}

receipt, _, err := client.EventsAPI.SendEvent(ctx, accountID, requests.SendEventRequest{
    Event: "order.created",
    Email: ahasend.String("ada@example.com"),
    Data:  map[string]any{"order_id": "A-1042", "total": 129.5},
})
if err != nil {
    log.Fatal(err)
}
log.Printf("event %s of contact %s, dispatched: %t", receipt.ID, receipt.ContactID, receipt.Dispatched)

batch, _, err := client.EventsAPI.SendEventBatch(ctx, accountID, requests.SendEventBatchRequest{
    Data: []requests.SendEventRequest{
        {
            Event: "order.created",
            Email: ahasend.String("ada@example.com"),
            Data:  map[string]any{"order_id": "A-1043", "total": 49},
        },
        {
            Event:      "order.created",
            Email:      ahasend.String("grace@example.com"),
            ExternalID: ahasend.String("crm-2077"),
            Data:       map[string]any{"order_id": "A-1044", "total": 310},
        },
    },
})
if err != nil {
    log.Fatal(err)
}
log.Printf("%d stored, %d failed", batch.Stored, batch.Failed)
for _, result := range batch.Data {
    if result.Outcome == common.EventOutcomeFailed {
        log.Printf("event %d failed: %s", result.Position, result.Reason)
    }
}

events, _, err := client.EventsAPI.GetEvents(ctx, accountID, requests.GetEventsParams{
    Email: ahasend.String("ada@example.com"),
})
if err != nil {
    log.Fatal(err)
}
for _, event := range events.Data {
    log.Printf("%s at %s: %v", event.Event, event.OccurredAt.Format(time.RFC3339), event.Data)
}
```

- An event names its contact by `ContactID` alone, or by `Email`, `ExternalID` or both. An email or an external ID that the account has names its contact. When the account has neither, the email makes a new contact, with the external ID when the event has one, so an external ID alone must be one that the account has. An email and an external ID that name two different contacts are refused. An event never changes a contact that exists.
- `OccurredAt` is when the event happened, and the time that the API received it when nil. An event that happened more than 72 hours ago is stored without dispatch: it starts, wakes and ends no run, `Dispatched` is false, and its batch outcome is `common.EventOutcomeStoredNotDispatched`.
- `SendEvent` refuses an event, such as one with a value that does not fit the type of its field, with 400 and the reason, and stores nothing of it.
- The SDK sends an `Idempotency-Key` with `SendEvent` and `SendEventBatch`, and keeps it on its own retries, so a retried request stores its events once. Both the 202 and the 400 are stored for the key: an identical retry with the same key gets the same answer, a refusal included. Send a corrected event with a new key: a new call makes one, and when you pass keys with `api.WithIdempotencyKey`, pass a new one. A 409 of type `ErrorTypeIdempotencyConflict` means an earlier request with the same key is still running; retry with the same key after its `RetryAfter`.
- `SendEventBatch` takes up to 100 events and checks each one alone, as `SendEvent` does, so a refused event does not stop the others. Read `Stored`, `Failed`, and each result's `Outcome` and `Reason`; `Position` is the event's place in `Data`, from 0. An event that failed because of an error in AhaSend can go again in a new request, with a new key; an event refused for its data fails again.
- `SaveEventName` replaces all the types that the name had, and the types hold for the events that come after it; stored events stay as they are. `GetEventNames` lists the names that the account saved or has events of, each with its types and `LastEventOn`, the day of its last event. `DeleteEventName` returns 409 while the name has a `LastEventOn`. An account has at most 500 event names.
- `GetEvents` returns stored events, the latest received first. Name a contact with one of `ContactID`, `Email` and `ExternalID`, an event name with `Event`, or both; `FromTime` and `ToTime` bound the received time. Events are kept 180 days. A read that takes more than 15 seconds gets 503, which the SDK retries as any 5xx; a narrower `FromTime` and `ToTime` helps.
- Scopes: `events:send` to send events, `events:read` to read event names and stored events, `events:write` to save event names, and `events:delete` to delete them. `GetEvents` also needs `contacts:read`; sending events does not.

## Automations

An automation runs a series of steps for one contact at a time: it sends email, waits, checks conditions, waits for events, and writes the contact and its lists. A custom event, a change of a list membership, a segment's entry or exit, or a new contact starts a run. A `common.AutomationTypeMarketing` automation sends campaign templates to contacts who may get marketing email, and a `common.AutomationTypeTransactional` one sends transactional templates. Two operations try a definition without saving it. `PreviewAutomation` counts, for each trigger, the account's stored events of a window that the trigger matches and the runs that they would have started. `SimulateAutomation` runs the definition for one contact without acting, from a stored event of the contact or from a trigger position and data. `CreateAutomation` saves a definition as a draft, and `PublishAutomation` publishes the draft:

```go
definition := common.AutomationDefinition{
    SchemaVersion: common.AutomationSchemaVersion,
    Triggers: []common.AutomationTrigger{
        {Event: &common.AutomationEventTrigger{Event: "order.created"}},
    },
    // One run per order: another order.created event for the same order starts none.
    Entry: &common.AutomationEntry{
        Mode: common.AutomationEntryOnce,
        Key:  "trigger.data.order_id",
    },
    Start: "receipt",
    Steps: []common.AutomationStep{
        {SendEmail: &common.AutomationSendEmailStep{
            ID: "receipt",
            Config: &common.AutomationSendEmailConfig{
                TemplateID: templateID.String(), // a transactional template
                DomainID:   domainID.String(),
                From:       "orders",
                FromName:   "Shop",
            },
        }},
    },
}

automation, _, err := client.AutomationsAPI.CreateAutomation(ctx, accountID, requests.CreateAutomationRequest{
    Name:       "Order receipt",
    Type:       common.AutomationTypeTransactional,
    Definition: &definition,
})
if err != nil {
    log.Fatal(err)
}
// A draft can be unfinished, and a publish refuses it while it has problems.
if len(automation.Problems) > 0 {
    for _, problem := range automation.Problems {
        log.Printf("%s: %s", problem.Path, problem.Message)
    }
    return
}

// Publish only the revision that was read. A transactional automation is published at once.
_, _, err = client.AutomationsAPI.PublishAutomation(ctx, accountID, automation.ID,
    api.WithIfMatchRevision(automation.Revision))
var apiErr *api.APIError
if errors.As(err, &apiErr) && apiErr.Type == api.ErrorTypePreconditionFailed {
    log.Fatal("an update was saved after the automation was read; read it again")
}
if err != nil {
    log.Fatal(err)
}

// A publish leaves no draft, so test the published version. Sandbox emails are not delivered.
run, _, err := client.AutomationsAPI.TestAutomation(ctx, accountID, automation.ID, requests.TestAutomationRequest{
    Version: common.AutomationVersionPublished,
    Email:   ahasend.String("ada@example.com"),
    Data:    map[string]any{"order_id": "A-1042"},
    Sandbox: ahasend.Bool(true),
})
if err != nil {
    log.Fatal(err)
}

detail, _, err := client.AutomationsAPI.GetAutomationRun(ctx, accountID, automation.ID, run.ID)
if err != nil {
    log.Fatal(err)
}
log.Printf("run %s is %s", detail.ID, detail.Status)
for _, visit := range detail.Visits {
    log.Printf("step %s: %s", visit.StepID, visit.Outcome)
}
```

- `CreateAutomation` makes an automation in the state `draft`, with a first draft when the request has a `Definition`. `UpdateAutomation` changes the fields that the request names: a `Definition` replaces the draft, or makes one when the automation has none. `PublishAutomation` makes the draft the published version: new runs start on it, and the version that it replaces is retired, with its live runs finishing on it. The automation then has no draft until an update writes one.
- `Revision` is 1 for a new automation, and only an update raises it, by one; a publish and a change of state leave it as it is. Pass the `Revision` that you read to `UpdateAutomation` and `PublishAutomation` with `api.WithIfMatchRevision`: when an update was saved after the read, the API answers 412 (`api.ErrorTypePreconditionFailed`) and changes nothing. Without the option, the API checks no revision.
- A marketing automation with an email step answers the publish with 202, not 200: its draft is `validating` while the content checks of its emails run, and a published version stays in use until they pass. When an email does not pass, the draft is a draft again, and its `CheckNote` says which step it is and what to do. The `*http.Response` of `PublishAutomation` gives the status.
- A definition with a fault of structure, such as an unknown step type, a step ID used twice, a `Next` that names no step, or a loop, gets 400, and the message names each fault by its path, such as `steps[2].next.timeout`. Every other problem is saved with the draft. `Problems` names the first problems that the checks find, each with its `Path` and `Message`, and `ProblemsTotal` counts them all. `CreateAutomation`, `UpdateAutomation` and `GetAutomation` give them; the other answers have nil `Problems`. A publish refuses a draft with any problem with 400, and a test and a simulation refuse it too.
- An automation's `State` is `draft` until its first publish takes effect. A transactional automation, and a marketing one with no email step, is `active` when the publish answers 200. A marketing automation with an email step answers 202 and stays `draft` until the content checks of its emails pass. `PauseAutomation` makes an active or stopped automation `paused`: no run starts, and each live run holds in its step until a resume. `StopAutomation` makes an active or paused automation `stopped`: no run starts, and the live runs go on to their end. `ResumeAutomation` makes a paused or stopped automation `active` from then on. An event while the automation is paused or stopped starts no run, also after the resume.
- A run's `Status` is `active`, `paused` (held by a pause), `completed`, `exited`, `failed` or `cancelled`; the `common.AutomationRunStatus*` constants describe each. `GetAutomationRuns` and `GetContactAutomationRuns` list runs, the newest first, test runs included, and a run is kept 30 days after it ends. `GetAutomationRun` adds the run's step visits. `CancelAutomationRun` ends one live run, and `CancelAutomationRuns` answers 202 and ends every live run shortly after; neither changes the automation's state. `GetAutomationStatistics` counts each step's runs that are not test runs. Any count, `Exits` and `Messages` is nil when it is not read within 15 seconds, and `Messages` is also nil for a step that is not `send_email`, so check each for nil.
- `TestAutomation` starts a test run of the draft or the published version for one contact, also when the automation is not active. A test run acts for real on its contact; `Sandbox` makes its emails sandbox messages, which are not delivered. A test of the draft runs on a copy of it, and the trigger's filter does not apply to a test run. A test run has a clock of its own that only `SkipAutomationRunWait` moves, so no delay or time-out of a test run ends by itself, and `SendAutomationRunEvent` gives a test run at a `wait_for_event` step its event. Both name the step that the run waits in, so a repeat after the run moved on changes nothing, and both return 409 when the run is not a test run at that step.
- The IDs that a definition names (`ListID`, `SegmentID`, `TemplateID` and `DomainID`) are strings, not `uuid.UUID`, so that a stored draft decodes also when it holds an ID that is not valid, which `Problems` names. Set them with the ID's `String()`.
- `AutomationTrigger`, `AutomationExitRule` and `AutomationStep` hold one variant each: set exactly one field. A variant with an empty `Type` is written with its type. A trigger, exit rule or step whose type this SDK version does not know decodes into `Unknown` as the API sent it, and is written back as it is, so a definition that you read and update keeps it.
- Scopes: `automations:read` to list and read automations, their versions, statistics and runs, and to preview and simulate a definition; `automations:write` to create, update, publish, pause, resume, stop and test automations, to cancel runs and to move test runs on; `automations:delete` to delete automations. `GetAutomationRuns`, `GetAutomationRun`, `GetContactAutomationRuns`, `TestAutomation`, `PreviewAutomation` and `SimulateAutomation` also need `contacts:read`.
- `CreateAutomation` returns 409 when the account already has 100 automations. A write of an automation returns 409 when the automation could not be written now (`The automation is being changed. Try again in a moment.`), which changes nothing; call again. `DeleteAutomation` returns 409 while the automation has live runs, test runs included; `PublishAutomation` when the automation has no draft; `PauseAutomation`, `ResumeAutomation` and `StopAutomation` for an automation in another state; `CancelAutomationRun` when the run has ended; and `TestAutomation` when the version to test is missing or the run could not start for the contact. The refusals of `CreateAutomation` and `TestAutomation` are not stored for the idempotency key, so a retry with the same key runs again. A 409 of type `ErrorTypeIdempotencyConflict` means an earlier request with the same key is still running; retry with the same key after its `RetryAfter`.
- A domain, template, campaign template, campaign, list, segment or contact field that an automation uses cannot be deleted: the delete returns 409, and the message names the automations.

## API keys

Every request needs an API key. Get one from the [AhaSend dashboard](https://dashboard.ahasend.com). There are three ways to give it to the SDK.

From the environment:

```bash
export AHASEND_API_KEY="aha-sk-your-64-character-key"
```

```go
client := api.NewAPIClientFromEnv()
```

When you create the client:

```go
client := api.NewAPIClient(api.WithAPIKey(apiKey))
```

For one request only:

```go
ctx := context.WithValue(context.Background(), api.ContextAccessToken, "aha-sk-your-64-character-key")
response, _, err := client.MessagesAPI.CreateMessage(ctx, accountID, message)
```

### Sub account scopes

A parent or partner key that manages sub accounts needs one or more of these scopes:

| Scope | Allows |
|---|---|
| `sub-accounts:read` | List and read sub accounts |
| `sub-accounts:write` | Create and update sub accounts |
| `sub-accounts:delete` | Delete sub accounts |
| `sub-accounts:suspend` | Pause and resume sub accounts (`SuspendSubAccount`, `UnsuspendSubAccount`), and unpause their domains |
| `sub-accounts:usage` | Read each sub account's usage and cost |
| `sub-account-api-keys:read` | List and read sub accounts' API keys |
| `sub-account-api-keys:write` | Create and update sub accounts' API keys |
| `sub-account-api-keys:delete` | Delete sub accounts' API keys |

### IP allow list

An API key can carry `IPAllowList`, the source IPs that can authenticate with the key:

- Each entry is a CIDR block, such as `203.0.113.0/24`, or a bare IPv4 or IPv6 address (stored as a `/32` or `/128`). Entries are canonicalized (host bits are masked) and de-duplicated.
- The API refuses the allow-all prefixes `0.0.0.0/0` and `::/0`. At most 100 entries are allowed after de-duplication; the API answers 400 to a longer list.
- An empty list, the default, allows every source IP.
- When the list is not empty, the API answers 403 on every v2 endpoint to a request from an IP outside the list, whatever the key's scopes.
- On `CreateAPIKey` and `CreateSubAccountAPIKey`, leave `IPAllowList` nil or empty to allow every source IP.
- On `UpdateAPIKey` and `UpdateSubAccountAPIKey`:
  - A nil `IPAllowList` (omitted from the request) leaves the list as it is.
  - `&[]string{}` clears the list, so the key works from every IP.
  - A pointer to a non-empty slice replaces the list.
- A key that updates its own list so that it no longer covers the caller's IP gets 409. A parent key that updates a sub account key has no such check.

## Contacts

- Scopes: `contacts:read` to list and read, `contacts:write` to create, update and batch upsert, `contacts:delete` to delete.
- `UpdateContact` changes only the fields you set:
  - A nil field is left as it is. The one exception is `StatusReason`: when `Status` is set, a nil reason is emptied if that status changes the contact's status or the stored reason comes from AhaSend's email validation.
  - A pointer to `""` clears a text field.
  - `Unsubscribed` set to `false` subscribes the contact again.
- `BatchUpsertContacts` returns 200 even when some items fail. Check `Failed` and each `Data[i].Outcome`.
- `Language` is the contact's language. Set it to a language code such as `de` or `de-AT`, or to a language name such as `German` or `Deutsch`; the API stores the base code, `de`. The pages that a recipient opens from an email, such as the unsubscribe page, use it. A segment can filter on it with `common.SegmentFieldLanguage`.
- Find a contact by ID or by email. For an email that contains `/`, use the ID.
- `ExternalID` is your own ID for the contact, such as its ID in your CRM: at most 255 characters, and unique in the account. Events and automation test runs can name a contact by it. `CreateContact` and `UpdateContact` return 409 when another contact has the ID; in `BatchUpsertContacts`, inputs that share an ID fail, and so does an input whose ID another contact has. In an update, nil leaves it as it is, and a pointer to `""` removes it. To find a contact by it, filter `GetContacts`:

  ```go
  _, _, err := client.ContactsAPI.CreateContact(ctx, accountID, requests.CreateContactRequest{
      Email:      "ada@example.com",
      ExternalID: ahasend.String("crm-1042"),
  })
  if err != nil {
      log.Fatal(err)
  }

  found, _, err := client.ContactsAPI.GetContacts(ctx, accountID, requests.GetContactsParams{
      ExternalID: ahasend.String("crm-1042"),
  })
  if err != nil {
      log.Fatal(err)
  }
  for _, contact := range found.Data {
      log.Printf("%s: %s", contact.ID, contact.Email)
  }
  ```

## Contact fields

A contact field is a key of a contact's `Attributes`, with a label and a type: `common.ContactFieldTypeString`, `ContactFieldTypeNumber`, `ContactFieldTypeBoolean`, `ContactFieldTypeDate` or `ContactFieldTypeTimestamp`. Contact writes take only the keys of the account's fields, each with a value of its field's type, and segment and automation conditions compare a field by its type. Create a field, and contacts can then hold values under its key:

```go
field, _, err := client.ContactFieldsAPI.CreateContactField(ctx, accountID, requests.CreateContactFieldRequest{
    Key:   "plan_tier",
    Label: ahasend.String("Plan tier"),
    Type:  common.ContactFieldTypeString,
})
if err != nil {
    log.Fatal(err)
}

_, _, err = client.ContactsAPI.UpdateContact(ctx, accountID, "ada@example.com", requests.UpdateContactRequest{
    Attributes: map[string]any{field.Key: "pro"},
})
if err != nil {
    log.Fatal(err)
}
```

- A field's key and type never change: `UpdateContactField` changes the label only. To change the type, delete the field and create it again. On create, a nil or empty `Label` makes the key the label.
- `DeleteContactField` removes the field at once, and its values leave every contact in the background. Until that is done, its key cannot be used for a new field. Emails and templates that print the field print it empty.
- An account has at most 100 contact fields, so `GetContactFields` returns them all, with no pages.
- `CreateContactField` returns 409 when the key or the label clashes with another field's key or label, while a field with the key is still being removed, or when the account has 100 fields. That refusal is not stored for the idempotency key, so a retry with the same key runs again. A 409 of type `ErrorTypeIdempotencyConflict` means an earlier request with the same key is still running; retry with the same key after its `RetryAfter`. `UpdateContactField` returns 409 when the label clashes with another field's label or key, and `DeleteContactField` when a live segment, an automation or a sign-up form uses the field; the message names them.
- Scopes: `contact-fields:read` to list and read fields, `contact-fields:write` to create fields and change their labels, and `contact-fields:delete` to delete them.

## Lists

- Scopes:
  - `lists:read` to read lists and their members.
  - `lists:write` to create and update lists, and to add or remove members. An add to a double opt-in list can send a confirmation email.
  - `lists:delete` to delete lists.
  - `IncludeContacts` on `GetListContacts` also needs `contacts:read`.
- `ContactCount` is the number of members a campaign to the list would reach, not the number of all members.
- `BatchAddListContacts` returns 200 even when some items fail. Check `Failed` and each `Data[i].Outcome`. A contact already on the list is reported as `already_member` and left as it is.
- To stop mail to one member, use `UpsertListContact` with the status `unsubscribed`. This keeps the record of their choice. `DeleteListContact` removes the member and that record with it.
- A member whose status is `complained` cannot be changed or removed. Both calls return 409.
- A list's `OptIn` decides what an add through the API does. Imports, automations and the dashboard add contacts as `confirmed` on any list.
  - `common.OptInSingle`, the default, adds a contact as `confirmed` when the add names no status.
  - `common.OptInDouble` sends the confirmation email of the list's sign-up form, `FormID`, and the contact becomes `confirmed` when they confirm. `CreateList` and `UpdateList` take `OptIn` double only with a live form in `FormID`, and return 409 for a form that is not live: off, never published, or blocked. To drop the form, set `OptIn` to single.
- On a double opt-in list, the `SubscriptionStatus` of an add decides the status and the email:

  | `SubscriptionStatus` | New on the list | Already on the list |
  |---|---|---|
  | nil | `unconfirmed`, and the email goes out | Stays as it is, no email |
  | `unconfirmed` | `unconfirmed`, and the email goes out | Changes to `unconfirmed`, and the email goes out; no email when it already was |
  | `confirmed` | `confirmed`, no email | Changes to `confirmed`, no email |

  `unsubscribed` sends no email. `BatchAddListContacts` does the same for new members and never changes a contact who is already on the list. No email goes to a contact that you blocked, that reported spam or that said a sign-up was not theirs, nor above a daily limit of emails to one address; `ConfirmationEmail` is then false. A contact who unsubscribed, from the list or from everything, gets the email too and comes back on the list when they confirm. When nobody confirms, the membership stays `unconfirmed`.
- `UpsertListContact` returns a `ListContactAddResult`: the membership, `ConfirmationEmail` (whether the request sends the confirmation email) and `ConsentRecordID`. Each `BatchAddListContacts` result has the same two fields, and each entry can name its own `SubscriptionStatus`.
- When you collect consent yourself, send it as `Consent` with the status `confirmed`. AhaSend keeps it as a consent record of the list:

  ```go
  result, _, err := client.ListsAPI.UpsertListContact(ctx, accountID, listID, "ada@example.com", requests.UpsertListContactRequest{
      SubscriptionStatus: ahasend.String(requests.ListContactStatusConfirmed),
      Consent: &requests.ListContactConsent{
          GivenAt: signedUpAt,
          Text:    "Yes, send me the monthly news.",
          PageURL: ahasend.String("https://example.com/news"),
      },
  })
  if err != nil {
      log.Fatal(err)
  }
  log.Printf("consent record %s", *result.ConsentRecordID)
  ```

- On a double opt-in list whose form is off, or whose form's sender is not on a verified domain, an add that would send an email returns 409 and changes nothing; `BatchAddListContacts` refuses the whole request. For `BatchAddListContacts`, which takes an idempotency key, that refusal is not stored for the key, so a retry with the same key runs again once the form can send.

## Sign-up forms

A sign-up form adds the people who sign up to its lists. It has a page on your domain's subscription host and a script that shows it on your website. Create a form, then publish it to put it online:

```go
form, _, err := client.FormsAPI.CreateForm(ctx, accountID, requests.CreateFormRequest{
    Name:    "Newsletter sign-up",
    ListIDs: []uuid.UUID{listID},
    From:    requests.FormSenderInput{Email: ahasend.String("news@example.com")},
    Content: &requests.FormContentInput{
        Heading:    ahasend.String("Get our monthly news"),
        PrivacyURL: ahasend.String("https://example.com/privacy"),
    },
})
if err != nil {
    log.Fatal(err)
}

form, _, err = client.FormsAPI.PublishForm(ctx, accountID, form.ID)
if err != nil {
    log.Fatal(err)
}
log.Println(form.URLs.Page, form.EmbedCode)
```

- The fields that `CreateForm` leaves nil come from the account's default unsubscribe page and from AhaSend's texts in the form's language. A nil `Language` makes a form in the default language that the default unsubscribe page has online, or in English. The sender must be on a verified domain of the account. An account has at most 100 forms.
- `UpdateForm` changes the draft only; visitors see the change after the next `PublishForm`:
  - A nil field is left as it is, and each field of `Content`, `Design`, `Texts`, `UnsubscribePage` and of each language in `Translations` changes on its own. In two maps a nil entry is sent as `null`: `Translations` ("Languages" below) and the texts of an unsubscribe page ("The unsubscribe page of a form" below).
  - A pointer to `""` empties a text. On `Design`, a pointer to `""` for `Image` or `Logo` removes the picture.
  - A slice (`ListIDs`, `Content.Fields`, `Content.Footer`) is replaced as a whole when it is not nil. To change one entry, send the whole slice back: a `responses.FormField` converts to a `requests.FormFieldInput`.
- `PublishForm` puts the draft online at once when it needs no content check, such as after a change of a color only. Otherwise `Publish.Status` is `common.FormPublishStatusPublishing`, and the form goes online when it passes the check. No webhook marks the end of the check; call `GetForm` to see it.
- `TurnOffForm` closes sign-ups, and `TurnOnForm` opens them again with the published version. While a double opt-in list uses a form, the form cannot be turned off or deleted: both return 409 and name the lists.
- A form's `OptIn` is `common.OptInDouble`, which sends a confirmation email after a sign-up, or `common.OptInSingle`, which adds people at once. Single opt-in is for paid plans only: without one, `CreateForm` and `UpdateForm` return 403 (`ErrorTypePermission`).
- `CreateForm`, `UpdateForm`, `PublishForm`, `TurnOnForm` and `TurnOffForm` take an idempotency key, and the SDK makes one when you pass none. A 4xx answer is not stored for the key, so a retry with the same key runs again. A 409 of type `ErrorTypeIdempotencyConflict` means an earlier request with the same key is still running; retry with the same key after its `RetryAfter`.
- Scopes: `forms:read` to list and read forms, `forms:write` to create, change and publish forms and to turn them on and off, and `forms:delete` to delete them. `GetFormSignups` needs `forms:read` and `contacts:read`.

### Languages

A form has a default language, `Language`, and at most nine others, in `Translations` by language code. The texts of the default language are in `Content`, `Texts` and `UnsubscribePage.Texts`. A language that you add starts with AhaSend's texts, and the texts that you name take their place. `Overline` and `Notes` start empty, and the texts of a contact field start as those of the default language, so name these texts when your form has them:

```go
form, _, err = client.FormsAPI.UpdateForm(ctx, accountID, form.ID, requests.UpdateFormRequest{
    Translations: map[string]*requests.FormTranslationInput{
        "de": {
            Content: &requests.FormTranslationContentInput{
                Heading: ahasend.String("Unsere News, jeden Monat"),
                Fields: map[string]requests.FormFieldTextsInput{
                    common.FormFieldSourceEmail: {Label: ahasend.String("E-Mail-Adresse")},
                },
            },
        },
        "fr": nil, // removes French
    },
})
```

- An update changes each text of a language on its own, and a language that the map does not name stays as it is. A nil language is sent as `null` and removes the language. In `CreateForm` the map holds values, because a new form has no language to remove.
- `Fields` holds the texts of a field by its source: `email`, `first_name` or `last_name`, or `field_` and the key of a contact field, such as `field_city`.
- A new `Language` in `UpdateForm` makes a language of the form its default. A language that the form lacks is added first, and the texts of the old default language move to `Translations`. `Content`, `Texts` and `UnsubscribePage.Texts` of the same request then change the texts of the new default language.
- The default language is refused in `Translations`: change its texts in `Content`, `Texts` and `UnsubscribePage`.

### The unsubscribe page of a form

`UnsubscribePage` gives the unsubscribe page of the form's lists the form's design, its footer links and its texts. `Enabled` turns it on, and the next publish puts it online. A list uses the page of one form: of the published forms that have it on, the one that put it online first.

`Texts` holds only the texts that the form changes, by the `common.FormUnsubscribeText*` keys. A text that is not there is that of the account's default unsubscribe page. Each language in `Translations` has its own `UnsubscribePage.Texts`:

```go
form, _, err = client.FormsAPI.UpdateForm(ctx, accountID, form.ID, requests.UpdateFormRequest{
    UnsubscribePage: &requests.FormUnsubscribePageInput{
        Enabled: ahasend.Bool(true),
        Texts: map[string]*string{
            common.FormUnsubscribeTextHeading: ahasend.String("Leaving so soon?"),
            common.FormUnsubscribeTextNote:    ahasend.String(""), // hides the line under the button
            common.FormUnsubscribeTextDone:    nil,                // back to the default unsubscribe page's text
        },
    },
})
```

A nil text is sent as `null` and takes the text back to that of the default unsubscribe page. A pointer to `""` empties a text, which only `common.FormUnsubscribeTextOverline` and `common.FormUnsubscribeTextNote` can be.

### Sign-ups of a form

`GetFormSignups` returns the people who signed up with a form, and the contacts that the API added to a list with double opt-in whose confirmation email the form gives, newest first:

```go
params := requests.GetFormSignupsParams{Status: ahasend.String(common.FormSignupStatusWaiting)}
signups, _, err := client.FormsAPI.GetFormSignups(ctx, accountID, form.ID, params)
if err != nil {
    log.Fatal(err)
}
for _, signup := range signups.Data {
    log.Printf("%s has until %s to confirm", signup.Email, signup.ExpiresAt)
}
```

- `Status` is `common.FormSignupStatusWaiting` until the person confirms, for at most 21 days, after which the sign-up is deleted; `common.FormSignupStatusJoined` while the consent holds for a list; and `common.FormSignupStatusEnded` when it ended for each list. A sign-up with single opt-in is joined at once.
- Filter with `Email`, `Status`, `FromTime` and `ToTime`, alone or together. The times are those of the sign-up, and both are included.
- `LastConfirmationEmail` tells whether the email went out, and in `Reason` why it did not.
- A sign-up that is not waiting has a consent record with the same ID: pass `signup.ID` to `GetConsentRecord`.

## Consent records

A consent record is the proof that a person agreed to get email: the text they agreed to, when and where, the confirmation email, and when they confirmed. Its `Source` tells where it comes from:

- `common.ConsentRecordSourceForm`: a sign-up with a form.
- `common.ConsentRecordSourceAPI`: an add through the API, when the person confirms the email of a double opt-in list, or when the add sends your own `Consent`.
- `common.ConsentRecordSourcePreferencePage`: a person who chose a list on the page of their lists.

```go
params := requests.GetConsentRecordsParams{Email: ahasend.String("ada@example.com")}
records, _, err := client.ConsentRecordsAPI.GetConsentRecords(ctx, accountID, params)
if err != nil {
    log.Fatal(err)
}
for _, record := range records.Data {
    log.Printf("%s agreed to %q on %s", record.Email, record.ConsentText, record.SignedUpAt)
}
```

- Records stay when the contact is deleted (`ContactExists` is then false), until the end of the third year after the consent ended for its last list (`KeptUntil`). Delete a record on the consent records page of the dashboard.
- `Lists` names each list of the record, and why and when the consent for it ended.
- Filter with `Email`, `ContactID`, `ListID`, `FormID`, `FromTime` and `ToTime`, alone or together. An ID that the account does not have gives an empty page, because the records of a deleted contact, list or form stay. A nil ID filters nothing, so check an ID from an answer that can be nil, such as `ContactID` of a waiting sign-up, before you pass it on: otherwise you read the records of the whole account. An ID of zeros only is refused with 400.
- `FromTime` and `ToTime` compare with `CreatedAt`, the time of the sign-up, which a confirmation does not change. A person can confirm for 21 days. To read only the new records, set `FromTime` to 21 days before your last read and leave out the records that you have.
- Scope: `contacts:read`.

## Domains

- Each domain has a sending type, `common.DomainSendingTypeTransactional` or `common.DomainSendingTypeMarketing`. The sending type affects deliverability: marketing email from a transactional domain can get your account paused.
  - On `CreateDomain`, a nil `SendingType` creates a transactional domain.
  - On `UpdateDomain`, a nil `SendingType` leaves it as it is. A change applies to new messages within five minutes.
  - The API refuses an empty `SendingType`.
- To list only one sending type, use `GetDomainsWithParams`:

  ```go
  response, _, err := client.DomainsAPI.GetDomainsWithParams(ctx, accountID, requests.GetDomainsParams{
      SendingType: ahasend.String(common.DomainSendingTypeMarketing),
  })
  ```

- AhaSend can pause sending from one domain. Then `Paused` is true, `PausedAt` tells when, and `PauseReason` tells why. The only reason today is `responses.DomainPauseReasonBounceRate` (too many recent emails from the domain bounced), but AhaSend can add others: keep a default branch. While a domain is paused, the API refuses new email from it with 403 (except sandbox messages), and you cannot delete or rename it. Your other domains continue to send.
- A parent account can lift the pause on a sub account's domain with `client.SubAccountsAPI.UnpauseSubAccountDomain(ctx, accountID, subAccountID, "example.com")`. It needs the `sub-accounts:suspend` scope. The call is idempotent: on a domain that is not paused, it changes nothing and returns the domain. The change can take some minutes to apply to new email.
- `DKIMSelector` on `CreateDomainRequest` and `UpdateDomainRequest` sets a per-domain DKIM selector (Platform Partner accounts only). On create, nil or an empty string uses the default selector. On update, nil leaves it as it is, and a pointer to `""` clears the override. `Domain.DKIMSelector` reports the override, not always the selector used for signing.

## Statistics

- Scopes: `statistics:read:all` for every domain, or `statistics:read:{domain}` for one domain.
- `GetEmailStatistics` returns the email counts of the account, or of each of its domains, for any time in the account's history. It counts transactional, campaign, automation and inbound mail. The transactional statistics (`GetDeliverabilityStatistics`, `GetBounceStatistics`, `GetDeliveryTimeStatistics`) cover only the account's message metadata retention period.
- `DeferredCount`, `OpenedCount` and `ClickedCount` of `GetEmailStatistics` count events, and one message can add more than one. The same fields of `GetDeliverabilityStatistics` count messages.
- A nil field of `GetEmailStatisticsParams` is not sent, so the API default applies. `Limit` and `After` are accepted only with `Breakdown` set to `domain`.
- A breakdown is paged by domain, and `Totals` covers the whole request on every page. To read every page, pass `NextCursor` as `After`:

  ```go
  params := requests.GetEmailStatisticsParams{
      GroupBy:   ahasend.String("month"),
      Breakdown: ahasend.String("domain"),
  }
  for {
      response, _, err := client.StatisticsAPI.GetEmailStatistics(ctx, accountID, params)
      if err != nil {
          return err
      }
      for _, row := range response.Data {
          fmt.Println(*row.SenderDomain, row.FromTimestamp.Format("2006-01"), row.ReceptionCount)
      }
      if !response.Pagination.HasMore {
          break
      }
      params.After = response.Pagination.NextCursor
  }
  ```

- The statistics rate limit (`SetStatisticsRateLimit`) applies to the transactional statistics only. `GetEmailStatistics` has the general rate limit.

## Services

| Service | Use it to | Main methods |
|---|---|---|
| `MessagesAPI` | Send and manage email | `CreateMessage`, `CreateTemplateMessage`, `GetMessage`, `CancelMessage` |
| `TemplatesAPI` | Manage transactional templates, their drafts and versions | `GetTemplates`, `GetTemplate`, `GetPublishedTemplate`, `CreateTemplate`, `UpdateTemplate`, `PublishTemplate`, `GetTemplateVersions`, `RestoreTemplateVersion` |
| `CampaignTemplatesAPI` | Manage the designs that campaigns copy | `ListCampaignTemplates`, `GetCampaignTemplate`, `CreateCampaignTemplate`, `UpdateCampaignTemplate`, `DeleteCampaignTemplate` |
| `CampaignsAPI` | Create, test and send marketing campaigns, and read their results | `ListCampaigns`, `CreateCampaign`, `UpdateCampaign`, `TestCampaign`, `SendCampaign`, `UnscheduleCampaign`, `GetCampaignStats`, `ListCampaignRecipients` |
| `ContactsAPI` | Manage contacts | `GetContacts`, `GetContact`, `CreateContact`, `UpdateContact`, `DeleteContact`, `BatchUpsertContacts` |
| `ContactFieldsAPI` | Manage the fields that contacts hold values under | `GetContactFields`, `CreateContactField`, `GetContactField`, `UpdateContactField`, `DeleteContactField` |
| `ListsAPI` | Manage lists and their members | `GetLists`, `CreateList`, `GetList`, `UpdateList`, `DeleteList`, `GetListContacts`, `BatchAddListContacts`, `UpsertListContact`, `DeleteListContact`, `GetContactLists` |
| `FormsAPI` | Build, publish, and turn on and off sign-up forms, and read their sign-ups | `GetForms`, `CreateForm`, `GetForm`, `UpdateForm`, `DeleteForm`, `PublishForm`, `TurnOnForm`, `TurnOffForm`, `GetFormSignups` |
| `ConsentRecordsAPI` | Read the proof that people agreed to get email | `GetConsentRecords`, `GetConsentRecord` |
| `SegmentsAPI` | Manage segments and read their members | `GetSegments`, `CreateSegment`, `PreviewSegment`, `GetSegment`, `UpdateSegment`, `DeleteSegment`, `GetSegmentContacts`, `GetContactSegments` |
| `EventsAPI` | Send and read custom events of contacts, and give event names the types of their fields | `SendEvent`, `SendEventBatch`, `GetEvents`, `GetEventNames`, `SaveEventName`, `DeleteEventName` |
| `AutomationsAPI` | Build, publish, control and test automations, and read their runs and statistics | `GetAutomations`, `CreateAutomation`, `UpdateAutomation`, `PublishAutomation`, `PauseAutomation`, `ResumeAutomation`, `StopAutomation`, `TestAutomation`, `GetAutomationRuns`, `GetAutomationStatistics` |
| `DomainsAPI` | Add and check sending domains | `CreateDomain`, `CheckDomainDNS`, `GetDomain`, `GetDomainsWithParams` |
| `WebhooksAPI` | Manage webhooks | `CreateWebhook`, `UpdateWebhook`, `GetWebhooks` |
| `StatisticsAPI` | Read sending statistics | `GetEmailStatistics`, `GetDeliverabilityStatistics`, `GetBounceStatistics` |
| `SuppressionsAPI` | Manage addresses that must not be emailed | `CreateSuppression`, `DeleteSuppression`, `GetSuppressions` |
| `RoutesAPI` | Handle incoming email | `CreateRoute`, `UpdateRoute` |
| `AccountsAPI` | Manage the account and its members | `GetAccount`, `AddAccountMember` |
| `APIKeysAPI` | Manage API keys | `CreateAPIKey`, `UpdateAPIKey` |
| `SubAccountsAPI` | Manage sub accounts, their API keys and the pause of their domains | `ListSubAccounts`, `CreateSubAccount`, `CreateSubAccountAPIKey`, `GetSubAccountsUsage`, `UnpauseSubAccountDomain` |

## Examples

The [examples](./examples/) folder has a runnable program for each common task:

- [send_email.go](./examples/send_email.go): send an email
- [send_template.go](./examples/send_template.go): send from a transactional template
- [send_with_attachments.go](./examples/send_with_attachments.go): send with attachments
- [batch_send.go](./examples/batch_send.go): send to many recipients
- [scheduled_send.go](./examples/scheduled_send.go): send later
- [webhook_processing.go](./examples/webhook_processing.go): receive webhook requests
- [webhook_management.go](./examples/webhook_management.go): create and manage webhooks
- [domain_management.go](./examples/domain_management.go): add and check a domain
- [statistics.go](./examples/statistics.go): read statistics
- [error_handling.go](./examples/error_handling.go): handle errors
- [rate_limiting.go](./examples/rate_limiting.go): set rate limits
- [idempotency.go](./examples/idempotency.go): avoid sending twice
- [list_management.go](./examples/list_management.go): create lists and manage their members
- [sub_account_management.go](./examples/sub_account_management.go): manage sub accounts, usage and their API keys

To run one:

```bash
export AHASEND_API_KEY="your-api-key"
export AHASEND_ACCOUNT_ID="your-account-id"
go run examples/send_email.go
```

## Webhooks

The `webhooks` package checks each request's signature (it follows the Standard Webhooks spec) and reads the event:

```go
package main

import (
    "errors"
    "log"
    "net/http"

    "github.com/AhaSend/ahasend-go/webhooks"
)

func main() {
    verifier, err := webhooks.NewWebhookVerifier("your-webhook-secret")
    if err != nil {
        log.Fatal(err)
    }

    http.HandleFunc("/webhooks", func(w http.ResponseWriter, r *http.Request) {
        event, err := verifier.ParseRequest(r)
        switch {
        case errors.Is(err, webhooks.ErrUnknownEventType):
            // Signed, but this SDK version does not know the event type.
            log.Printf("ignoring webhook: %v", err)
            w.WriteHeader(http.StatusOK)
            return
        case errors.Is(err, webhooks.ErrMissingHeaders),
            errors.Is(err, webhooks.ErrInvalidSignature),
            errors.Is(err, webhooks.ErrExpiredTimestamp),
            errors.Is(err, webhooks.ErrInvalidTimestamp):
            http.Error(w, "unauthorized", http.StatusUnauthorized)
            return
        case err != nil:
            http.Error(w, "invalid webhook", http.StatusBadRequest)
            return
        }

        switch e := event.(type) {
        case *webhooks.MessageDeliveredEvent:
            log.Printf("delivered to %s", e.Data.Recipient)
        case *webhooks.MessageBouncedEvent:
            // DeliveryAttempt is nil when no delivery attempt was recorded.
            // Log the codes, not Response or Description: those are free text
            // that often contains the recipient and the message content.
            if a := e.Data.DeliveryAttempt; a != nil {
                log.Printf("bounced with SMTP code %d", a.SMTPCode)
                if a.Classification != nil {
                    log.Printf("  classification: %s", *a.Classification)
                }
            } else {
                log.Printf("bounced, no delivery attempt recorded")
            }
        }

        w.WriteHeader(http.StatusOK)
    })

    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

New values can appear in `DeliveryAttempt.Classification` at any time. Handle the `webhooks.Classification*` values you care about, and keep a `default` case for the rest. Do not reject a request because of a value you do not know: when more than 100 attempts in a row fail, retries included, the webhook or route is automatically disabled.

For the same reason, answer 2xx when `ParseRequest` returns `webhooks.ErrUnknownEventType`. The SDK checks the signature first, so that error means a signed event that this SDK version does not know yet. The SDK wraps its errors: compare them with `errors.Is`, not `==`.

For a campaign message, `from` in message events includes the sender's name, as `Name <address>`, and `CampaignID` is set. `ListID` is nil when the campaign did not reach the recipient through a list, and `SegmentID` is nil when it did not reach the recipient through a segment. For an email of an automation, `AutomationID` and `StepID` are set; test runs and test webhooks carry neither. In route events, `to` and `reply_to` can carry display names and several addresses, and `spam_score` (a `*float64`) can be below 0 or above 10.

Contact and suppression events carry `Origin`, which says who made the change: `webhooks.OriginRecipient`, `OriginAPI`, `OriginDashboard` or `OriginSystem`. `domain.sending_type_changed` carries `Source`, which says who changed the domain's sending type: `webhooks.DomainSendingTypeChangeSourceCustomer`, `DomainSendingTypeChangeSourceAdmin` or `DomainSendingTypeChangeSourceAutomatic`. New values can appear in `Origin`, in `Source`, in `WebhookComplaint.Reporter` and in `ContactUpdatedEventData.ChangedFields`: handle them like classifications. On a contact event about the unsubscribe from all lists, and on `contact.complained` for a campaign sent to a segment or for a marketing email of an automation whose run has no list, `List` and `ListContact` are `nil`.

Events:
- `message.reception`, `message.delivered`, `message.transient_error`, `message.failed`, `message.bounced`, `message.suppressed`, `message.opened`, `message.clicked`, `message.unsubscribed`, `message.complained`
- `suppression.created`, `suppression.deleted`
- `domain.dns_error`, `domain.sending_type_changed`
- `contact.created`, `contact.updated`, `contact.deleted`, `contact.added_to_list`, `contact.removed_from_list`, `contact.subscribed`, `contact.unsubscribed`, `contact.complained`
- `message.routing` (the SDK also reads the legacy name `route.message` as this event)

## Settings

Rate limits:

```go
client := api.NewAPIClient(api.WithAPIKey(apiKey))

client.SetSendMessageRateLimit(500, 1000) // 500 requests a second, bursts up to 1000
client.SetStatisticsRateLimit(10, 20)     // 10 requests a second, bursts up to 20
```

Retries:

```go
client := api.NewAPIClient(
    api.WithAPIKey(apiKey),
    api.WithRetryConfig(api.RetryConfig{
        Enabled:         true,
        MaxRetries:      3,
        BackoffStrategy: api.BackoffExponential,
        BaseDelay:       time.Second,
        MaxDelay:        30 * time.Second,
    }),
)
```

The SDK retries a network error, a 429 and a 5xx, and every other 4xx when `RetryClientErrors` is set. It waits the backoff delay, or, on a 429 or 503, the response's `Retry-After` when that is longer. A response whose `Retry-After` is longer than `MaxDelay` is not retried: you get the error with its `RetryAfter`. A TLS certificate the client does not trust, and a context that is cancelled or past its deadline, end the request without a retry. Cancelling the context also ends a wait between tries.

## Development

Run `make help` to see every command. The common ones:

- `make setup`: install the tools
- `make dev-test`: format, lint and run the tests
- `make full-test`: all tests with coverage
- `make test-unit`: unit tests
- `make test-integration`: tests against a mock server (needs Prism)
- `make test-coverage`: coverage report

### Code samples

Each operation's Go sample in the API reference is a program at `codesamples/<operationId>/main.go`. `go build ./...` compiles them, so a sample always matches the SDK. After you change one, run `make code-samples` to write it into `openapi/openapi.yaml`. CI runs `make check-code-samples` to check the file is up to date.

## Related

- [AhaSend CLI](https://github.com/AhaSend/ahasend-cli): a command-line tool built on this SDK

## Help

- [API documentation](https://ahasend.com/docs)
- [Go package documentation](https://pkg.go.dev/github.com/AhaSend/ahasend-go)
- [Email support](mailto:support@ahasend.com)
- [Report an issue](https://github.com/AhaSend/ahasend-go/issues)

## License

MIT. See [LICENSE](LICENSE).
