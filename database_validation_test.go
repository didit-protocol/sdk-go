package didit_test

import (
	"context"
	"testing"

	"github.com/didit-protocol/sdk-go"
)

// not_enabled is a documented validation_type: a response that carries it
// decodes to the public constant, and an unknown value never causes an error.
func TestDatabaseValidationValidationTypeNotEnabled(t *testing.T) {
	for _, tt := range []struct {
		wire string
		want didit.DatabaseValidationValidateResponseDatabaseValidationValidationType
	}{
		{"not_enabled", didit.DatabaseValidationValidateResponseDatabaseValidationValidationTypeNotEnabled},
		{"one_by_one", didit.DatabaseValidationValidateResponseDatabaseValidationValidationTypeOneByOne},
		{"two_by_two", didit.DatabaseValidationValidateResponseDatabaseValidationValidationTypeTwoByTwo},
		{"a_future_value", "a_future_value"},
	} {
		t.Run(tt.wire, func(t *testing.T) {
			client, mock := newMockClient(t, 200, "application/json", `{"request_id":"7f9a1c0e-1f2b-4f6e-9d3a-2b1c0e7f9a1c","database_validation":{"status":"In Review","issuing_state":"MEX","validation_type":"`+tt.wire+`","screened_data":{},"match_type":"no_match","validations":[],"warnings":[]},"vendor_data":null,"metadata":null,"created_at":"2026-06-11T10:30:00.000000+00:00"}`)
			var params didit.DatabaseValidationValidateParams
			mustUnmarshal(t, `{"issuing_state":"MEX","services":["mex_sat_taxpayer_lists","mex_curp"]}`, &params)
			res, err := client.DatabaseValidation.Validate(context.Background(), params)
			if err != nil {
				t.Fatal(err)
			}
			mock.single(t).expect(t, "POST", "/v3/database-validation/")
			if got := res.DatabaseValidation.ValidationType; got != tt.want {
				t.Fatalf("ValidationType = %q, want %q", got, tt.want)
			}
		})
	}
}
