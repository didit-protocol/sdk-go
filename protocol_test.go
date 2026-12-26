package didit_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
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

func TestOverriddenAndJSONEscapedCredentialRedaction(t *testing.T) {
	const overrideToken = "override/tok-secret-99"
	const overrideAPIKey = "override-api-key-88"

	cases := []struct {
		name      string
		status    int
		body      string
		opts      []option.RequestOption
		secret    string
		callAcct  bool
		checkJSON bool
	}{
		{
			name:      "overridden Authorization bearer echoed verbatim in JSON",
			status:    http.StatusUnauthorized,
			body:      `{"detail":"rejected ` + overrideToken + `"}`,
			opts:      []option.RequestOption{option.WithHeader("Authorization", "Bearer "+overrideToken)},
			secret:    overrideToken,
			callAcct:  true,
			checkJSON: true,
		},
		{
			name:      "overridden Authorization bearer echoed with JSON unicode and slash escapes",
			status:    http.StatusUnauthorized,
			body:      `{"detail":"rejected \u006fverride\/tok-secret-99","\u006fverride\/tok-secret-99":"bad","[redacted]":"safe"}`,
			opts:      []option.RequestOption{option.WithHeader("Authorization", "Bearer "+overrideToken)},
			secret:    overrideToken,
			callAcct:  true,
			checkJSON: true,
		},
		{
			name:     "overridden Authorization bearer echoed in plain text",
			status:   http.StatusBadGateway,
			body:     `<html>bad gateway ` + overrideToken + ` and override\/tok-secret-99</html>`,
			opts:     []option.RequestOption{option.WithHeader("Authorization", "Bearer "+overrideToken)},
			secret:   overrideToken,
			callAcct: true,
		},
		{
			name:      "overridden Authorization raw token echoed in duplicate JSON key",
			status:    http.StatusUnauthorized,
			body:      `{"detail":"rejected \u0072aw-secret-77","detail":"other"}`,
			opts:      []option.RequestOption{option.WithHeader("Authorization", "raw-secret-77")},
			secret:    "raw-secret-77",
			callAcct:  true,
			checkJSON: false,
		},
		{
			name:      "overridden X-Api-Key echoed with JSON unicode escape",
			status:    http.StatusForbidden,
			body:      `{"detail":"bad key \u006fverride-api-key-88","nested":["\u006fverride-api-key-88"]}`,
			opts:      []option.RequestOption{option.WithHeader("X-Api-Key", overrideAPIKey)},
			secret:    overrideAPIKey,
			checkJSON: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := newMockClient(t, tc.status, "application/json", tc.body)
			var err error
			if tc.callAcct {
				_, err = c.Account.Organizations.List(context.Background(), didit.AccountOrganizationsListParams{}, tc.opts...)
			} else {
				_, err = c.Billing.RetrieveBalance(context.Background(), tc.opts...)
			}
			assertTypedStatusError(t, tc.status, err)
			var se *didit.APIStatusError
			if !errors.As(err, &se) {
				t.Fatalf("err = %v", err)
			}
			if strings.Contains(err.Error(), tc.secret) {
				t.Fatalf("secret leaked in Error(): %s", err.Error())
			}
			if bytes.Contains(se.RawBody, []byte(tc.secret)) || bytes.Contains(se.RawBody, []byte(`\u006fverride`)) || bytes.Contains(se.RawBody, []byte(`\u0072aw-secret`)) || bytes.Contains(se.RawBody, []byte(`override\/tok`)) {
				t.Fatalf("secret leaked in RawBody: %s", se.RawBody)
			}
			respBody, _ := io.ReadAll(se.Response.Body)
			if bytes.Contains(respBody, []byte(tc.secret)) || bytes.Contains(respBody, []byte(`\u006fverride`)) || bytes.Contains(respBody, []byte(`\u0072aw-secret`)) || bytes.Contains(respBody, []byte(`override\/tok`)) {
				t.Fatalf("secret leaked in Response.Body: %s", respBody)
			}
			if tc.checkJSON {
				m, ok := se.Body.(map[string]any)
				if !ok {
					t.Fatalf("Body = %T (%v), want map[string]any", se.Body, se.Body)
				}
				if detail, _ := m["detail"].(string); !strings.Contains(detail, "[redacted]") || strings.Contains(detail, tc.secret) {
					t.Fatalf("detail = %q", detail)
				}
				if raw, err := json.Marshal(se.Body); err != nil || bytes.Contains(raw, []byte(tc.secret)) {
					t.Fatalf("secret leaked in parsed Body: %s (%v)", raw, err)
				}
				if tc.name == "overridden Authorization bearer echoed with JSON unicode and slash escapes" {
					if m["[redacted]"] != "safe" || m["[redacted]2"] != "bad" {
						t.Fatalf("colliding redacted key handling: %#v", m)
					}
				}
			}
		})
	}

	// UnexpectedResponseError on malformed 2xx body also redacts overridden credentials.
	c, _ := newMockClient(t, http.StatusOK, "application/json", "not json "+overrideToken)
	_, err := c.Account.Organizations.List(context.Background(), didit.AccountOrganizationsListParams{}, option.WithHeader("Authorization", "Bearer "+overrideToken))
	var ue *didit.UnexpectedResponseError
	if !errors.As(err, &ue) || ue.Response == nil {
		t.Fatalf("err = %v, want *UnexpectedResponseError", err)
	}
	respBody, _ := io.ReadAll(ue.Response.Body)
	if bytes.Contains(respBody, []byte(overrideToken)) || !bytes.Contains(respBody, []byte("[redacted]")) {
		t.Fatalf("UnexpectedResponseError body = %s", respBody)
	}
	if got := ue.Response.Request.Header.Get("Authorization"); got != "Bearer [redacted]" {
		t.Fatalf("UnexpectedResponseError Authorization = %q", got)
	}
}

func TestResponseExtraIsolationAndDuplicateFields(t *testing.T) {
	orig := `{"extra":{"k":1},"metadata":{"a":1},"metadata":{"b":2},"request_id":"req-1"}`
	var res didit.DocumentAiAnalyzeResponse
	if err := json.Unmarshal([]byte(orig), &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Metadata) != 1 || res.Metadata["b"] != float64(2) {
		t.Fatalf("duplicate metadata merged: %#v", res.Metadata)
	}
	if _, hasA := res.Metadata["a"]; hasA {
		t.Fatalf("stale metadata key 'a' survived: %#v", res.Metadata)
	}
	extra := res.JSON.ExtraFields()["extra"]
	extra[0] = '['
	_ = append(extra, []byte(`,"request_id":"tampered"}`)...)
	if res.JSON.Raw() != orig {
		t.Fatalf("JSON.Raw() mutated: %s", res.JSON.Raw())
	}
	if raw, ok := res.JSON.Field("request_id"); !ok || string(raw) != `"req-1"` {
		t.Fatalf("JSON.Field(request_id) = %s, %v", raw, ok)
	}
}

func TestResponseFloatAndExactIntegerCoercion(t *testing.T) {
	t.Run("AnalyticsRetrieveResponse conversion_rate", func(t *testing.T) {
		cases := []struct {
			rawVal      string
			want        float64
			wantInvalid bool
		}{
			{rawVal: `"NaN"`, want: 0, wantInvalid: true},
			{rawVal: `"+Inf"`, want: 0, wantInvalid: true},
			{rawVal: `"-Inf"`, want: 0, wantInvalid: true},
			{rawVal: `"42.5"`, want: 42.5, wantInvalid: false},
		}
		for _, tc := range cases {
			payload := `{"conversion_rate":` + tc.rawVal + `}`
			var res didit.AnalyticsRetrieveResponse
			if err := json.Unmarshal([]byte(payload), &res); err != nil {
				t.Fatalf("Unmarshal(%s) err = %v", payload, err)
			}
			if math.IsNaN(res.ConversionRate) || math.IsInf(res.ConversionRate, 0) || res.ConversionRate != tc.want {
				t.Fatalf("%s: ConversionRate = %v, want %v", payload, res.ConversionRate, tc.want)
			}
			if res.JSON.Invalid("conversion_rate") != tc.wantInvalid {
				t.Fatalf("%s: Invalid = %v, want %v", payload, res.JSON.Invalid("conversion_rate"), tc.wantInvalid)
			}
			if !res.JSON.Present("conversion_rate") {
				t.Fatalf("%s: expected Present(conversion_rate) == true", payload)
			}
			if raw, ok := res.JSON.Field("conversion_rate"); !ok || string(raw) != tc.rawVal {
				t.Fatalf("%s: Field(conversion_rate) = %s, %v; want %s", payload, raw, ok, tc.rawVal)
			}
			if res.JSON.Raw() != payload {
				t.Fatalf("%s: Raw() = %s", payload, res.JSON.Raw())
			}
		}
	})

	t.Run("Page count exact integer coercion", func(t *testing.T) {
		cases := []struct {
			rawVal      string
			want        int64
			wantInvalid bool
		}{
			{rawVal: `9007199254740993.0`, want: 9007199254740993, wantInvalid: false},
			{rawVal: `"9007199254740993.0"`, want: 9007199254740993, wantInvalid: false},
			{rawVal: `9.007199254740993e15`, want: 9007199254740993, wantInvalid: false},
			{rawVal: `9007199254740992.5`, want: 0, wantInvalid: true},
			{rawVal: `9223372036854775807.0`, want: math.MaxInt64, wantInvalid: false},
			{rawVal: `-9223372036854775808.0`, want: math.MinInt64, wantInvalid: false},
			{rawVal: `9223372036854775808.0`, want: 0, wantInvalid: true},
			{rawVal: `1e1000000000`, want: 0, wantInvalid: true},
		}
		for _, tc := range cases {
			payload := `{"count":` + tc.rawVal + `}`
			var page didit.Page[int]
			if err := json.Unmarshal([]byte(payload), &page); err != nil {
				t.Fatalf("Unmarshal(%s) err = %v", payload, err)
			}
			if page.Count != tc.want {
				t.Fatalf("%s: Count = %d, want %d", payload, page.Count, tc.want)
			}
			if page.JSON.Invalid("count") != tc.wantInvalid {
				t.Fatalf("%s: Invalid = %v, want %v", payload, page.JSON.Invalid("count"), tc.wantInvalid)
			}
			if raw, ok := page.JSON.Field("count"); !ok || string(raw) != tc.rawVal {
				t.Fatalf("%s: Field(count) = %s, %v; want %s", payload, raw, ok, tc.rawVal)
			}
			if page.JSON.Raw() != payload {
				t.Fatalf("%s: Raw() = %s", payload, page.JSON.Raw())
			}
		}
	})
}

func TestInterfaceRequestFieldOmitsZeroOpt(t *testing.T) {
	p := didit.CaseRoutingConditionParam{
		Field:    didit.CaseRoutingConditionFieldSource,
		Operator: didit.CaseRoutingConditionOperatorEquals,
		Value:    didit.Opt[string]{},
	}
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != `{"field":"source","operator":"equals"}` {
		t.Fatalf("CaseRoutingConditionParam with zero Opt: got %s", b)
	}
}

func FuzzErrorResponse(f *testing.F) {
	f.Add([]byte(`{"detail":"`), uint8(1), uint8(0))
	f.Add([]byte(`<html>502`), uint8(102), uint8(0))
	f.Add([]byte(`bad key `), uint8(1), uint8(1))
	f.Add([]byte(`escaped `), uint8(22), uint8(2))
	f.Fuzz(func(t *testing.T, raw []byte, offset uint8, mode uint8) {
		status := 400 + int(offset)%200
		var body string
		switch mode % 3 {
		case 0:
			// Malformed / plain-text body echoing the API key.
			body = string(raw) + testAPIKey
		case 1:
			// Valid JSON error object echoing the API key in detail, key and nested value.
			encoded, err := json.Marshal(map[string]any{
				"detail": string(raw) + testAPIKey,
				"nested": map[string]any{testAPIKey: []any{testAPIKey}},
			})
			if err != nil {
				return
			}
			body = string(encoded)
		case 2:
			// Valid JSON error object with JSON-escaped characters in the echoed key.
			prefix, err := json.Marshal(string(raw))
			if err != nil {
				return
			}
			escapedKey := `\u0074` + testAPIKey[1:]
			body = `{"detail":` + string(prefix[:len(prefix)-1]) + escapedKey + `"}`
		}
		c, _ := newMockClient(t, status, "application/json", body)
		_, err := c.Billing.RetrieveBalance(context.Background())
		assertTypedStatusError(t, status, err)
		var e *didit.APIStatusError
		_ = errors.As(err, &e)
		if strings.Contains(err.Error(), testAPIKey) || bytes.Contains(e.RawBody, []byte(testAPIKey)) {
			t.Fatalf("API key leaked for status %d (mode %d): %v", status, mode%3, err)
		}
		if e.Response != nil {
			if e.Response.Request != nil && strings.Contains(e.Response.Request.Header.Get("X-Api-Key"), testAPIKey) {
				t.Fatalf("API key leaked in error request header for status %d", status)
			}
			if respBody, err := io.ReadAll(e.Response.Body); err == nil && bytes.Contains(respBody, []byte(testAPIKey)) {
				t.Fatalf("API key leaked in error response body for status %d", status)
			}
		}
		if mode%3 != 0 {
			if _, ok := e.Body.(map[string]any); !ok {
				t.Fatalf("mode %d: expected parsed JSON object Body, got %T (%s)", mode%3, e.Body, e.RawBody)
			}
			if bodyJSON, err := json.Marshal(e.Body); err == nil && bytes.Contains(bodyJSON, []byte(testAPIKey)) {
				t.Fatalf("API key leaked in parsed Body for status %d", status)
			}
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
