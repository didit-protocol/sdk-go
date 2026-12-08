package didit

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/didit-protocol/sdk-go/option"
)

var benchClient *http.Client

func BenchmarkPinnedDefault(b *testing.B) {
	for i := 0; i < b.N; i++ {
		benchClient = pinnedClient(nil)
	}
}

func BenchmarkEncodeParams(b *testing.B) {
	p := BillingTopUpParams{AmountInDollars: 100}
	for i := 0; i < b.N; i++ {
		if _, err := p.MarshalJSON(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDecodeBalance(b *testing.B) {
	data := []byte(`{"balance":"100","auto_refill_enabled":false,"future":{"x":1}}`)
	for i := 0; i < b.N; i++ {
		var v BillingRetrieveBalanceResponse
		if err := json.Unmarshal(data, &v); err != nil {
			b.Fatal(err)
		}
	}
}

type benchTransport struct {
	body []byte
}

func (t benchTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(t.body)),
		Request:    req,
	}, nil
}

func BenchmarkClientRequest(b *testing.B) {
	client := NewClient(
		option.WithAPIKey("test-key"),
		option.WithBaseURL("https://verification.test"),
		option.WithHTTPClient(&http.Client{Transport: benchTransport{body: []byte(`{"balance":"100","auto_refill_enabled":false}`)}}),
	)
	ctx := context.Background()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := client.Billing.RetrieveBalance(ctx); err != nil {
			b.Fatal(err)
		}
	}
}
