package webhook_test

import (
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"testing/quick"
	"time"

	didit "github.com/didit-protocol/sdk-go"
	"github.com/didit-protocol/sdk-go/webhook"
)

func BenchmarkVerify(b *testing.B) {
	body := []byte(`{"timestamp":1760702400,"value":"sample","webhook_type":"future"}`)
	for _, header := range []string{"X-Signature", "X-Signature-V2"} {
		h := http.Header{}
		h.Set(header, hmacHex(testSecret, body))
		b.Run(header, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				if _, err := webhook.Verify(body, h, testSecret, testNow); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func FuzzSignedEnvelope(f *testing.F) {
	f.Add([]byte{0, 255}, "日本語")
	f.Fuzz(func(t *testing.T, binary []byte, s string) {
		body, h := signedBody(t, with(envelope("future"), "binary", binary, "text", s), testSecret)
		for _, name := range []string{"X-Signature", "X-Signature-V2"} {
			only := http.Header{}
			only.Set(name, h.Get(name))
			ev, err := webhook.Verify(body, only, testSecret, testNow)
			if err != nil || !ev.Authenticated() {
				t.Fatalf("%s: %v", name, err)
			}
			// Secret rotation via -Previous header + WithSecrets.
			prev := http.Header{}
			prev.Set(name+"-Previous", h.Get(name))
			ev, err = webhook.Verify(body, prev, otherTestSecret, webhook.WithSecrets(testSecret), testNow)
			if err != nil || !ev.Authenticated() {
				t.Fatalf("%s-Previous: %v", name, err)
			}
		}
		// VerifyParsed round-trip via X-Signature-V2.
		v2Only := http.Header{}
		v2Only.Set("X-Signature-V2", h.Get("X-Signature-V2"))
		ev, err := webhook.VerifyParsed(decodeUseNumber(t, body), v2Only, testSecret, testNow)
		if err != nil || !ev.Authenticated() {
			t.Fatalf("VerifyParsed: %v", err)
		}
	})
}

func TestAllSignaturesSingleBitChanges(t *testing.T) {
	mutate := func(data []byte, check func([]byte)) {
		for i := range data {
			for bit := byte(1); bit != 0; bit <<= 1 {
				data[i] ^= bit
				check(data)
				data[i] ^= bit
			}
		}
	}

	// 1. Raw X-Signature: every single bit of payload, secret, and signature digest.
	t.Run("X-Signature", func(t *testing.T) {
		body, h := signedBody(t, sessionPayload(), testSecret)
		h.Del("X-Signature-V2")
		reject := func(payload []byte, secret string) {
			t.Helper()
			if _, err := webhook.Verify(payload, h, secret, testNow); err == nil {
				t.Fatal("accepted changed input")
			}
		}
		mutate(body, func(v []byte) { reject(v, testSecret) })
		mutate([]byte(testSecret), func(v []byte) { reject(body, string(v)) })
		sig, _ := hex.DecodeString(h.Get("X-Signature"))
		mutate(sig, func(v []byte) { h.Set("X-Signature", hex.EncodeToString(v)); reject(body, testSecret) })
	})

	// 2. Canonical X-Signature-V2: every single bit of canonical payload, secret, and digest.
	t.Run("X-Signature-V2", func(t *testing.T) {
		body, h := signedBody(t, sessionPayload(), testSecret)
		h.Del("X-Signature")
		canon, err := webhook.Canonicalize(body)
		if err != nil {
			t.Fatal(err)
		}
		reject := func(payload []byte, secret string) {
			t.Helper()
			if _, err := webhook.Verify(payload, h, secret, testNow); err == nil {
				t.Fatal("accepted changed input")
			}
		}
		mutate(canon, func(v []byte) { reject(v, testSecret) })
		mutate([]byte(testSecret), func(v []byte) { reject(canon, string(v)) })
		sig, _ := hex.DecodeString(h.Get("X-Signature-V2"))
		mutate(sig, func(v []byte) { h.Set("X-Signature-V2", hex.EncodeToString(v)); reject(canon, testSecret) })
	})

	// 3. Deprecated X-Signature-Simple (with WithAllowSimple): every single bit of secret and digest.
	t.Run("X-Signature-Simple", func(t *testing.T) {
		body, _ := signedBody(t, sessionPayload(), testSecret)
		simpleMsg := []byte("1760702400:11111111-2222-3333-4444-555555555555:Approved:status.updated")
		h := http.Header{}
		h.Set("X-Signature-Simple", hmacHex(testSecret, simpleMsg))
		ev, err := webhook.Verify(body, h, testSecret, testNow, webhook.WithAllowSimple())
		if err != nil || ev.Authenticated() {
			t.Fatalf("expected unauthenticated simple event, got %v, %v", ev, err)
		}
		reject := func(secret string) {
			t.Helper()
			if _, err := webhook.Verify(body, h, secret, testNow, webhook.WithAllowSimple()); err == nil {
				t.Fatal("accepted changed simple input")
			}
		}
		mutate([]byte(testSecret), func(v []byte) { reject(string(v)) })
		sig, _ := hex.DecodeString(h.Get("X-Signature-Simple"))
		mutate(sig, func(v []byte) { h.Set("X-Signature-Simple", hex.EncodeToString(v)); reject(testSecret) })
	})
}

func TestReplayWindowEdges(t *testing.T) {
	check := func(timestamp int32, seconds uint16) bool {
		body, h := signedBody(t, with(sessionPayload(), "timestamp", timestamp), testSecret)
		window := time.Duration(seconds) * time.Second
		for _, sign := range []time.Duration{-1, 1} {
			for _, outside := range []time.Duration{0, time.Nanosecond, time.Second} {
				now := time.Unix(int64(timestamp), 0).Add(sign * (window + outside))
				_, err := webhook.Verify(body, h, testSecret, webhook.WithClock(func() time.Time { return now }), webhook.WithTolerance(window))
				if outside == 0 && err != nil {
					return false
				}
				if outside > 0 {
					wantReason(t, err, didit.WebhookReasonTimestampOutOfTolerance)
				}
			}
		}
		return true
	}
	if err := quick.Check(check, nil); err != nil {
		t.Fatal(err)
	}

	// Negative tolerance must always fail with ConfigurationError.
	body, h := signedBody(t, sessionPayload(), testSecret)
	checkNeg := func(n uint32) bool {
		tol := -time.Duration(n) - 1
		_, err := webhook.Verify(body, h, testSecret, testNow, webhook.WithTolerance(tol))
		var cerr *didit.ConfigurationError
		return errors.As(err, &cerr)
	}
	if err := quick.Check(checkNeg, nil); err != nil {
		t.Fatal(err)
	}
}

func TestPresentBlankAndMalformedTimestampHeaders(t *testing.T) {
	body, h := signedBody(t, sessionPayload(), testSecret)
	h.Del("X-Timestamp")
	mustVerify(t, body, h, testSecret, testNow)
	for _, value := range []string{"", " \t ", "abc", "1760702400.0", "1760702400e0", "+-1", "-", "+", "1760702400 1"} {
		hdr := h.Clone()
		hdr["x-timestamp"] = []string{value}
		_, err := webhook.Verify(body, hdr, testSecret, testNow)
		wantReason(t, err, didit.WebhookReasonTimestampMismatch)
	}
	checkMalformed := func(s string) bool {
		trimmed := strings.TrimSpace(s)
		// Skip strings that represent the exact matching integer timestamp.
		if n, err := strconv.ParseInt(trimmed, 10, 64); err == nil && n == testTimestamp {
			return true
		}
		hdr := h.Clone()
		hdr.Set("X-Timestamp", s)
		_, err := webhook.Verify(body, hdr, testSecret, testNow)
		var werr *didit.WebhookVerificationError
		return errors.As(err, &werr) && werr.Reason == didit.WebhookReasonTimestampMismatch
	}
	if err := quick.Check(checkMalformed, nil); err != nil {
		t.Fatal(err)
	}
}
