package expenses

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestPaymentJSONFields(t *testing.T) {
	paymentType := reflect.TypeOf(Payment{})
	got := make([]string, 0, paymentType.NumField())
	for i := 0; i < paymentType.NumField(); i++ {
		name := strings.Split(paymentType.Field(i).Tag.Get("json"), ",")[0]
		if name == "" || name == "-" {
			continue
		}
		got = append(got, name)
	}
	want := []string{"id", "expense_id", "site_id", "entered_amount", "amount_minor_units", "paid_at", "recorded_at", "method", "reference", "note", "recorded_by_subject", "recorded_by_name", "voided_at", "voided_by_subject", "void_reason", "valuations", "allowed_actions"}
	if len(got) != len(want) {
		t.Fatalf("Payment exposes %d JSON fields %v, want %d %v", len(got), got, len(want), want)
	}
	for i, name := range want {
		if got[i] != name {
			t.Fatalf("Payment JSON field %d = %q, want %q (full set %v)", i, got[i], name, got)
		}
	}
}

func TestDeriveExpense(t *testing.T) {
	t.Run("fromMinorUnits trims to toman", func(t *testing.T) {
		cases := map[string]string{"2000": "200", "1255": "125.5", "0": "0"}
		for minor, want := range cases {
			got, err := fromMinorUnits(minor)
			if err != nil {
				t.Fatalf("fromMinorUnits(%q) error: %v", minor, err)
			}
			if got != want {
				t.Fatalf("fromMinorUnits(%q) = %q, want %q", minor, got, want)
			}
		}
		for _, invalid := range []string{"", "1.5", "abc"} {
			if _, err := fromMinorUnits(invalid); err == nil {
				t.Fatalf("fromMinorUnits(%q) accepted an invalid amount", invalid)
			}
		}
	})

	t.Run("partial payment", func(t *testing.T) {
		item := Expense{AmountMinorUnits: "100000000", PaidMinorUnits: "20000000"}
		deriveExpense(&item, time.Date(2026, 10, 29, 12, 0, 0, 0, time.UTC))
		if item.Status != "partial" {
			t.Fatalf("status = %q, want partial", item.Status)
		}
		if item.PaidEnteredAmount != "2000000" || item.PaidMinorUnits != "20000000" {
			t.Fatalf("paid = %q / %q, want 2000000 / 20000000", item.PaidEnteredAmount, item.PaidMinorUnits)
		}
		if item.RemainingEnteredAmount != "8000000" || item.RemainingMinorUnits != "80000000" {
			t.Fatalf("remaining = %q / %q, want 8000000 / 80000000", item.RemainingEnteredAmount, item.RemainingMinorUnits)
		}
		if item.IsOverdue {
			t.Fatal("expense without a due date was reported overdue")
		}
	})

	t.Run("unpaid and paid", func(t *testing.T) {
		unpaid := Expense{AmountMinorUnits: "100000000", PaidMinorUnits: "0"}
		deriveExpense(&unpaid, time.Now())
		if unpaid.Status != "unpaid" || unpaid.PaidEnteredAmount != "0" || unpaid.RemainingEnteredAmount != "10000000" {
			t.Fatalf("unpaid expense = %+v", unpaid)
		}
		settled := Expense{AmountMinorUnits: "100000000", PaidMinorUnits: "100000000"}
		deriveExpense(&settled, time.Now())
		if settled.Status != "paid" || settled.RemainingEnteredAmount != "0" || settled.RemainingMinorUnits != "0" {
			t.Fatalf("settled expense = %+v", settled)
		}
		if settled.AmountMinorUnits != "100000000" {
			t.Fatalf("deriveExpense mutated AmountMinorUnits to %q", settled.AmountMinorUnits)
		}
	})

	t.Run("overdue follows the tehran day boundary", func(t *testing.T) {
		dueOn := "2026-10-29"
		beforeMidnight := Expense{AmountMinorUnits: "100000000", PaidMinorUnits: "20000000", DueOn: &dueOn}
		// 2026-10-29T20:00Z is 2026-10-29 23:30 in Tehran: the due day is not over.
		deriveExpense(&beforeMidnight, time.Date(2026, 10, 29, 20, 0, 0, 0, time.UTC))
		if beforeMidnight.IsOverdue {
			t.Fatal("expense was overdue on its due date in Tehran")
		}
		afterMidnight := Expense{AmountMinorUnits: "100000000", PaidMinorUnits: "20000000", DueOn: &dueOn}
		// 2026-10-29T20:31Z is 2026-10-30 00:01 in Tehran: the due day has passed.
		deriveExpense(&afterMidnight, time.Date(2026, 10, 29, 20, 31, 0, 0, time.UTC))
		if !afterMidnight.IsOverdue {
			t.Fatal("expense was not overdue after its due date passed in Tehran")
		}
		todayNoon := Expense{AmountMinorUnits: "100000000", PaidMinorUnits: "20000000", DueOn: &dueOn}
		// 2026-10-29T08:30Z is 2026-10-29 12:00 in Tehran: due today is not overdue.
		deriveExpense(&todayNoon, time.Date(2026, 10, 29, 8, 30, 0, 0, time.UTC))
		if todayNoon.IsOverdue {
			t.Fatal("expense due today in Tehran was reported overdue")
		}
		settled := Expense{AmountMinorUnits: "100000000", PaidMinorUnits: "100000000", DueOn: &dueOn}
		deriveExpense(&settled, time.Date(2026, 10, 29, 20, 31, 0, 0, time.UTC))
		if settled.IsOverdue {
			t.Fatal("fully paid expense was reported overdue")
		}
	})

	t.Run("large amounts exceeding int64 do not overflow", func(t *testing.T) {
		large := Expense{AmountMinorUnits: "100000000000000000000", PaidMinorUnits: "0"}
		deriveExpense(&large, time.Now())
		if large.Status != "unpaid" {
			t.Fatalf("status = %q, want unpaid", large.Status)
		}
		if large.RemainingMinorUnits != "100000000000000000000" {
			t.Fatalf("remaining = %q, want 100000000000000000000", large.RemainingMinorUnits)
		}
	})
}
