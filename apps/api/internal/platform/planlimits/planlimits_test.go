package planlimits_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/platform/planlimits"
)

func limitOf(value int64) *int64 { return &value }

func TestDecideAdmitsAnUnlimitedMeter(t *testing.T) {
	for _, usage := range []int64{0, 1, 1 << 40} {
		if err := planlimits.Decide(planlimits.MeterActiveItems, nil, usage, 1); err != nil {
			t.Fatalf("unlimited meter used=%d refused: %v", usage, err)
		}
	}
}

func TestDecideAdmitsUnderTheLimit(t *testing.T) {
	if err := planlimits.Decide(planlimits.MeterActiveItems, limitOf(5), 2, 1); err != nil {
		t.Fatalf("used 2 of 5 plus 1 refused: %v", err)
	}
}

func TestDecideAdmitsTheWriteThatReachesTheLimit(t *testing.T) {
	if err := planlimits.Decide(planlimits.MeterActiveItems, limitOf(5), 4, 1); err != nil {
		t.Fatalf("used 4 of 5 plus 1 (the last slot) refused: %v", err)
	}
}

func TestDecideRefusesAWriteThatWouldPassTheLimit(t *testing.T) {
	err := planlimits.Decide(planlimits.MeterActiveItems, limitOf(5), 5, 1)
	var limit *planlimits.LimitError
	if !errors.As(err, &limit) {
		t.Fatalf("used 5 of 5 plus 1 = %v, want a LimitError", err)
	}
	if limit.Meter != planlimits.MeterActiveItems || limit.Limit != 5 || limit.Used != 5 {
		t.Fatalf("LimitError = %+v, want active_items limit 5 used 5", *limit)
	}
}

func TestDecideRefusesWhenUsageAlreadyExceedsALoweredLimit(t *testing.T) {
	err := planlimits.Decide(planlimits.MeterReceiptsPerMonth, limitOf(3), 7, 1)
	var limit *planlimits.LimitError
	if !errors.As(err, &limit) || limit.Used != 7 || limit.Limit != 3 {
		t.Fatalf("used 7 over limit 3 = %v, want a refusal reporting used 7 of 3", err)
	}
}

func TestDecideRefusesEveryWriteAgainstAZeroLimit(t *testing.T) {
	if err := planlimits.Decide(planlimits.MeterSeats, limitOf(0), 0, 1); !errors.Is(err, planlimits.ErrLimitReached) {
		t.Fatalf("zero limit = %v, want ErrLimitReached", err)
	}
}

func TestLimitErrorMatchesTheSentinelAndCarriesTheFields(t *testing.T) {
	err := fmt.Errorf("wrapped: %w", &planlimits.LimitError{Meter: planlimits.MeterStorageBytes, Limit: 10, Used: 9})
	if !errors.Is(err, planlimits.ErrLimitReached) {
		t.Fatalf("wrapped LimitError does not match ErrLimitReached: %v", err)
	}
	var limit *planlimits.LimitError
	if !errors.As(err, &limit) || limit.Meter != planlimits.MeterStorageBytes {
		t.Fatalf("errors.As did not recover the LimitError: %v", err)
	}
}

func TestLimitErrorResponseBodyIsTheDocumentedJSON(t *testing.T) {
	body := (&planlimits.LimitError{Meter: planlimits.MeterActiveItems, Limit: 5, Used: 5}).ResponseBody()
	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"error":"plan_limit_reached","meter":"active_items","limit":5,"used":5}`
	if string(encoded) != want {
		t.Fatalf("body = %s, want %s", encoded, want)
	}
}

func TestMetersListsEveryMeterInResponseOrder(t *testing.T) {
	got := planlimits.Meters()
	want := []planlimits.Meter{planlimits.MeterSeats, planlimits.MeterActiveItems, planlimits.MeterReceiptsPerMonth, planlimits.MeterStorageBytes}
	if len(got) != len(want) {
		t.Fatalf("meters = %v, want %v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("meters = %v, want %v", got, want)
		}
	}
}
