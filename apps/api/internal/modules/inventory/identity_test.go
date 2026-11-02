package inventory

import (
	"context"
	"testing"

	"github.com/manovaspace/fryto-ops/apps/api/internal/models"
)

type fakeIdentity struct {
	names    map[string]string
	matching []string
	pattern  string
}

func (f *fakeIdentity) DisplayName(_ context.Context, subject string) (string, error) {
	return f.names[subject], nil
}

func (f *fakeIdentity) DisplayNames(_ context.Context, subjects []string) (map[string]string, error) {
	result := make(map[string]string, len(subjects))
	for _, subject := range subjects {
		if name, ok := f.names[subject]; ok {
			result[subject] = name
		}
	}
	return result, nil
}

func (f *fakeIdentity) SubjectsMatching(_ context.Context, pattern string) ([]string, error) {
	f.pattern = pattern
	return f.matching, nil
}

// TestMovementSearchUsesTheIdentityPort proves search by display name binds the
// subjects the identity port returns, without a join against identity tables.
func TestMovementSearchUsesTheIdentityPort(t *testing.T) {
	fake := &fakeIdentity{matching: []string{"subject-a", "subject-b"}}
	store := &PostgresStore{identity: fake}
	args, err := store.movementFilterArgs(context.Background(), MovementFilters{Q: "ali"})
	if err != nil {
		t.Fatal(err)
	}
	if fake.pattern != "%ali%" {
		t.Fatalf("identity search pattern = %q, want %%ali%%", fake.pattern)
	}
	subjects, ok := args[10].([]string)
	if !ok || len(subjects) != 2 || subjects[0] != "subject-a" || subjects[1] != "subject-b" {
		t.Fatalf("bound subjects = %#v", args[10])
	}
}

func TestMovementNamesPreferTheIdentityPort(t *testing.T) {
	fake := &fakeIdentity{names: map[string]string{"ledger-subject": "Renamed Operator"}}
	store := &PostgresStore{identity: fake}
	list := []MovementOperation{
		{StockMovement: models.StockMovement{OperatorID: "ledger-subject", OperatorName: "Stored Name"}},
		{StockMovement: models.StockMovement{OperatorID: "other-subject", OperatorName: "Stored Other"}},
	}
	if err := store.applyMovementNames(context.Background(), list); err != nil {
		t.Fatal(err)
	}
	if list[0].OperatorName != "Renamed Operator" || list[1].OperatorName != "Stored Other" {
		t.Fatalf("operator names = %q / %q", list[0].OperatorName, list[1].OperatorName)
	}
}
