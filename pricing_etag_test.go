package didit_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/didit-protocol/sdk-go"
)

// TestPricingIDVerificationMethodsNotModified pins what the README promises:
// the ETag goes out as If-None-Match, and a 304 comes back as an
// *APIStatusError with no price list.
func TestPricingIDVerificationMethodsNotModified(t *testing.T) {
	client, mock := newMockClient(t, http.StatusNotModified, "", "")
	params := didit.PricingIDVerificationMethodsParams{IfNoneMatch: didit.String(`"etag-1"`)}
	res, err := client.Pricing.IDVerificationMethods(context.Background(), params)
	var apiErr *didit.APIStatusError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotModified {
		t.Fatalf("want an *APIStatusError with status 304, got %v", err)
	}
	if res != nil {
		t.Fatalf("want nil prices on a 304, got %+v", res)
	}
	mock.single(t).expectHeader(t, "If-None-Match", `"etag-1"`)
}
