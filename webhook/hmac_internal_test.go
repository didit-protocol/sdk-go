package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"math"
	"strconv"
	"testing"
	"testing/quick"
	"time"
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

func TestWithinToleranceMatchesBigInt(t *testing.T) {
	// Exhaustive boundary matrix around int64 extremes and sub-second edges.
	secs := []int64{math.MinInt64, math.MinInt64 + 1, -100, -1, 0, 1, 100, 1760702400, math.MaxInt64 - 1, math.MaxInt64}
	nsVals := []int64{0, 1, 500_000_000, 999_999_999}
	tols := []time.Duration{0, 1, time.Second - 1, time.Second, time.Second + 1, 300 * time.Second, math.MaxInt64}
	for _, ts := range secs {
		tsStr := strconv.FormatInt(ts, 10)
		for _, nowSec := range secs {
			for _, ns := range nsVals {
				now := time.Unix(nowSec, ns)
				for _, tol := range tols {
					got := withinTolerance(tsStr, now, tol)
					want := withinToleranceBig(tsStr, now, tol)
					if got != want {
						t.Fatalf("withinTolerance(%q, %v, %v) = %v, want %v", tsStr, now, tol, got, want)
					}
				}
			}
		}
	}

	// Randomized property check including tight deltas around the tolerance boundary.
	check := func(nowSec int64, delta int16, rawNS uint32, rawTol uint32) bool {
		ns := int64(rawNS % 1_000_000_000)
		now := time.Unix(nowSec, ns)
		// Avoid int64 wrap when adding delta.
		var tsSec int64
		if delta > 0 && nowSec > math.MaxInt64-int64(delta) {
			tsSec = math.MaxInt64
		} else if delta < 0 && nowSec < math.MinInt64-int64(delta) {
			tsSec = math.MinInt64
		} else {
			tsSec = nowSec + int64(delta)
		}
		tsStr := strconv.FormatInt(tsSec, 10)
		tol := time.Duration(rawTol) * time.Millisecond
		return withinTolerance(tsStr, now, tol) == withinToleranceBig(tsStr, now, tol)
	}
	if err := quick.Check(check, &quick.Config{MaxCount: 1000}); err != nil {
		t.Fatal(err)
	}
}

func TestDecodeLowerHex64Property(t *testing.T) {
	checkValid := func(raw [sha256.Size]byte) bool {
		s := hex.EncodeToString(raw[:])
		got, ok := decodeLowerHex64(s)
		return ok && got == raw
	}
	if err := quick.Check(checkValid, nil); err != nil {
		t.Fatal(err)
	}
	checkAny := func(s string) bool {
		got, ok := decodeLowerHex64(s)
		wantOK := len(s) == 2*sha256.Size
		if wantOK {
			for i := 0; i < len(s); i++ {
				c := s[i]
				if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
					wantOK = false
					break
				}
			}
		}
		if ok != wantOK {
			return false
		}
		if !ok {
			return true
		}
		b, err := hex.DecodeString(s)
		return err == nil && [sha256.Size]byte(b) == got
	}
	if err := quick.Check(checkAny, &quick.Config{MaxCount: 500}); err != nil {
		t.Fatal(err)
	}
}
