package receipts

import (
	"context"
	"testing"
)

type fakeIdentity struct {
	names map[string]string
	asked []string
}

func (f *fakeIdentity) DisplayNames(_ context.Context, subjects []string) (map[string]string, error) {
	f.asked = append(f.asked, subjects...)
	result := make(map[string]string, len(subjects))
	for _, subject := range subjects {
		if name, ok := f.names[subject]; ok {
			result[subject] = name
		}
	}
	return result, nil
}

// TestIdentityNamesComeThroughThePort proves receipts apply display names from
// the port and never need a database for that step.
func TestIdentityNamesComeThroughThePort(t *testing.T) {
	fake := &fakeIdentity{names: map[string]string{"uploader": "Uploader Name", "payer": "Payer Name"}}
	store := &PostgresStore{identity: fake}
	ctx := context.Background()

	items := []Receipt{{UploaderSubject: "uploader"}, {UploaderSubject: "unknown"}}
	if err := store.applyReceiptNames(ctx, items); err != nil {
		t.Fatal(err)
	}
	if items[0].UploaderName != "Uploader Name" || items[1].UploaderName != "" {
		t.Fatalf("receipt names = %q / %q", items[0].UploaderName, items[1].UploaderName)
	}

	payments := []Payment{{RecordedBySubject: "payer"}}
	if err := store.applyPaymentNames(ctx, payments); err != nil {
		t.Fatal(err)
	}
	if payments[0].RecordedByName != "Payer Name" {
		t.Fatalf("payment name = %q", payments[0].RecordedByName)
	}
}

func TestIdentityPortAbsentKeepsEmptyNames(t *testing.T) {
	store := &PostgresStore{}
	items := []Receipt{{UploaderSubject: "uploader"}}
	if err := store.applyReceiptNames(context.Background(), items); err != nil {
		t.Fatal(err)
	}
	if items[0].UploaderName != "" {
		t.Fatalf("name without a port = %q, want empty", items[0].UploaderName)
	}
}
