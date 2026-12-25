package didit_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/didit-protocol/sdk-go"
)

// A link created with AllowMultipleInstitutions sends the opt-in, and once
// completed lists the connection of every bank in order.
func TestBankLinkMultipleInstitutions(t *testing.T) {
	const (
		first  = "5e1d2a70-3b94-4c1f-8a6e-d2f07b9c1e35"
		second = "5e1d2a70-3b94-4c1f-8a6e-d2f07b9c1e36"
	)

	client, mock := newMockClient(t, 201, "application/json", `{"id":"link-1","status":"created","connection_id":null,"connection_ids":[],"allow_multiple_institutions":true}`)
	link, err := client.Bank.CreateLink(context.Background(), didit.BankLinkCreateRequest{AllowMultipleInstitutions: didit.Bool(true)})
	if err != nil {
		t.Fatal(err)
	}
	req := mock.single(t)
	req.expect(t, "POST", "/v3/bank/links/")
	req.expectJSON(t, `{"allow_multiple_institutions":true}`)
	if !link.AllowMultipleInstitutions || link.ConnectionID != "" || len(link.ConnectionIDs) != 0 {
		t.Fatalf("created link = %+v", link)
	}

	client, mock = newMockClient(t, 200, "application/json", `{"id":"link-1","status":"completed","connection_id":"`+first+`","connection_ids":["`+first+`","`+second+`"],"allow_multiple_institutions":true}`)
	link, err = client.Bank.GetLink(context.Background(), "link-1")
	if err != nil {
		t.Fatal(err)
	}
	mock.single(t).expect(t, "GET", "/v3/bank/links/link-1/")
	if !link.AllowMultipleInstitutions || link.ConnectionID != first || !reflect.DeepEqual(link.ConnectionIDs, []string{first, second}) {
		t.Fatalf("completed link = %+v", link)
	}
}
