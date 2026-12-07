package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"testing/quick"
)

func TestHMACBinaryMessages(t *testing.T) {
	check := func(key, body []byte) bool {
		mac := hmac.New(sha256.New, key)
		mac.Write(body)
		var storage [2][sha256.Size]byte
		sigs := decodeSignatures(storage[:0], hex.EncodeToString(mac.Sum(nil)))
		if !matches(key, body, sigs) {
			return false
		}
		sigs[0][0] ^= 1
		return !matches(key, body, sigs)
	}
	if err := quick.Check(check, nil); err != nil {
		t.Fatal(err)
	}
}
