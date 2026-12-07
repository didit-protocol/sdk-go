package webhook

import (
	"bytes"
	"net/http"

	didit "github.com/didit-protocol/sdk-go"
)

// VerifyAlert checks an alert webhook delivery and returns its typed alert.
// Alert webhooks are the team alerts Didit sends to an Alert webhook
// destination; they are signed differently from verification webhooks, so
// use Verify for those and VerifyAlert for these.
//
// payload is the request body exactly as received and header the request
// headers (names are matched case-insensitively). secret is the
// destination's full signing secret, including its "whsec_" prefix.
// WithSecrets adds more secrets to accept and WithTolerance changes the
// tolerance; WithAllowSimple has no effect, because alerts have no simple
// signature.
//
// The checks run in this order, and the body is parsed only after the
// signature matched:
//
//  1. An empty secret returns a *didit.ConfigurationError.
//  2. X-Timestamp must be present and made of decimal digits
//     (missing_timestamp), and within the tolerance of the current time
//     (timestamp_out_of_tolerance).
//  3. X-Signature-V2 must be present (missing_signature) and, for one of
//     the secrets, equal the lowercase hex HMAC-SHA256 of X-Timestamp, a
//     period and the raw body (invalid_signature). It is compared in
//     constant time, and only a value of 64 lowercase hex characters can
//     match.
//  4. The body must be a UTF-8 JSON object (invalid_payload).
//
// Every verification failure is a *didit.WebhookVerificationError whose
// Reason says what failed. Respond to one with 400, not 401: Didit marks a
// destination that answers 401, 403, 404 or 410 for reconnection.
//
// Rotating the secret in the console replaces it at once, with no header
// signed by the previous secret, so deploy the new secret immediately.
func VerifyAlert(payload []byte, header http.Header, secret string, opts ...Option) (Alert, error) {
	cfg, err := newConfig(secret, opts)
	if err != nil {
		return nil, err
	}
	ts := headerValue(header, headerTimestamp)
	if !isAlertTimestamp(ts) {
		return nil, verificationError(didit.WebhookReasonMissingTimestamp, "X-Timestamp is missing or not unix seconds")
	}
	normalized, _ := decimalText(ts)
	if !withinTolerance(normalized, cfg.now(), cfg.tolerance) {
		return nil, verificationError(didit.WebhookReasonTimestampOutOfTolerance,
			"timestamp is more than "+cfg.tolerance.String()+" away from the current time")
	}
	sig := headerValue(header, headerSignatureV2)
	if sig == "" {
		return nil, verificationError(didit.WebhookReasonMissingSignature, "no X-Signature-V2 header")
	}
	sigs := decodeSignatures(sig)
	msg := make([]byte, 0, len(ts)+1+len(payload))
	msg = append(append(append(msg, ts...), '.'), payload...)
	matched := false
	for _, s := range cfg.secrets {
		if matches([]byte(s), msg, sigs) {
			matched = true
			break
		}
	}
	if !matched {
		return nil, verificationError(didit.WebhookReasonInvalidSignature, "no signature matches the secret")
	}
	v, err := parseJSON(payload)
	if err != nil {
		return nil, err
	}
	body, ok := v.(map[string]any)
	if !ok {
		return nil, invalidPayload("body is not a JSON object")
	}
	return newAlert(body, bytes.Clone(payload)), nil
}

// isAlertTimestamp reports whether s is unix seconds as Didit writes them in
// X-Timestamp: one or more decimal digits, with no sign.
func isAlertTimestamp(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return false
		}
	}
	return true
}
