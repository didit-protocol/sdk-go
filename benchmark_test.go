package didit

import (
	"encoding/json"
	"net/http"
	"testing"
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
