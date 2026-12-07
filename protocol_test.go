package didit_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	didit "github.com/didit-protocol/sdk-go"
	"github.com/didit-protocol/sdk-go/option"
)

// Repeat the final canned response to observe the configured attempt ceiling.
func TestRetryStatusMatrix(t *testing.T) {
	for status := 400; status <= 599; status++ {
		for _, method := range []string{"GET", "POST", "keyed POST"} {
			client, m := newMockClientWith(t, []response{{status: status, header: retryAfterZero, body: `{"code":"idempotency_key_in_progress"}`}}, option.WithMaxRetries(2))
			var err error
			switch method {
			case "GET":
				_, err = client.Billing.RetrieveBalance(context.Background())
			case "POST":
				_, err = client.Sessions.Create(context.Background(), didit.SessionsCreateParams{})
			case "keyed POST":
				_, err = client.Sessions.Create(context.Background(), didit.SessionsCreateParams{}, option.WithIdempotencyKey("test"))
			}
			var e *didit.APIStatusError
			if !errors.As(err, &e) || e.StatusCode != status {
				t.Fatalf("%s %d: %v", method, status, err)
			}
			attempts := 1
			if status == 429 || (method != "POST" && (status == 408 || status >= 500)) || (method == "keyed POST" && status == 409) {
				attempts = 3
			}
			if n := len(m.all()); n != attempts {
				t.Fatalf("%s %d: got %d attempts, want %d", method, status, n, attempts)
			}
		}
	}
}

func FuzzErrorResponse(f *testing.F) {
	f.Add([]byte(`{"detail":"`), uint8(1))
	f.Fuzz(func(t *testing.T, prefix []byte, offset uint8) {
		status := 400 + int(offset)%200
		body := string(prefix) + testAPIKey
		c, _ := newMockClient(t, status, "application/json", body)
		_, err := c.Billing.RetrieveBalance(context.Background())
		var e *didit.APIStatusError
		if !errors.As(err, &e) || e.StatusCode != status || strings.Contains(err.Error(), testAPIKey) || bytes.Contains(e.RawBody, []byte(testAPIKey)) {
			t.Fatalf("unsafe or untyped error for status %d", status)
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
