package didit_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	didit "github.com/didit-protocol/sdk-go"
	"github.com/didit-protocol/sdk-go/option"
)

// Repeat the final canned response to observe the configured attempt ceiling.
func TestRetryStatusMatrix(t *testing.T) {
	methods := []string{"GET", "DELETE", "POST", "PATCH", "keyed POST", "keyed PATCH"}
	for status := 400; status <= 599; status++ {
		for _, method := range methods {
			client, m := newMockClientWith(t, []response{{status: status, header: retryAfterZero, body: `{"code":"idempotency_key_in_progress"}`}}, option.WithMaxRetries(2))
			var err error
			switch method {
			case "GET":
				_, err = client.Billing.RetrieveBalance(context.Background())
			case "DELETE":
				err = client.Webhooks.Destinations.Delete(context.Background(), "dest-1")
			case "POST":
				_, err = client.Sessions.Create(context.Background(), didit.SessionsCreateParams{})
			case "PATCH":
				_, err = client.Webhooks.UpdateConfig(context.Background(), didit.WebhooksUpdateConfigParams{})
			case "keyed POST":
				_, err = client.Sessions.Create(context.Background(), didit.SessionsCreateParams{}, option.WithIdempotencyKey("test"))
			case "keyed PATCH":
				_, err = client.Webhooks.UpdateConfig(context.Background(), didit.WebhooksUpdateConfigParams{}, option.WithIdempotencyKey("test"))
			}
			var e *didit.APIStatusError
			if !errors.As(err, &e) || e.StatusCode != status {
				t.Fatalf("%s %d: %v", method, status, err)
			}
			isNonIdempotent := method == "POST" || method == "PATCH"
			isKeyed := method == "keyed POST" || method == "keyed PATCH"
			attempts := 1
			if status == 429 || (!isNonIdempotent && (status == 408 || status >= 500)) || (isKeyed && status == 409) {
				attempts = 3
			}
			if n := len(m.all()); n != attempts {
				t.Fatalf("%s %d: got %d attempts, want %d", method, status, n, attempts)
			}
		}
	}

	// A 409 with any code other than idempotency_key_in_progress (e.g.
	// idempotency_key_reused) must never be retried, even with an Idempotency-Key.
	for _, body := range []string{`{"code":"idempotency_key_reused"}`, `{"code":"conflict"}`, `{}`} {
		client, m := newMockClientWith(t, []response{{status: http.StatusConflict, header: retryAfterZero, body: body}}, option.WithMaxRetries(2))
		_, err := client.Sessions.Create(context.Background(), didit.SessionsCreateParams{}, option.WithIdempotencyKey("test"))
		var ce *didit.ConflictError
		if !errors.As(err, &ce) {
			t.Fatalf("body %s: got %T, want *ConflictError", body, err)
		}
		if n := len(m.all()); n != 1 {
			t.Fatalf("body %s: retried non-in-progress 409 (%d attempts)", body, n)
		}
	}

	// Bounded attempt count holds across arbitrary maxRetries.
	for maxRetries := 0; maxRetries <= 4; maxRetries++ {
		client, m := newMockClientWith(t, []response{{status: http.StatusServiceUnavailable, header: retryAfterZero}}, option.WithMaxRetries(maxRetries))
		_, _ = client.Billing.RetrieveBalance(context.Background())
		if n := len(m.all()); n != 1+maxRetries {
			t.Fatalf("maxRetries=%d: got %d attempts, want %d", maxRetries, n, 1+maxRetries)
		}
	}
}

func assertTypedStatusError(t *testing.T, status int, err error) {
	t.Helper()
	var base didit.Error
	if !errors.As(err, &base) {
		t.Fatalf("status %d: does not implement didit.Error", status)
	}
	var se *didit.APIStatusError
	if !errors.As(err, &se) || se.StatusCode != status {
		t.Fatalf("status %d: missing *APIStatusError (%v)", status, err)
	}
	switch {
	case status == http.StatusBadRequest:
		var e *didit.BadRequestError
		if !errors.As(err, &e) {
			t.Fatalf("status 400: got %T", err)
		}
	case status == http.StatusUnauthorized:
		var e *didit.AuthenticationError
		if !errors.As(err, &e) {
			t.Fatalf("status 401: got %T", err)
		}
	case status == http.StatusForbidden:
		var e *didit.PermissionDeniedError
		if !errors.As(err, &e) {
			t.Fatalf("status 403: got %T", err)
		}
	case status == http.StatusNotFound:
		var e *didit.NotFoundError
		if !errors.As(err, &e) {
			t.Fatalf("status 404: got %T", err)
		}
	case status == http.StatusConflict:
		var e *didit.ConflictError
		if !errors.As(err, &e) {
			t.Fatalf("status 409: got %T", err)
		}
	case status == http.StatusUnprocessableEntity:
		var e *didit.UnprocessableEntityError
		if !errors.As(err, &e) {
			t.Fatalf("status 422: got %T", err)
		}
	case status == http.StatusTooManyRequests:
		var e *didit.RateLimitError
		if !errors.As(err, &e) {
			t.Fatalf("status 429: got %T", err)
		}
	case status >= 500 && status <= 599:
		var e *didit.InternalServerError
		if !errors.As(err, &e) {
			t.Fatalf("status %d: got %T", status, err)
		}
	}
}

func TestAccountTokenRedactedOnErrors(t *testing.T) {
	c, _ := newMockClient(t, http.StatusUnauthorized, "application/json", `{"detail":"bad token `+testAccountToken+`"}`)
	_, err := c.Account.Organizations.List(context.Background(), didit.AccountOrganizationsListParams{})
	assertTypedStatusError(t, http.StatusUnauthorized, err)
	var se *didit.APIStatusError
	if !errors.As(err, &se) {
		t.Fatalf("err = %v", err)
	}
	if strings.Contains(err.Error(), testAccountToken) || bytes.Contains(se.RawBody, []byte(testAccountToken)) {
		t.Fatalf("account token leaked into error: %v", err)
	}
	if got := se.Response.Request.Header.Get("Authorization"); got != "Bearer [redacted]" {
		t.Fatalf("Authorization header = %q, want Bearer [redacted]", got)
	}
	respBody, _ := io.ReadAll(se.Response.Body)
	if bytes.Contains(respBody, []byte(testAccountToken)) {
		t.Fatalf("account token leaked into response copy body: %s", respBody)
	}
}

func FuzzErrorResponse(f *testing.F) {
	f.Add([]byte(`{"detail":"`), uint8(1))
	f.Add([]byte(`<html>502`), uint8(102))
	f.Fuzz(func(t *testing.T, prefix []byte, offset uint8) {
		status := 400 + int(offset)%200
		body := string(prefix) + testAPIKey
		c, _ := newMockClient(t, status, "application/json", body)
		_, err := c.Billing.RetrieveBalance(context.Background())
		assertTypedStatusError(t, status, err)
		var e *didit.APIStatusError
		_ = errors.As(err, &e)
		if strings.Contains(err.Error(), testAPIKey) || bytes.Contains(e.RawBody, []byte(testAPIKey)) {
			t.Fatalf("API key leaked for status %d", status)
		}
		if e.Response != nil && e.Response.Request != nil && strings.Contains(e.Response.Request.Header.Get("X-Api-Key"), testAPIKey) {
			t.Fatalf("API key leaked in error request header for status %d", status)
		}
	})
}

func FuzzUnknownResponseField(f *testing.F) {
	f.Add("nested", []byte(`[{"key": null},42]`))
	f.Fuzz(func(t *testing.T, suffix string, value []byte) {
		if !json.Valid(value) {
			return
		}
		key := "future_" + strings.ToValidUTF8(suffix, "�")
		data, err := json.Marshal(map[string]json.RawMessage{"balance": json.RawMessage(`"1.00"`), key: value})
		if err != nil {
			t.Fatal(err)
		}
		var res didit.BillingRetrieveBalanceResponse
		if err := json.Unmarshal(data, &res); err != nil {
			t.Fatal(err)
		}
		var wire map[string]json.RawMessage
		if err := json.Unmarshal(data, &wire); err != nil {
			t.Fatal(err)
		}
		if res.Balance != "1.00" || !bytes.Equal(res.JSON.ExtraFields()[key], wire[key]) {
			t.Fatal("unknown field lost or changed")
		}
	})
}
