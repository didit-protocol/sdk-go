package webhook_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"time"

	didit "github.com/didit-protocol/sdk-go"
	"github.com/didit-protocol/sdk-go/webhook"
)

// In production, read the alert destination's full secret, including its
// "whsec_" prefix, from your configuration, for example
// os.Getenv("DIDIT_ALERT_SECRET").
const alertSecret = "whsec_test_example_alert_5c6d7e8f90a1b2c3d4e5f60718293a4b"

// maxAlertBody bounds the body a receiver reads; alerts are a few KiB.
const maxAlertBody = 1 << 20

// newAlertHandler returns a net/http handler for Didit alert webhooks. It
// refuses to build one without a secret, so no route is ever served
// unverified.
func newAlertHandler(secret string) (http.HandlerFunc, error) {
	if secret == "" {
		return nil, errors.New("no Didit alert secret configured")
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		// Read the raw body, with a size limit. VerifyAlert needs the exact bytes.
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxAlertBody))
		if err != nil {
			http.Error(w, "cannot read body", http.StatusBadRequest)
			return
		}

		alert, err := webhook.VerifyAlert(body, r.Header, secret)
		if err != nil {
			var verr *didit.WebhookVerificationError
			if errors.As(err, &verr) {
				log.Printf("rejected Didit alert: %s", verr.Reason)
			}
			// Answer 400, not 401: Didit marks a destination that answers 401,
			// 403, 404 or 410 for reconnection.
			http.Error(w, "invalid alert", http.StatusBadRequest)
			return
		}

		// Didit retries alerts: deduplicate on alert.Envelope().AlertID (in
		// a store with a size limit or expiry), answer within 5 seconds and
		// do slow work asynchronously.
		switch a := alert.(type) {
		case *webhook.VerificationInReviewAlert:
			fmt.Printf("%s: %s %s, see %s\n", a.Title, a.Data.Label, a.Data.Value, a.URL)
		case *webhook.ServiceDegradedAlert:
			fmt.Printf("%s is %s (incident %s)\n", a.Data.ServiceName, a.Data.Status, a.Data.IncidentID)
		case *webhook.BillingAutorefillFailedAlert:
			fmt.Printf("auto-refill failed, paused: %t\n", a.Data.Paused)
		case *webhook.UnknownAlert:
			fmt.Printf("ignoring alert type %s\n", a.Type())
		default:
			fmt.Printf("%s alert: %s\n", alert.Envelope().Severity, alert.Envelope().Title)
		}
		w.WriteHeader(http.StatusNoContent)
	}, nil
}

// This example receives an alert webhook in a net/http handler. The second
// half plays Didit's part and sends a signed alert to the handler.
func ExampleVerifyAlert() {
	body := `{"alert_id":"alt_0000000000000001","created_at":1795594500,` +
		`"data":{"event":"session_in_review","label":"Session","value":"#1042"},` +
		`"organization":{"id":"00000000-0000-4000-8000-000000000001","name":""},"severity":"warning",` +
		`"subtitle":"A KYC or KYB verification was completed and flagged for manual review.",` +
		`"title":"Verification in review","url":"https://business.didit.me/console","webhook_type":"alert.verification.in_review"}`

	// Didit's X-Signature-V2: the HMAC-SHA256 of X-Timestamp, "." and the body.
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	mac := hmac.New(sha256.New, []byte(alertSecret))
	mac.Write([]byte(ts + "." + body))
	signature := hex.EncodeToString(mac.Sum(nil))

	req := httptest.NewRequest(http.MethodPost, "/webhooks/didit-alerts", strings.NewReader(body))
	req.Header.Set("X-Timestamp", ts)
	req.Header.Set("X-Signature-V2", signature)
	handleDiditAlert, err := newAlertHandler(alertSecret)
	if err != nil {
		log.Fatal(err) // no secret: do not register the route
	}
	rec := httptest.NewRecorder()
	handleDiditAlert(rec, req)
	fmt.Println(rec.Code)

	// An alert whose body was altered is rejected.
	req = httptest.NewRequest(http.MethodPost, "/webhooks/didit-alerts", strings.NewReader(strings.Replace(body, "#1042", "#1043", 1)))
	req.Header.Set("X-Timestamp", ts)
	req.Header.Set("X-Signature-V2", signature)
	rec = httptest.NewRecorder()
	handleDiditAlert(rec, req)
	fmt.Println(rec.Code)

	// Only POST is accepted.
	rec = httptest.NewRecorder()
	handleDiditAlert(rec, httptest.NewRequest(http.MethodGet, "/webhooks/didit-alerts", nil))
	fmt.Println(rec.Code, rec.Header().Get("Allow"))

	// Without a secret there is no handler.
	_, err = newAlertHandler("")
	fmt.Println(err)

	// Output:
	// Verification in review: Session #1042, see https://business.didit.me/console
	// 204
	// 400
	// 405 POST
	// no Didit alert secret configured
}
