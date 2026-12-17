# Didit Go SDK

The official Didit Go library.

Identity verification (KYC), business verification (KYB), AML screening, biometrics, transaction monitoring, Travel Rule and customer Authentication, from your Go backend. Every server API of [Didit](https://didit.me) is available with full types, webhooks are verified safely, and Authentication tokens are validated locally.

- API reference: [docs.didit.me](https://docs.didit.me)
- Design contract shared by the seven Didit server SDKs: [docs/DESIGN.md](docs/DESIGN.md)

## Install

```sh
go get github.com/didit-protocol/sdk-go
```

Go 1.22 or later. The module has no dependencies outside the standard library.

## Quickstart

Create a verification session, read its decision, and verify the webhook Didit sends when it changes.

```go
package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/didit-protocol/sdk-go"
	"github.com/didit-protocol/sdk-go/webhook"
)

func main() {
	ctx := context.Background()
	client := didit.NewClient() // reads DIDIT_API_KEY

	session, err := client.Sessions.Create(ctx, didit.SessionsCreateParams{
		WorkflowID: os.Getenv("DIDIT_WORKFLOW_ID"),
		VendorData: didit.String("user-42"),
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("send the user to", session.URL)

	decision, err := client.Sessions.RetrieveDecision(ctx, session.SessionID, didit.SessionsRetrieveDecisionParams{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("status:", decision.Status)

	// Webhooks: verify the raw body with the destination's secret.
	http.HandleFunc("POST /webhooks/didit", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
		if err != nil {
			http.Error(w, "bad body", http.StatusBadRequest)
			return
		}
		event, err := webhook.Verify(body, r.Header, os.Getenv("DIDIT_WEBHOOK_SECRET"))
		if err != nil {
			http.Error(w, "invalid webhook", http.StatusBadRequest)
			return
		}
		if e, ok := event.(*webhook.StatusUpdatedEvent); ok {
			fmt.Println("session", e.SessionID, "is now", e.Status)
		}
		w.WriteHeader(http.StatusOK)
	})
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

More runnable programs are in [examples/](examples/): standalone ID verification, AML screening, transaction screening, Travel Rule, wallet screening, Authentication token verification, and webhook receivers for net/http, Gin, Echo, Chi and Fiber.

## Configuration

```go
client := didit.NewClient(
	option.WithAPIKey("..."),           // default: DIDIT_API_KEY
	option.WithOrganizationID("..."),   // default: DIDIT_ORGANIZATION_ID
	option.WithApplicationID("..."),    // default: DIDIT_APPLICATION_ID
	option.WithTimeout(30*time.Second), // per attempt, default 60 s
	option.WithMaxRetries(3),           // default 2
)
```

| Option | Default | Notes |
|---|---|---|
| `WithAPIKey` | `DIDIT_API_KEY` | Sent as `x-api-key`, only ever to the base URL's origin. |
| `WithBaseURL` | `https://verification.didit.me` | |
| `WithAccountBaseURL` | `https://apx.didit.me/auth/v2` | For `client.Account`. |
| `WithOrganizationID`, `WithApplicationID` | `DIDIT_ORGANIZATION_ID`, `DIDIT_APPLICATION_ID` | Needed by application-scoped resources (cases, networks, transaction rules, ...). Without them those calls fail before sending. |
| `WithAccountToken` | none | Bearer token from `client.Account.Login`. |
| `WithTimeout` | 60 s | Per attempt. A context deadline bounds the whole call. |
| `WithMaxRetries` | 2 | See [Retries](#retries). |
| `WithHeader`, `WithHeaderAdd`, `WithQuery` | | Extra headers and query parameters. |
| `WithHTTPClient` | | Your own `*http.Client` (proxies, tracing). |
| `WithLogger` | `DIDIT_LOG=debug` | Debug log of method, path, status, duration and request id. Never bodies, headers or keys. |
| `WithResponseInto` | | The raw `*http.Response` of a call. |
| `WithIdempotencyKey` | | One call only, never on the client. See [Idempotency](#idempotency). |

Every option except `WithIdempotencyKey` works for the whole client or for one call, as the last arguments of any method. `client.WithOptions(...)` returns a copy with more options. The client is safe for concurrent use: create one per process.

Each method takes a `context.Context` first, then the path parameters, then a parameters struct when the operation has a body or query parameters, then options:

```go
client.Sessions.Imports.Create(ctx, params)
client.Cases.Notes.List(ctx, caseUUID, didit.CasesNotesListParams{Limit: didit.Int(50)})
```

### Optional fields

Optional request fields have the type `didit.Opt[T]`. Their zero value is not sent at all, so a Go zero value never reaches the API by accident:

```go
didit.SessionsCreateParams{
	WorkflowID: workflowID,                // required: a plain value
	VendorData: didit.String("user-42"),   // sent
	Callback:   didit.Null[string](),      // sent as null
	Language:   didit.Some(didit.SessionsCreateParamsLanguageEn),
	// every other Opt field: not sent
}
```

Constructors: `didit.String`, `didit.Int`, `didit.Float`, `didit.Bool`, `didit.Time`, `didit.Some` and `didit.Null`.

### Responses

Response types are plain structs. Unknown enum values are kept as they are (enums are string types with constants for the known values), and decoding is lenient: a value that does not fit its Go field leaves it at its zero value instead of failing the call. Every response struct has a `JSON` field:

```go
decision.JSON.Raw()               // the object as received
decision.JSON.Present("metadata") // the key was sent, maybe as null
decision.JSON.Null("metadata")    // the key was sent as null
decision.JSON.ExtraFields()       // keys this SDK version does not know yet
```

When the API reference declares no schema for a response (today `Account.Applications.List`), the method returns the body as `json.RawMessage` for you to decode.

## Errors

Every error the SDK returns implements `didit.Error`. Use `errors.As` with the concrete types:

```go
_, err := client.Sessions.RetrieveDecision(ctx, id, didit.SessionsRetrieveDecisionParams{})
var notFound *didit.NotFoundError
var apiErr *didit.APIStatusError
switch {
case errors.As(err, &notFound):
	// 404
case errors.As(err, &apiErr):
	log.Println(apiErr.StatusCode, apiErr.Body, apiErr.RequestID)
}
```

| Type | When |
|---|---|
| `*APIStatusError` | any non-2xx status: `StatusCode`, `Body` (parsed JSON), `RawBody`, `Header`, `RequestID` |
| `*BadRequestError` 400, `*AuthenticationError` 401, `*PermissionDeniedError` 403, `*NotFoundError` 404, `*ConflictError` 409, `*UnprocessableEntityError` 422, `*RateLimitError` 429, `*InternalServerError` 5xx | unwrap to `*APIStatusError` |
| `*APIConnectionError`, `*APITimeoutError` | no response (`errors.Is(err, context.DeadlineExceeded)` works) |
| `*ConfigurationError` | missing API key, organization or application id, invalid option; nothing was sent |
| `*UnexpectedResponseError` | a 2xx response that is not JSON, or a next page link to another origin or back to a page already fetched |
| `*WebhookVerificationError` | webhook verification failed, with a machine-readable `Reason` |
| `*TokenVerificationError` | an Authentication token failed verification, with a machine-readable `Reason` |

Errors never hold the API key or account token: credentials the server echoes read `[redacted]` in `Body`, `RawBody` and `Response.Body`, and the `X-Api-Key` and `Authorization` headers of `Response.Request` are masked (`[redacted]` and `Bearer [redacted]`).

### Retries

Failed calls are retried up to `WithMaxRetries` times (default 2) with exponential backoff from 0.5 s, capped at 8 s, with full jitter, honouring `Retry-After` (capped at 60 s). `GET`, `PUT` and `DELETE` are retried on connection errors, timeouts, 408, 429 and 5xx. `POST` and `PATCH` are never retried once the request may have reached the server: only when the connection failed before the request was sent, or on 429. Upload bodies are buffered, so a retry sends the same bytes.

### Idempotency

`option.WithIdempotencyKey` sends an `Idempotency-Key` header on one write request, so repeating the same call does not run or bill it twice.

```go
res, err := client.Sessions.Create(ctx, params, option.WithIdempotencyKey("order-1042"))
// Repeating the call with the same key returns the first response.
```

The key is 1 to 255 characters, chosen by you for each operation; the SDK never makes one up, and the option is not accepted by `NewClient` or `WithOptions`. With a key, POST and PATCH are retried like GET.

## Pagination

List methods return one `*didit.Page[T]` (`Count`, `Next`, `Previous`, `Results`, `GetNextPage`). Their `AutoPaging` variants iterate over every item of every page:

```go
// Go 1.23 and later
for session, err := range client.Sessions.ListAutoPaging(ctx, didit.SessionsListParams{}).All() {
	if err != nil {
		return err
	}
	fmt.Println(session.SessionID)
}

// Go 1.22
iter := client.Sessions.ListAutoPaging(ctx, didit.SessionsListParams{})
for iter.Next() {
	fmt.Println(iter.Current().SessionID)
}
if err := iter.Err(); err != nil {
	return err
}
```

A next page link on another origin than the base URL is refused, so the API key never leaves it. So is a next page link back to a page the iteration already fetched, which would loop forever.

## Files

Uploads take a `didit.File` from a path, bytes or a reader, with an optional name and content type:

```go
res, err := client.IDVerification.Verify(ctx, didit.IDVerificationVerifyParams{
	FrontImage: didit.FileFromPath("front.jpg"),
	BackImage:  didit.Some(didit.FileFromReader(reader, "back.png")),
})
```

File responses (PDF reports, CSV templates, attachments) return the `*http.Response`; read its body and close it:

```go
resp, err := client.Sessions.GeneratePDF(ctx, sessionID, didit.SessionsGeneratePDFParams{})
if err != nil {
	return err
}
defer resp.Body.Close()
_, err = io.Copy(file, resp.Body)
```

## Webhooks

`webhook.Verify(body, header, secret)` checks a delivery and returns a typed event; it has no framework dependency.

- Pass the raw body. `X-Signature` signs the exact bytes and `X-Signature-V2` the canonical JSON, which survives middleware that re-encodes the body; either is accepted.
- During a secret rotation, deliveries also carry `-Previous` signatures made with the old secret. A receiver that already switched can accept both with `webhook.WithSecrets(oldSecret)`.
- The body's timestamp must be within 5 minutes of now (`webhook.WithTolerance`). Deduplicate on `event.Envelope().EventID`.
- `X-Signature-Simple` is deprecated and counts only with `webhook.WithAllowSimple()`; the event then reports `Authenticated() == false` and the record should be re-fetched from the API.
- `webhook.VerifyParsed` is for frameworks that only expose the decoded body (decode with `json.Decoder.UseNumber`).
- Anyone can call your endpoint, so until a signature matches, verification costs time and memory in proportion to the body's size. The canonical JSON is built only for a well-formed `X-Signature-V2`, and floats such as `1e308`, which expand to hundreds of digits in it, may add at most 64 KiB; Didit never sends them.

```go
switch e := event.(type) {
case *webhook.StatusUpdatedEvent:            // status.updated: e.SessionID, e.Status, e.Decision
case *webhook.TransactionStatusUpdatedEvent: // transaction.status.updated: e.TransactionID, e.Status, e.Score
case *webhook.TravelRuleStatusUpdatedEvent:  // travel_rule.status.updated
case *webhook.WalletAlertTriggeredEvent:     // wallet.alert.triggered: e.AlertEvent, e.WalletAddress, e.RiskScore
case *webhook.BankConnectionCreatedEvent:    // bank.connection.created: e.ConnectionID, e.InitialStatus
case *webhook.BankLinkCompletedEvent:        // bank.link.completed: e.LinkID, e.ConnectionID, e.ConnectionIDs, e.RenewsConnectionID
case *webhook.BankConnectionUpdatedEvent:    // bank.connection.updated: e.RevocationStatus, or e.StatusReason and e.EndsAt
case *webhook.BankConnectionRevokedEvent:    // bank.connection.revoked: e.EndedBy (system), e.StatusReason (unpaid)
case *webhook.UnknownEvent:                  // a type this version does not know: e.Payload
}
```

To match a `bank.link.*` event to a connection, check membership in `ConnectionIDs` first: on a link completed with `AllowMultipleInstitutions` the singular `ConnectionID` is only the first bank, so reading it alone misses the others. Keep the singular fallback for deliveries stored before `ConnectionIDs` existed (it is nil there) and for renewals: use `RenewsConnectionID` when it is set and `ConnectionID` otherwise. A renew link carries its target in `RenewsConnectionID` from creation, while an older failed renewal, stored before that field existed, carries it only in `ConnectionID`. `ConnectionIDs` lists every connection the link produced, first one first: one per bank on a link created with `AllowMultipleInstitutions`. It is nil until a link completes and on events stored before the field existed. `bank.connection.updated` has two shapes: a revocation starting sets `RevocationStatus`; every other update sets `StatusReason` (`insufficient_balance`, `first_sync_failed` or empty) and `EndsAt` (zero when null).

Failures are `*didit.WebhookVerificationError` with `Reason` one of `missing_signature`, `invalid_signature`, `timestamp_mismatch`, `timestamp_out_of_tolerance`, `missing_timestamp` and `invalid_payload`.

### Alert webhooks

Team alerts sent to an Alert webhook destination (Organization settings > Team notifications) are signed differently, so they have their own verifier, `webhook.VerifyAlert`. `X-Signature-V2` is the hex HMAC-SHA256 of `X-Timestamp`, a period and the raw body, keyed with the full secret including its `whsec_` prefix. `VerifyAlert` checks the timestamp (5 minutes, `webhook.WithTolerance`) and the signature in constant time before it parses the body, and returns the same errors as `Verify`. Both headers are checked exactly as passed in: a padded or malformed value is rejected, never trimmed. In a `net/http` handler the server has already stripped surrounding whitespace from header values before `r.Header` exists, so `VerifyAlert` cannot reject padding the parser removed. A malformed signature is rejected before the body is hashed or parsed, but the body is already read by then: cap it before reading, for example with `http.MaxBytesReader` (the `VerifyAlert` example allows 1 MiB).

```go
alert, err := webhook.VerifyAlert(body, r.Header, os.Getenv("DIDIT_ALERT_SECRET"))
if err != nil {
	http.Error(w, "invalid alert", http.StatusBadRequest) // 400: a 401 marks the destination for reconnection
	return
}
switch a := alert.(type) {
case *webhook.VerificationInReviewAlert:    // alert.verification.in_review: a.Data.Label, a.Data.Value, a.URL
case *webhook.BillingAutorefillFailedAlert: // alert.billing.autorefill_failed: a.Data.Paused
case *webhook.ServiceDegradedAlert:         // alert.service.degraded: a.Data.ServiceName, a.Data.Status, a.Data.IncidentID
case *webhook.UnknownAlert:                 // a type this version does not know: a.Payload
}
```

All 12 alert types have a typed alert. Deduplicate on `alert.Envelope().AlertID`, and read data keys the types do not model from `alert.Raw()`. Rotating an alert secret replaces it at once, with no `-Previous` header.

## Transactions, wallet screening and Travel Rule

```go
tx, err := client.Transactions.Create(ctx, didit.TransactionsCreateParams{
	TransactionID:       "txn-1001",
	TransactionCategory: didit.TransactionsCreateParamsTransactionCategoryFinance,
	TransactionDetails:  didit.TransactionsCreateParamsTransactionDetails{ /* amount, currency, direction */ },
	Subject:             didit.TransactionsCreateParamsSubject{ /* your customer */ },
})

screening, err := client.WalletScreening.Screen(ctx, didit.WalletScreeningScreenParams{ /* address, chain */ })

// The PDF report takes the screening result back, signature included.
var result didit.WalletScreeningResultParam
err = json.Unmarshal([]byte(screening.JSON.Raw()), &result)
pdf, err := client.WalletScreening.ScreenPDF(ctx, result) // read and close pdf.Body

vasps := client.TravelRule.ListVASPsAutoPaging(ctx, didit.TravelRuleListVASPsParams{})
```

Rules (`client.Transactions.Rules`), batch deletion (`client.Transactions.BatchDelete` with `TransactionUUIDs`, or `DeleteAll: didit.Bool(true)`), Travel Rule transfers (`client.Transactions.TravelRule`), Travel Rule settings, networks, wallet addresses and wallet ownership proofs (`client.TravelRule`, `client.TravelRule.Networks`, `client.TravelRule.WalletAddresses`, `client.TravelRule.WalletProofs`) are covered too; the webhooks `transaction.created`, `transaction.status.updated`, `travel_rule.status.updated` and `wallet.alert.triggered` have typed events.

## Bank verification prices

The list prices of every Bank Verification method, by country, come from a public endpoint that needs no credentials:

```go
prices, err := client.Pricing.BankVerification(ctx)
```

## ID verification methods prices

The list prices of the ID verification methods and digital ID wallets also come from a public endpoint that needs no credentials. Pass the `ETag` of a price list you already hold as `IfNoneMatch` to get a `304 Not Modified` when nothing changed:

```go
params := didit.PricingIDVerificationMethodsParams{IfNoneMatch: didit.String(cachedETag)}
prices, err := client.Pricing.IDVerificationMethods(ctx, params)

var apiErr *didit.APIStatusError
if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotModified {
	// Nothing changed: reuse the price list you cached with that ETag.
	// prices is nil here, and the new ETag, if any, is in apiErr.Header.
}
```

A cache hit has no body, so the call returns nil prices and an `*didit.APIStatusError` with status `304`, not a price list. Leave `IfNoneMatch` unset to always read the current list.

## Database validation types

`DatabaseValidationValidateResponseDatabaseValidation.ValidationType` is `one_by_one`, `two_by_two` or `not_enabled` (constant `DatabaseValidationValidateResponseDatabaseValidationValidationTypeNotEnabled`). `not_enabled` means the request named another service beside `mex_sat_taxpayer_lists` and only that screening returned a result. The set is open, so compare against the constants and treat any other value as unknown.

## Bank data and Bank Link

The `bank` resource covers Bank Link, connections, accounts, balances, transactions, sync runs, institutions and coverage. Bank data needs the `bank-data` permission on the API key (a key without it answers `403 bank_data_access_denied`).

```go
// In the handler for the signed-in person starting Bank Link:
link, err := client.Bank.CreateLink(ctx, didit.BankLinkCreateRequest{
    Duplicates: didit.Some(didit.BankLinkCreateRequestDuplicatesAllow),
})
if err != nil {
    http.Error(w, "Could not create Bank Link", http.StatusBadGateway)
    return
}
// Associate link.ID with this person before redirecting their browser.
w.Header().Set("Cache-Control", "no-store")
http.Redirect(w, r, link.URL, http.StatusSeeOther)
```

The example uses the one-time, accounts-only defaults. When a verified `bank.connection.created` arrives, fetch the saved link with `GetLink` and match its nonempty `ConnectionID` to the event before calling `ListAccounts`.

Bank lists are cursor-paginated (`Cursor` and `NextCursor`), transaction reads use `PageToken` and `NextPageToken`, and amounts are decimal strings, never floats. Writes take `option.WithIdempotencyKey("...")`. The `bank.link.*`, `bank.connection.*`, `bank.data.updated` and `bank.sync.*` webhooks have typed events. See the [bank example](examples/bank) for the full wait-for-connection flow.

## Authentication

The `authentication` package validates the tokens of [Didit Authentication](https://docs.didit.me/authentication) (customer sign-in for your application's users) in your backend. It talks to your application's issuer and never needs the API key.

```go
auth, err := authentication.NewFromPublishableKey(os.Getenv("DIDIT_PUBLISHABLE_KEY"))
// or authentication.New("https://acme.auth.didit.me")

claims, err := auth.VerifyAccessToken(ctx, bearerToken)
if err != nil {
	// *didit.TokenVerificationError: expired, invalid_signature, invalid_issuer, ...
}
fmt.Println(claims.Subject, claims.VendorData)
```

- Tokens are ES256 JWTs checked locally against the issuer's keys, which are fetched once and cached; any other algorithm is rejected.
- `VerifyIDToken` checks ID tokens and their nonce. `CreatePKCE`, `CreateState` and `CreateNonce` help with the authorization code flow.
- `ExchangeCode` and `Refresh` call the token endpoint. Serialise refreshes for one session: reusing a consumed refresh token revokes the session.
- `GetSession` checks a session instantly (revocation), `RevokeSession` signs it out.
- `CreateStepUp` and `RetrieveStepUp` drive step-up verification. Act only on status `approved`.
- `SubmitAgentConsent` records a person's approval or denial of an agent request (optional `OrganizationIDs` and `Lifetime`, in seconds: 86400, 604800 or 2592000), and `CreateAgentApprovalOptions` returns the passkey options for the fresh assertion an approval may need.

## Language notes

Choices this SDK makes where docs/DESIGN.md leaves room:

- **Packages.** `didit` holds the client, every resource and every type; `option` the client and request options; `webhook` and `authentication` are separate packages. Generated files end in `_gen.go`.
- **Names.** API names become Go identifiers with the usual initialisms: `id_verification` is `IDVerification`, `retrieve_decision` is `RetrieveDecision`, schema `VaspDirectoryEntry` is `VASPDirectoryEntry`. A schema component used by both requests and responses has a request copy with the `Param` suffix (`WalletScreeningResultParam`), whose optional fields use `Opt`.
- **Parameters.** An operation whose body is a schema component takes that type. When it also has header or query parameters, its `<Resource><Method>Params` struct holds the component in `Body`. Header parameters such as `Idempotency-Key` are fields of the parameters struct.
- **Unions.** `oneOf`/`anyOf` objects become one struct with the fields of every variant; the discriminating field (for example `type` or `session_kind`) says which apply. Unions of different JSON kinds (a string or an object) are `any`.
- **Absent and null.** Requests distinguish them with `Opt[T]`. Responses use plain fields; `JSON.Present` and `JSON.Null` tell them apart.
- **Pagination.** `iter.Seq2` needs Go 1.23, so `PageIterator.All` is built only on Go 1.23 and later; `Next`/`Current`/`Err` work on Go 1.22. Extra top-level list fields (`kpis`, `total_transactions`) are read with `page.JSON.Field`.
- **Errors.** Go has no exception hierarchy: the status-specific types embed `*APIStatusError` and unwrap to it, and `didit.Error` is the common interface. Invalid path parameters (empty, `.` or `..`) are a `*ConfigurationError`. `*UnexpectedResponseError` is Go-specific.
- **Raw responses.** `option.WithResponseInto(&resp)` instead of a wrapper type.
- **Redirects.** The SDK never follows a redirect to another origin, whatever your `http.Client` does.

## Supported Go versions

Go 1.22 and later. CI tests Go 1.22 to 1.27 on Linux, and the newest Go on macOS and Windows.

## Versioning

This module follows [semantic versioning](https://semver.org), with one rule for API changes shared by every Didit server SDK ([docs/DESIGN.md](docs/DESIGN.md) section 13):

- A change that mirrors the Didit API is a minor version, even when it can break typed code: a type change, a field that can now be null, or a removed field, operation or enum value. The API already behaves that way for every caller, so an older version of this module is not safer. The release notes list such changes under "API changes that can break typed code"; read them before you upgrade.
- A major version is only for a change to the SDK's own design: renaming or removing a method or resource the API still has, changing client configuration, errors, retries, pagination or webhook verification, or dropping a supported Go version. Only such a change would need a new module path (`github.com/didit-protocol/sdk-go/v2`); an API change never does.
- An API update that only changes documentation releases nothing on its own.

Releases are cut by release-please from conventional commits; [CHANGELOG.md](CHANGELOG.md) is generated.

The SDK is generated from Didit's OpenAPI documents (`openapi/`), and a daily job opens a pull request when the API changes. Released names keep working where the API allows it. Removed operations stay available, marked deprecated, for one minor version. When the API changes the schema behind a released name, the old name stays as an alias marked `Deprecated:`. A method released without parameters keeps that signature, and a `WithParams` companion takes the optional parameters the API added later: `client.RegulatoryReports.Delete(ctx, reportUUID)` deletes a draft or validated report, and `DeleteWithParams` with `ConfirmDelete: didit.Bool(true)` deletes a finalized one.

## Contributing and security

See [CONTRIBUTING.md](CONTRIBUTING.md) for how to regenerate, test and release, and [SECURITY.md](SECURITY.md) to report a vulnerability.

## License

MIT, see [LICENSE](LICENSE).
