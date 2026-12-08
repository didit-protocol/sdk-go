package webhook_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	didit "github.com/didit-protocol/sdk-go"
	"github.com/didit-protocol/sdk-go/webhook"
)

// alertTimestamp is the X-Timestamp of the test alert deliveries; testNow is
// ten seconds later.
var alertTimestamp = strconv.FormatInt(testTimestamp, 10)

// alertHeaders returns the headers Didit sends with an alert: X-Timestamp,
// and X-Signature-V2 as the HMAC of the timestamp, a period and the body.
func alertHeaders(body []byte, ts, secret string) http.Header {
	h := http.Header{}
	h.Set("X-Timestamp", ts)
	h.Set("X-Signature-V2", hmacHex(secret, append([]byte(ts+"."), body...)))
	return h
}

// alertExamples reads testdata/alert-examples.json: the example of every
// alert type in the contract (mintlify-docs openapi-25.json, x-webhooks),
// as compact JSON with sorted keys, the way Didit sends it.
func alertExamples(t *testing.T) map[webhook.AlertType][]byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "alert-examples.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m map[webhook.AlertType]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	out := make(map[webhook.AlertType][]byte, len(m))
	for k, v := range m {
		out[k] = []byte(v)
	}
	return out
}

func verifyAlert(t *testing.T, body []byte) webhook.Alert {
	t.Helper()
	a, err := webhook.VerifyAlert(body, alertHeaders(body, alertTimestamp, testSecret), testSecret, testNow)
	if err != nil {
		t.Fatalf("VerifyAlert: %v", err)
	}
	return a
}

func wantAlertReason(t *testing.T, err error, want didit.WebhookVerificationReason) {
	t.Helper()
	var verr *didit.WebhookVerificationError
	if !errors.As(err, &verr) {
		t.Fatalf("got error %v (%T), want a WebhookVerificationError with reason %s", err, err, want)
	}
	if verr.Reason != want {
		t.Fatalf("reason %s (%s), want %s", verr.Reason, verr.Message, want)
	}
}

func TestVerifyAlertPublishedExamples(t *testing.T) {
	wantTypes := map[webhook.AlertType]webhook.Alert{
		webhook.AlertTypeVerificationInReview:         &webhook.VerificationInReviewAlert{},
		webhook.AlertTypeBusinessVerificationInReview: &webhook.BusinessVerificationInReviewAlert{},
		webhook.AlertTypeTransactionHeld:              &webhook.TransactionHeldAlert{},
		webhook.AlertTypeAMLMonitoringHit:             &webhook.AMLMonitoringHitAlert{},
		webhook.AlertTypeBillingLowBalance:            &webhook.BillingLowBalanceAlert{},
		webhook.AlertTypeBillingBankConnectionsEnding: &webhook.BillingBankConnectionsEndingAlert{},
		webhook.AlertTypeBillingAutorefillFailed:      &webhook.BillingAutorefillFailedAlert{},
		webhook.AlertTypeBillingBackupCardCharged:     &webhook.BillingBackupCardChargedAlert{},
		webhook.AlertTypeWebhookDeliveryFailing:       &webhook.WebhookDeliveryFailingAlert{},
		webhook.AlertTypeServiceDegraded:              &webhook.ServiceDegradedAlert{},
		webhook.AlertTypeServiceRecovered:             &webhook.ServiceRecoveredAlert{},
		webhook.AlertTypeTest:                         &webhook.TestAlert{},
	}
	examples := alertExamples(t)
	if len(examples) != len(wantTypes) {
		t.Fatalf("%d examples, want one per alert type (%d)", len(examples), len(wantTypes))
	}
	for typ, body := range examples {
		t.Run(string(typ), func(t *testing.T) {
			want, ok := wantTypes[typ]
			if !ok {
				t.Fatalf("example for %s, which has no typed alert", typ)
			}
			a := verifyAlert(t, body)
			if reflect.TypeOf(a) != reflect.TypeOf(want) {
				t.Fatalf("got %T, want %T", a, want)
			}
			if a.Type() != typ || !bytes.Equal(a.Raw(), body) {
				t.Fatalf("Type %q, Raw %s", a.Type(), a.Raw())
			}
			var src struct {
				AlertID      string `json:"alert_id"`
				CreatedAt    int64  `json:"created_at"`
				Severity     string `json:"severity"`
				Organization struct {
					ID   string `json:"id"`
					Name string `json:"name"`
				} `json:"organization"`
				Title    string         `json:"title"`
				Subtitle string         `json:"subtitle"`
				URL      string         `json:"url"`
				Data     map[string]any `json:"data"`
			}
			if err := json.Unmarshal(body, &src); err != nil {
				t.Fatal(err)
			}
			env := a.Envelope()
			wantEnv := webhook.AlertEnvelope{
				AlertID:      src.AlertID,
				WebhookType:  typ,
				CreatedAt:    src.CreatedAt,
				Severity:     webhook.AlertSeverity(src.Severity),
				Organization: webhook.AlertOrganization{ID: src.Organization.ID, Name: src.Organization.Name},
				Title:        src.Title,
				Subtitle:     src.Subtitle,
				URL:          src.URL,
			}
			// Copy the exported fields only: the envelope also keeps the body.
			got := webhook.AlertEnvelope{
				AlertID: env.AlertID, WebhookType: env.WebhookType, CreatedAt: env.CreatedAt, Severity: env.Severity,
				Organization: env.Organization, Title: env.Title, Subtitle: env.Subtitle, URL: env.URL,
			}
			if !reflect.DeepEqual(got, wantEnv) || env.AlertID == "" || env.CreatedAt == 0 || env.Severity == "" || env.URL == "" {
				t.Fatalf("envelope %+v, want %+v", got, wantEnv)
			}
			data := reflect.ValueOf(a).Elem().FieldByName("Data")
			common := data.FieldByName("AlertData")
			if !common.IsValid() {
				common = data
			}
			wantData := webhook.AlertData{
				Event: src.Data["event"].(string), Label: src.Data["label"].(string), Value: src.Data["value"].(string),
			}
			if common.Interface().(webhook.AlertData) != wantData || wantData.Event == "" {
				t.Fatalf("data %+v, want %+v", common.Interface(), wantData)
			}
		})
	}
}

func TestVerifyAlertTypedData(t *testing.T) {
	examples := alertExamples(t)

	a := verifyAlert(t, examples[webhook.AlertTypeBillingAutorefillFailed]).(*webhook.BillingAutorefillFailedAlert)
	if !a.Data.Paused || a.Data.Event != "auto_refill_failed" || a.Severity != webhook.AlertSeverityCritical {
		t.Fatalf("got %+v", a)
	}

	d := verifyAlert(t, examples[webhook.AlertTypeServiceDegraded]).(*webhook.ServiceDegradedAlert)
	wantDegraded := webhook.ServiceStatusAlertData{
		AlertData:   webhook.AlertData{Event: "service_status_down", Label: "Service", Value: "AML screening"},
		Service:     "service_aml_screening",
		Status:      webhook.ServiceAlertStatusDegraded,
		IncidentID:  "00000000-0000-4000-8000-000000000005",
		ServiceName: "AML screening",
		State:       webhook.ServiceAlertStatusDegraded,
		StartedAt:   time.Date(2026, 11, 25, 8, 0, 0, 0, time.UTC),
		Title:       "AML screening is degraded.",
		Body:        "AML screening checks may be slow or fail since 08:00 UTC.",
	}
	if !d.Data.StartedAt.Equal(wantDegraded.StartedAt) {
		t.Fatalf("StartedAt %v", d.Data.StartedAt)
	}
	d.Data.StartedAt = wantDegraded.StartedAt
	if !reflect.DeepEqual(d.Data, wantDegraded) {
		t.Fatalf("got %+v\nwant %+v", d.Data, wantDegraded)
	}

	r := verifyAlert(t, examples[webhook.AlertTypeServiceRecovered]).(*webhook.ServiceRecoveredAlert)
	if r.Data.Status != webhook.ServiceAlertStatusRecovered || r.Data.DurationMinutes == nil || *r.Data.DurationMinutes != 15 ||
		!r.Data.ResolvedAt.Equal(time.Date(2026, 11, 25, 8, 15, 0, 0, time.UTC)) || r.Severity != webhook.AlertSeverityInfo {
		t.Fatalf("got %+v", r.Data)
	}
}

// TestVerifyAlertKnownSignature checks a signature computed outside this
// package (Python's hmac over b"1760702400." + body) for the alert.test
// example.
func TestVerifyAlertKnownSignature(t *testing.T) {
	body := alertExamples(t)[webhook.AlertTypeTest]
	h := http.Header{}
	h.Set("X-Timestamp", "1760702400")
	h.Set("X-Signature-V2", "2178926741808c55f4fd8ee7139d946bd93545c93ba8ffa318e2d5eaaffc8a3f")
	a, err := webhook.VerifyAlert(body, h, testSecret, testNow)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := a.(*webhook.TestAlert); !ok {
		t.Fatalf("got %T", a)
	}
}

// TestVerifyAlertSharedVector is the known-answer vector shared by the seven server SDKs.
func TestVerifyAlertSharedVector(t *testing.T) {
	body := []byte(`{"alert_id":"alt_000000000000000c","webhook_type":"alert.test"}`)
	h := http.Header{}
	h.Set("X-Timestamp", "1795594511")
	h.Set("X-Signature-V2", "eabd9c5f20bfde457bbdc509e0785a42e3719c6940d78b2d77fb9e248344a338")
	at := webhook.WithClock(func() time.Time { return time.Unix(1795594511, 0) })
	a, err := webhook.VerifyAlert(body, h, "whsec_test_alert_0123456789abcdef", at)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := a.(*webhook.TestAlert); !ok || a.Envelope().AlertID != "alt_000000000000000c" {
		t.Fatalf("got %T %+v", a, a.Envelope())
	}
	_, err = webhook.VerifyAlert(body, h, "test_alert_0123456789abcdef", at)
	wantAlertReason(t, err, didit.WebhookReasonInvalidSignature)
}

func TestVerifyAlertRejects(t *testing.T) {
	body := alertExamples(t)[webhook.AlertTypeVerificationInReview]
	good := alertHeaders(body, alertTimestamp, testSecret)
	withHeader := func(name, value string) http.Header {
		h := good.Clone()
		if value == "" {
			h.Del(name)
		} else {
			h.Set(name, value)
		}
		return h
	}
	sig := good.Get("X-Signature-V2")
	changed := bytes.Replace(body, []byte(`"#1042"`), []byte(`"#1043"`), 1)
	if bytes.Equal(changed, body) {
		t.Fatal("test body has no #1042")
	}
	stale := strconv.FormatInt(testTimestamp-301, 10)
	future := strconv.FormatInt(testTimestamp+311, 10)

	cases := []struct {
		name   string
		body   []byte
		header http.Header
		secret string
		want   didit.WebhookVerificationReason
	}{
		{"changed byte", changed, good, testSecret, didit.WebhookReasonInvalidSignature},
		{"appended whitespace", append(bytes.Clone(body), '\n'), good, testSecret, didit.WebhookReasonInvalidSignature},
		{"wrong secret", body, good, otherTestSecret, didit.WebhookReasonInvalidSignature},
		{"secret without whsec_ prefix", body, alertHeaders(body, alertTimestamp, strings.TrimPrefix(testSecret, "whsec_")), testSecret, didit.WebhookReasonInvalidSignature},
		{"uppercase hex", body, withHeader("X-Signature-V2", strings.ToUpper(sig)), testSecret, didit.WebhookReasonInvalidSignature},
		{"truncated hex", body, withHeader("X-Signature-V2", sig[:63]), testSecret, didit.WebhookReasonInvalidSignature},
		{"not hex", body, withHeader("X-Signature-V2", strings.Repeat("z", 64)), testSecret, didit.WebhookReasonInvalidSignature},
		{"signature of body only", body, withHeader("X-Signature-V2", hmacHex(testSecret, body)), testSecret, didit.WebhookReasonInvalidSignature},
		{"timestamp changed after signing", body, withHeader("X-Timestamp", strconv.FormatInt(testTimestamp+1, 10)), testSecret, didit.WebhookReasonInvalidSignature},
		{"signature missing", body, withHeader("X-Signature-V2", ""), testSecret, didit.WebhookReasonMissingSignature},
		{"only X-Signature", body, func() http.Header {
			h := withHeader("X-Signature-V2", "")
			h.Set("X-Signature", sig)
			return h
		}(), testSecret, didit.WebhookReasonMissingSignature},
		{"stale timestamp", body, alertHeaders(body, stale, testSecret), testSecret, didit.WebhookReasonTimestampOutOfTolerance},
		{"future timestamp", body, alertHeaders(body, future, testSecret), testSecret, didit.WebhookReasonTimestampOutOfTolerance},
		{"20-digit timestamp", body, alertHeaders(body, strings.Repeat("9", 20), testSecret), testSecret, didit.WebhookReasonTimestampOutOfTolerance},
		{"huge timestamp", body, alertHeaders(body, strings.Repeat("9", 40), testSecret), testSecret, didit.WebhookReasonTimestampOutOfTolerance},
		{"huge zero-padded stale timestamp", body, alertHeaders(body, strings.Repeat("0", 30)+stale, testSecret), testSecret, didit.WebhookReasonTimestampOutOfTolerance},
		{"padded timestamp", body, withHeader("X-Timestamp", " "+alertTimestamp+" "), testSecret, didit.WebhookReasonMissingTimestamp},
		{"timestamp with newline", body, withHeader("X-Timestamp", alertTimestamp+"\n"), testSecret, didit.WebhookReasonMissingTimestamp},
		{"padded signature", body, withHeader("X-Signature-V2", " "+sig+" "), testSecret, didit.WebhookReasonInvalidSignature},
		{"blank signature", body, withHeader("X-Signature-V2", " "), testSecret, didit.WebhookReasonInvalidSignature},
		{"timestamp missing", body, withHeader("X-Timestamp", ""), testSecret, didit.WebhookReasonMissingTimestamp},
		{"timestamp with fraction", body, alertHeaders(body, alertTimestamp+".5", testSecret), testSecret, didit.WebhookReasonMissingTimestamp},
		{"negative timestamp", body, alertHeaders(body, "-"+alertTimestamp, testSecret), testSecret, didit.WebhookReasonMissingTimestamp},
		{"signed timestamp", body, alertHeaders(body, "+"+alertTimestamp, testSecret), testSecret, didit.WebhookReasonMissingTimestamp},
		{"stale and bad signature", changed, alertHeaders(body, stale, testSecret), testSecret, didit.WebhookReasonTimestampOutOfTolerance},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, err := webhook.VerifyAlert(tc.body, tc.header, tc.secret, testNow)
			if a != nil {
				t.Fatalf("got alert %T", a)
			}
			wantAlertReason(t, err, tc.want)
		})
	}
}

func TestVerifyAlertTolerance(t *testing.T) {
	body := alertExamples(t)[webhook.AlertTypeTest]
	h := alertHeaders(body, alertTimestamp, testSecret)
	for _, off := range []int64{-300, 300} {
		if _, err := webhook.VerifyAlert(body, h, testSecret, clockAt(testTimestamp+off)); err != nil {
			t.Fatalf("offset %d: %v", off, err)
		}
	}
	_, err := webhook.VerifyAlert(body, h, testSecret, webhook.WithClock(func() time.Time {
		return time.Unix(testTimestamp+300, 1)
	}))
	wantAlertReason(t, err, didit.WebhookReasonTimestampOutOfTolerance)
	_, err = webhook.VerifyAlert(body, h, testSecret, clockAt(testTimestamp+60), webhook.WithTolerance(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	_, err = webhook.VerifyAlert(body, h, testSecret, clockAt(testTimestamp+61), webhook.WithTolerance(time.Minute))
	wantAlertReason(t, err, didit.WebhookReasonTimestampOutOfTolerance)
	// Leading zeros are part of the signed text, and the same instant.
	// The tolerance applies to the value, so a current time padded past 20
	// characters still passes.
	for _, padded := range []string{"00" + alertTimestamp, strings.Repeat("0", 30) + alertTimestamp} {
		if _, err := webhook.VerifyAlert(body, alertHeaders(body, padded, testSecret), testSecret, testNow); err != nil {
			t.Fatalf("%s: %v", padded, err)
		}
	}
}

func TestVerifyAlertConfiguration(t *testing.T) {
	body := alertExamples(t)[webhook.AlertTypeTest]
	h := alertHeaders(body, alertTimestamp, testSecret)
	var cerr *didit.ConfigurationError
	if _, err := webhook.VerifyAlert(body, h, "", testNow); !errors.As(err, &cerr) {
		t.Fatalf("empty secret: %v", err)
	}
	if _, err := webhook.VerifyAlert(body, h, testSecret, testNow, webhook.WithSecrets("")); !errors.As(err, &cerr) {
		t.Fatalf("empty extra secret: %v", err)
	}
	if _, err := webhook.VerifyAlert(body, h, testSecret, testNow, webhook.WithTolerance(-time.Second)); !errors.As(err, &cerr) {
		t.Fatalf("negative tolerance: %v", err)
	}
	// An empty secret is reported before anything about the delivery.
	if _, err := webhook.VerifyAlert(nil, nil, ""); !errors.As(err, &cerr) {
		t.Fatalf("empty secret, empty delivery: %v", err)
	}
}

func TestVerifyAlertSecretsAndHeaders(t *testing.T) {
	body := alertExamples(t)[webhook.AlertTypeTest]
	h := alertHeaders(body, alertTimestamp, otherTestSecret)
	if _, err := webhook.VerifyAlert(body, h, testSecret, testNow,
		webhook.WithSecrets("whsec_test_unused_before", otherTestSecret, "whsec_test_unused_after")); err != nil {
		t.Fatalf("matching additional secret among non-matching secrets: %v", err)
	}
	// Header names as a map literal, not in canonical form.
	good := alertHeaders(body, alertTimestamp, testSecret)
	lower := http.Header{
		"x-timestamp":    {alertTimestamp},
		"x-signature-v2": {good.Get("X-Signature-V2")},
	}
	if _, err := webhook.VerifyAlert(body, lower, testSecret, testNow, webhook.WithSecrets(otherTestSecret)); err != nil {
		t.Fatalf("lowercase headers: %v", err)
	}
	// Values are used as received, whatever the name's case: padding is
	// never trimmed away.
	lower["x-timestamp"] = []string{" " + alertTimestamp + " "}
	_, err := webhook.VerifyAlert(body, lower, testSecret, testNow)
	wantAlertReason(t, err, didit.WebhookReasonMissingTimestamp)
	lower["x-timestamp"] = []string{alertTimestamp}
	lower["x-signature-v2"] = []string{good.Get("X-Signature-V2") + " "}
	_, err = webhook.VerifyAlert(body, lower, testSecret, testNow)
	wantAlertReason(t, err, didit.WebhookReasonInvalidSignature)
	// Leading zeros are digits: the HMAC covers the header as sent.
	zeros := "0" + alertTimestamp
	if _, err := webhook.VerifyAlert(body, alertHeaders(body, zeros, testSecret), testSecret, testNow); err != nil {
		t.Fatalf("leading zero: %v", err)
	}
	// WithAllowSimple changes nothing for alerts.
	if _, err := webhook.VerifyAlert(body, good, testSecret, testNow, webhook.WithAllowSimple()); err != nil {
		t.Fatal(err)
	}
}

// TestVerifyAlertParsesAfterSignature checks that the body is parsed only
// once the signature matched.
func TestVerifyAlertParsesAfterSignature(t *testing.T) {
	for _, body := range [][]byte{[]byte(`{"webhook_type":`), []byte(`[1,2]`), []byte("{\"a\":\"\xff\"}"), nil, []byte(`{} {}`), []byte(`{}`), []byte(`{"webhook_type":123}`), []byte(`{"webhook_type":null}`)} {
		_, err := webhook.VerifyAlert(body, alertHeaders(body, alertTimestamp, testSecret), testSecret, testNow)
		wantAlertReason(t, err, didit.WebhookReasonInvalidPayload)
		_, err = webhook.VerifyAlert(body, alertHeaders(body, alertTimestamp, otherTestSecret), testSecret, testNow)
		wantAlertReason(t, err, didit.WebhookReasonInvalidSignature)
	}
}

// TestAlertAndVerificationVerifiersAreSeparate checks that neither verifier
// accepts the other kind of delivery.
func TestAlertAndVerificationVerifiersAreSeparate(t *testing.T) {
	alertBody := alertExamples(t)[webhook.AlertTypeTest]
	_, err := webhook.Verify(alertBody, alertHeaders(alertBody, alertTimestamp, testSecret), testSecret, testNow)
	wantAlertReason(t, err, didit.WebhookReasonMissingTimestamp)

	// A verification webhook carries X-Timestamp and X-Signature-V2 too, but
	// its X-Signature-V2 signs the canonical JSON.
	body, h := signedBody(t, with(envelope(string(webhook.TypeStatusUpdated)), "session_id", "s-1", "status", "Approved"), testSecret)
	if _, err := webhook.Verify(body, h, testSecret, testNow); err != nil {
		t.Fatal(err)
	}
	_, err = webhook.VerifyAlert(body, h, testSecret, testNow)
	wantAlertReason(t, err, didit.WebhookReasonInvalidSignature)
}

func TestVerifyAlertForwardCompatible(t *testing.T) {
	body := []byte(`{"alert_id":"alt_00000000000000ff","created_at":1795594600,"data":{"event":"new_event","label":"Item","new_key":{"n":1},"value":"#7"},` +
		`"new_top_level":true,"organization":{"id":"00000000-0000-4000-8000-000000000001","name":"Example"},"severity":"emergency",` +
		`"subtitle":"","title":"Something new","url":"https://business.didit.me/console","webhook_type":"alert.something.new"}`)
	a := verifyAlert(t, body)
	u, ok := a.(*webhook.UnknownAlert)
	if !ok {
		t.Fatalf("got %T, want *webhook.UnknownAlert", a)
	}
	if u.Type() != "alert.something.new" || u.AlertID != "alt_00000000000000ff" || u.Severity != "emergency" ||
		u.Organization.Name != "Example" || u.Data != (webhook.AlertData{Event: "new_event", Label: "Item", Value: "#7"}) {
		t.Fatalf("got %+v", u)
	}
	if u.Payload["new_top_level"] != true || u.Payload["created_at"] != json.Number("1795594600") {
		t.Fatalf("payload %v", u.Payload)
	}

	// A known type with data keys and top-level keys this package does not
	// model keeps its typed alert, and Raw still has the keys.
	known := []byte(`{"alert_id":"alt_0000000000000007","created_at":1795594506,"data":{"card_last4":"4242","event":"auto_refill_failed",` +
		`"label":"Top-up","paused":false,"value":"$50.00"},"extra":[1],"organization":{"id":"o","name":""},"severity":"critical",` +
		`"subtitle":"","title":"Auto-refill failed","url":"https://business.didit.me","webhook_type":"alert.billing.autorefill_failed"}`)
	k, ok := verifyAlert(t, known).(*webhook.BillingAutorefillFailedAlert)
	if !ok || k.Data.Paused || k.Data.Value != "$50.00" {
		t.Fatalf("got %#v", k)
	}
	var extra struct {
		Data struct {
			CardLast4 string `json:"card_last4"`
		} `json:"data"`
	}
	if err := json.Unmarshal(k.Raw(), &extra); err != nil || extra.Data.CardLast4 != "4242" {
		t.Fatalf("Raw: %v %+v", err, extra)
	}
}

func TestVerifyAlertLenientFields(t *testing.T) {
	body := []byte(`{"alert_id":7,"created_at":"2026-11-25T08:00:00Z","data":"not an object","organization":[],"severity":null,` +
		`"webhook_type":"alert.service.recovered"}`)
	a, ok := verifyAlert(t, body).(*webhook.ServiceRecoveredAlert)
	if !ok {
		t.Fatalf("got %T", a)
	}
	if a.AlertID != "7" || a.CreatedAt != time.Date(2026, 11, 25, 8, 0, 0, 0, time.UTC).Unix() || a.Severity != "" ||
		a.Organization != (webhook.AlertOrganization{}) || !reflect.DeepEqual(a.Data, webhook.ServiceStatusAlertData{}) {
		t.Fatalf("got %+v", a)
	}

	body = []byte(`{"data":{"duration_minutes":1.5,"resolved_at":"yesterday","started_at":5},"webhook_type":"alert.service.degraded"}`)
	d := verifyAlert(t, body).(*webhook.ServiceDegradedAlert)
	if d.Data.DurationMinutes != nil || !d.Data.ResolvedAt.IsZero() || !d.Data.StartedAt.IsZero() {
		t.Fatalf("got %+v", d.Data)
	}

	body = []byte(`{"data":{"duration_minutes":99999999999999999999},"webhook_type":"alert.service.recovered"}`)
	if r := verifyAlert(t, body).(*webhook.ServiceRecoveredAlert); r.Data.DurationMinutes != nil {
		t.Fatalf("got %d", *r.Data.DurationMinutes)
	}
}

// TestAlertExamplesMatchContract compares testdata/alert-examples.json with
// the alert examples of openapi/verification.json, and the typed alerts
// with its AlertWebhookType enum. The spec sync brings the alert family into
// that copy once mintlify-docs #942 is published; until then there is
// nothing to compare.
func TestAlertExamplesMatchContract(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "openapi", "verification.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Webhooks map[string]struct {
			Post struct {
				RequestBody struct {
					Content map[string]struct {
						Example json.RawMessage `json:"example"`
					} `json:"content"`
				} `json:"requestBody"`
			} `json:"post"`
		} `json:"x-webhooks"`
		Components struct {
			Schemas map[string]struct {
				Enum []string `json:"enum"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	enum := doc.Components.Schemas["AlertWebhookType"].Enum
	if enum == nil {
		t.Skip("openapi/verification.json has no alert webhooks yet")
	}
	examples := alertExamples(t)
	var have []string
	for typ := range examples {
		have = append(have, string(typ))
	}
	sort.Strings(have)
	sort.Strings(enum)
	if !reflect.DeepEqual(have, enum) {
		t.Fatalf("typed alerts %v, contract AlertWebhookType %v", have, enum)
	}
	for _, typ := range enum {
		ex := doc.Webhooks[typ].Post.RequestBody.Content["application/json"].Example
		if ex == nil {
			t.Fatalf("%s: no example in the contract", typ)
		}
		var a, b any
		if err := json.Unmarshal(ex, &a); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(examples[webhook.AlertType(typ)], &b); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(a, b) {
			t.Fatalf("%s: testdata example differs from the contract's\n%s", typ, ex)
		}
	}
}
