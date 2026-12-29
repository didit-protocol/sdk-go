package webhook

import (
	"strconv"
	"time"
)

// Alert is a verified alert webhook, a team alert that Didit sends to an
// Alert webhook destination (Organization settings > Team notifications).
// Alerts are separate from the verification webhooks that Verify handles:
// they have their own body, secret and signature, and VerifyAlert checks
// them.
//
// Its dynamic type is one of the *...Alert types of this package, chosen by
// the body's webhook_type; use a type switch:
//
//	switch a := alert.(type) {
//	case *webhook.VerificationInReviewAlert:
//		// a.Data.Label, a.Data.Value, a.URL
//	case *webhook.ServiceDegradedAlert:
//		// a.Data.ServiceName, a.Data.Status, a.Data.IncidentID
//	case *webhook.UnknownAlert:
//		// an alert type this version of the SDK does not know: a.Payload
//	}
//
// Every alert embeds an [AlertEnvelope], so the envelope fields (AlertID,
// Severity, Title, ...) are available on every concrete type, and through
// the interface with Envelope.
type Alert interface {
	// Type returns the alert's webhook_type, for example
	// "alert.verification.in_review".
	Type() AlertType
	// Envelope returns the fields every alert carries.
	Envelope() *AlertEnvelope
	// Raw returns the exact body that was received and verified. Every field
	// Didit sent, including data keys this package does not model, can be
	// decoded from it with json.Unmarshal. The returned slice must not be
	// modified.
	Raw() []byte

	isAlert()
}

// AlertType is an alert webhook type, the body's webhook_type field. It is
// an open set: alert types this package does not know arrive as an
// *UnknownAlert with their type preserved.
type AlertType string

// Alert webhook types with a typed alert (docs/DESIGN.md section 9.5).
const (
	AlertTypeVerificationInReview         AlertType = "alert.verification.in_review"
	AlertTypeBusinessVerificationInReview AlertType = "alert.business_verification.in_review"
	AlertTypeTransactionHeld              AlertType = "alert.transaction.held"
	AlertTypeAMLMonitoringHit             AlertType = "alert.aml.monitoring_hit"
	AlertTypeBillingLowBalance            AlertType = "alert.billing.low_balance"
	AlertTypeBillingBankConnectionsEnding AlertType = "alert.billing.bank_connections_ending"
	AlertTypeBillingAutorefillFailed      AlertType = "alert.billing.autorefill_failed"
	AlertTypeBillingBackupCardCharged     AlertType = "alert.billing.backup_card_charged"
	AlertTypeWebhookDeliveryFailing       AlertType = "alert.webhook.delivery_failing"
	AlertTypeServiceDegraded              AlertType = "alert.service.degraded"
	AlertTypeServiceRecovered             AlertType = "alert.service.recovered"
	AlertTypeTest                         AlertType = "alert.test"
)

// AlertSeverity is the severity Didit assigns to an alert type. Values other
// than the constants below are kept as sent.
type AlertSeverity string

// Known alert severities.
const (
	AlertSeverityInfo     AlertSeverity = "info"
	AlertSeverityWarning  AlertSeverity = "warning"
	AlertSeverityCritical AlertSeverity = "critical"
)

// AlertOrganization is the organization an alert belongs to.
type AlertOrganization struct {
	// ID is the organization ID (a UUID).
	ID string
	// Name is the organization name. It may be empty.
	Name string
}

// AlertEnvelope holds the fields every alert carries. Every alert type
// embeds it.
//
// Fields are decoded leniently: a field that is missing or has an unexpected
// JSON type is left at its zero value instead of failing verification. Raw
// always holds the complete body.
type AlertEnvelope struct {
	// AlertID identifies the alert ("alt_" and 16 hex characters). It stays
	// the same on every retry, so use it to deduplicate deliveries.
	AlertID string
	// WebhookType is the body's webhook_type.
	WebhookType AlertType
	// CreatedAt is when Didit created the alert, in unix seconds. It stays
	// the same on retries.
	CreatedAt int64
	// Severity is "info", "warning" or "critical".
	Severity AlertSeverity
	// Organization is the organization the alert belongs to.
	Organization AlertOrganization
	// Title is a short English headline.
	Title string
	// Subtitle is an English explanation. It may be empty.
	Subtitle string
	// URL links to the related page in the Didit console.
	URL string

	raw []byte
}

// Type returns e.WebhookType.
func (e *AlertEnvelope) Type() AlertType { return e.WebhookType }

// Envelope returns e. It lets every Alert expose its envelope.
func (e *AlertEnvelope) Envelope() *AlertEnvelope { return e }

// Raw returns the verified body; see Alert.
func (e *AlertEnvelope) Raw() []byte { return e.raw }

func (*AlertEnvelope) isAlert() {}

// AlertData is the data object every alert carries: what the alert is about.
// Some alert types add keys, which their own data types model; read any
// other key from Raw.
type AlertData struct {
	// Event is the event key, for example "session_in_review".
	Event string
	// Label is an English label for the item or value the alert concerns,
	// for example "Session".
	Label string
	// Value is the display value for the labeled item, for example "#1042".
	Value string
}

// VerificationInReviewAlert is an alert.verification.in_review alert: a live
// verification was completed and flagged for manual review.
type VerificationInReviewAlert struct {
	AlertEnvelope
	Data AlertData
}

// BusinessVerificationInReviewAlert is an
// alert.business_verification.in_review alert: a live business verification
// needs manual review.
type BusinessVerificationInReviewAlert struct {
	AlertEnvelope
	Data AlertData
}

// TransactionHeldAlert is an alert.transaction.held alert: transaction
// monitoring rules flagged a live transaction for review.
type TransactionHeldAlert struct {
	AlertEnvelope
	Data AlertData
}

// AMLMonitoringHitAlert is an alert.aml.monitoring_hit alert: ongoing AML
// monitoring found a new hit.
type AMLMonitoringHitAlert struct {
	AlertEnvelope
	Data AlertData
}

// BillingLowBalanceAlert is an alert.billing.low_balance alert: the
// organization's balance dropped below its threshold.
type BillingLowBalanceAlert struct {
	AlertEnvelope
	Data AlertData
}

// BillingBankConnectionsEndingAlert is an
// alert.billing.bank_connections_ending alert: ongoing bank connections end
// unless the coming month is paid. Until they end, Data.Label is "Deadline"
// and Data.Value its date and time; once they end, Data.Label is "Ended on".
type BillingBankConnectionsEndingAlert struct {
	AlertEnvelope
	Data AlertData
}

// BillingAutorefillFailedAlert is an alert.billing.autorefill_failed alert:
// an automatic top-up failed because the card was declined.
type BillingAutorefillFailedAlert struct {
	AlertEnvelope
	Data BillingAutorefillFailedData
}

// BillingAutorefillFailedData is the data of an
// alert.billing.autorefill_failed alert.
type BillingAutorefillFailedData struct {
	AlertData
	// Paused reports whether automatic top-ups are paused until the card is
	// updated.
	Paused bool
}

// BillingBackupCardChargedAlert is an alert.billing.backup_card_charged
// alert: an automatic charge was declined on one card and paid with a backup
// card.
type BillingBackupCardChargedAlert struct {
	AlertEnvelope
	Data AlertData
}

// WebhookDeliveryFailingAlert is an alert.webhook.delivery_failing alert:
// deliveries to one of the organization's verification webhook endpoints are
// failing.
type WebhookDeliveryFailingAlert struct {
	AlertEnvelope
	Data AlertData
}

// ServiceDegradedAlert is an alert.service.degraded alert: a service the
// organization uses is degraded or down. Data.Status is "degraded" or "down".
type ServiceDegradedAlert struct {
	AlertEnvelope
	Data ServiceStatusAlertData
}

// ServiceRecoveredAlert is an alert.service.recovered alert: the service is
// back to normal. Data.Status is "recovered", and Data.ResolvedAt and
// Data.DurationMinutes are set.
type ServiceRecoveredAlert struct {
	AlertEnvelope
	Data ServiceStatusAlertData
}

// ServiceAlertStatus is the service status an alert.service.* alert reports.
// Values other than the constants below are kept as sent.
type ServiceAlertStatus string

// Known service alert statuses.
const (
	ServiceAlertStatusDegraded  ServiceAlertStatus = "degraded"
	ServiceAlertStatusDown      ServiceAlertStatus = "down"
	ServiceAlertStatusRecovered ServiceAlertStatus = "recovered"
)

// ServiceStatusAlertData is the data of the alert.service.degraded and
// alert.service.recovered alerts. Service and IncidentID match the service
// keys and incident ids of the service status API (GET /v3/status/).
type ServiceStatusAlertData struct {
	AlertData
	// Service is the service key.
	Service string
	// Status is the service status this alert reports.
	Status ServiceAlertStatus
	// IncidentID is the incident (a UUID).
	IncidentID string
	// ServiceName is the English service name.
	ServiceName string
	// State is the incident state, "degraded" or "down". A resolved incident
	// keeps the last state it had.
	State ServiceAlertStatus
	// Affected is the affected scope, such as a registry. It may be empty.
	Affected string
	// CountryName is the affected country in English. It may be empty.
	CountryName string
	// StartedAt is when the incident started.
	StartedAt time.Time
	// ResolvedAt is when the incident ended; the zero time while it is open.
	ResolvedAt time.Time
	// DurationMinutes is the whole minutes from start to recovery; nil while
	// the incident is open.
	DurationMinutes *int64
	// Title is the English incident headline.
	Title string
	// Body is the English incident description.
	Body string
}

// TestAlert is an alert.test alert, sent when someone clicks Send test on the
// destination in the console.
type TestAlert struct {
	AlertEnvelope
	Data AlertData
}

// UnknownAlert is an alert whose type this package has no typed alert for.
// Payload keeps the whole body so nothing is lost; Type returns its
// webhook_type.
type UnknownAlert struct {
	AlertEnvelope
	// Data holds the data keys every alert carries.
	Data AlertData
	// Payload is the parsed body, with numbers as json.Number values.
	Payload map[string]any
}

// newAlert builds the typed alert for a verified body. Like newEvent it reads
// every field leniently, because the signature already passed and the whole
// body stays available through Raw.
func newAlert(body map[string]any, raw []byte) Alert {
	typ, _ := body["webhook_type"].(string)
	org, _ := body["organization"].(map[string]any)
	env := AlertEnvelope{
		AlertID:     stringField(body, "alert_id"),
		WebhookType: AlertType(typ),
		CreatedAt:   unixField(body, "created_at"),
		Severity:    AlertSeverity(stringField(body, "severity")),
		Organization: AlertOrganization{
			ID:   stringField(org, "id"),
			Name: stringField(org, "name"),
		},
		Title:    stringField(body, "title"),
		Subtitle: stringField(body, "subtitle"),
		URL:      stringField(body, "url"),
		raw:      raw,
	}
	data, _ := body["data"].(map[string]any)
	common := alertData(data)

	switch env.WebhookType {
	case AlertTypeVerificationInReview:
		return &VerificationInReviewAlert{AlertEnvelope: env, Data: common}
	case AlertTypeBusinessVerificationInReview:
		return &BusinessVerificationInReviewAlert{AlertEnvelope: env, Data: common}
	case AlertTypeTransactionHeld:
		return &TransactionHeldAlert{AlertEnvelope: env, Data: common}
	case AlertTypeAMLMonitoringHit:
		return &AMLMonitoringHitAlert{AlertEnvelope: env, Data: common}
	case AlertTypeBillingLowBalance:
		return &BillingLowBalanceAlert{AlertEnvelope: env, Data: common}
	case AlertTypeBillingBankConnectionsEnding:
		return &BillingBankConnectionsEndingAlert{AlertEnvelope: env, Data: common}
	case AlertTypeBillingAutorefillFailed:
		return &BillingAutorefillFailedAlert{AlertEnvelope: env, Data: BillingAutorefillFailedData{
			AlertData: common,
			Paused:    boolField(data, "paused"),
		}}
	case AlertTypeBillingBackupCardCharged:
		return &BillingBackupCardChargedAlert{AlertEnvelope: env, Data: common}
	case AlertTypeWebhookDeliveryFailing:
		return &WebhookDeliveryFailingAlert{AlertEnvelope: env, Data: common}
	case AlertTypeServiceDegraded:
		return &ServiceDegradedAlert{AlertEnvelope: env, Data: serviceStatusData(data, common)}
	case AlertTypeServiceRecovered:
		return &ServiceRecoveredAlert{AlertEnvelope: env, Data: serviceStatusData(data, common)}
	case AlertTypeTest:
		return &TestAlert{AlertEnvelope: env, Data: common}
	}
	return &UnknownAlert{AlertEnvelope: env, Data: common, Payload: body}
}

func alertData(data map[string]any) AlertData {
	return AlertData{
		Event: stringField(data, "event"),
		Label: stringField(data, "label"),
		Value: stringField(data, "value"),
	}
}

func serviceStatusData(data map[string]any, common AlertData) ServiceStatusAlertData {
	return ServiceStatusAlertData{
		AlertData:       common,
		Service:         stringField(data, "service"),
		Status:          ServiceAlertStatus(stringField(data, "status")),
		IncidentID:      stringField(data, "incident_id"),
		ServiceName:     stringField(data, "service_name"),
		State:           ServiceAlertStatus(stringField(data, "state")),
		Affected:        stringField(data, "affected"),
		CountryName:     stringField(data, "country_name"),
		StartedAt:       timeField(data, "started_at"),
		ResolvedAt:      timeField(data, "resolved_at"),
		DurationMinutes: optionalIntField(data, "duration_minutes"),
		Title:           stringField(data, "title"),
		Body:            stringField(data, "body"),
	}
}

// optionalIntField returns an integer field, or nil when it is missing, null
// or not an integer within the int64 range.
func optionalIntField(body map[string]any, key string) *int64 {
	s, ok := integerText(body[key])
	if !ok {
		return nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return nil
	}
	return &n
}
