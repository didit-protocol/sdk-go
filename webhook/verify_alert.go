package webhook

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"net/http"
	"strings"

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
//  2. X-Timestamp must be present and only decimal digits
//     (missing_timestamp), and its numeric value, leading zeros ignored,
//     must be within the tolerance of the current time
//     (timestamp_out_of_tolerance). The HMAC covers the header as sent.
//  3. X-Signature-V2 must be present (missing_signature), be 64 lowercase
//     hex characters and, for one of the secrets, equal the HMAC-SHA256 of
//     X-Timestamp, a period and the raw body (invalid_signature). It is
//     compared in constant time.
//  4. The body must be a UTF-8 JSON object with a string webhook_type
//     (invalid_payload).
//
// Both headers are checked exactly as given in header, without trimming:
// a value that still has surrounding spaces is malformed. In a net/http
// handler, the server's HTTP parser has already removed surrounding
// whitespace before r.Header exists, so VerifyAlert cannot see or reject
// padding the parser stripped. A malformed signature is rejected before
// the body is hashed or parsed, but VerifyAlert receives the body already
// read: cap it yourself before calling (for example with
// http.MaxBytesReader, as the example does).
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
	ts := rawHeaderValue(header, headerTimestamp)
	if !isAlertTimestamp(ts) {
		return nil, verificationError(didit.WebhookReasonMissingTimestamp, "X-Timestamp is missing or not unix seconds")
	}
	// Leading zeros do not change the value; the HMAC still covers ts as sent.
	normalized, _ := decimalText(ts)
	if !withinTolerance(normalized, cfg.now(), cfg.tolerance) {
		return nil, verificationError(didit.WebhookReasonTimestampOutOfTolerance,
			"timestamp is more than "+cfg.tolerance.String()+" away from the current time")
	}
	sig := rawHeaderValue(header, headerSignatureV2)
	if sig == "" {
		return nil, verificationError(didit.WebhookReasonMissingSignature, "no X-Signature-V2 header")
	}
	// A malformed value cannot match: reject it before touching the body.
	digest, ok := decodeLowerHex64(sig)
	if !ok {
		return nil, verificationError(didit.WebhookReasonInvalidSignature, "X-Signature-V2 is not 64 lowercase hex characters")
	}
	matchesAlert := func(secret string) bool {
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(ts))
		mac.Write([]byte{'.'})
		mac.Write(payload)
		return hmac.Equal(mac.Sum(nil), digest[:])
	}
	matched := matchesAlert(cfg.primary)
	for _, secret := range cfg.extra {
		if matchesAlert(secret) {
			matched = true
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
	if _, ok := body["webhook_type"].(string); !ok {
		return nil, invalidPayload("body has no string webhook_type")
	}
	return newAlert(body, bytes.Clone(payload)), nil
}

// isAlertTimestamp reports whether s is unix seconds as Didit writes them in
// X-Timestamp: decimal digits only, with no sign and no padding. Length is
// not bounded here: withinTolerance compares the numeric value, and rejects
// one with more digits than any in-tolerance time without parsing it.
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

// rawHeaderValue returns the first value of the named header exactly as
// received, without trimming, matching the name case-insensitively. A
// padded alert header is malformed, not something to repair.
func rawHeaderValue(h http.Header, name string) string {
	if vs, ok := h[http.CanonicalHeaderKey(name)]; ok && len(vs) > 0 {
		return vs[0]
	}
	for k, vs := range h {
		if len(vs) > 0 && strings.EqualFold(k, name) {
			return vs[0]
		}
	}
	return ""
}
