package webhook_test

import (
	"encoding/hex"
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
		}
	})
}

func TestRawSignatureSingleBitChanges(t *testing.T) {
	body, h := signedBody(t, sessionPayload(), testSecret)
	h.Del("X-Signature-V2")
	mutate := func(data []byte, check func([]byte)) {
		for i := range data {
			for bit := byte(1); bit != 0; bit <<= 1 {
				data[i] ^= bit
				check(data)
				data[i] ^= bit
			}
		}
	}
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
}
