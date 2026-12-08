package webhook_test

import (
	"net/http"
	"testing"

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
