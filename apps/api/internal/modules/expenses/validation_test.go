package expenses

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestToMinorUnitsConvertsExactTomanValuesToRial(t *testing.T) {
	for input, want := range map[string]string{
		"1":       "10",
		"1250":    "12500",
		"12.3":    "123",
		"0012.30": "123",
	} {
		got, err := toMinorUnits(input)
		if err != nil {
			t.Fatalf("toMinorUnits(%q): %v", input, err)
		}
		if got != want {
			t.Errorf("toMinorUnits(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestToMinorUnitsRejectsInvalidAmounts(t *testing.T) {
	for _, input := range []string{"", "0", "-1", ".5", "1.", "1.01", "1e3", " 1", "10000000000000000"} {
		t.Run(input, func(t *testing.T) {
			if _, err := toMinorUnits(input); err == nil {
				t.Fatalf("toMinorUnits(%q) unexpectedly succeeded", input)
			}
		})
	}
}

func TestQuantityValidationRequiresBoundedPositiveDecimalAndSupportedUnit(t *testing.T) {
	for _, test := range []struct {
		value string
		unit  string
		want  bool
	}{
		{value: "1", unit: "kg", want: true},
		{value: "0.001", unit: "ml", want: true},
		{value: "12345678.123456", unit: "count", want: true},
		{value: "0", unit: "kg"},
		{value: "-1", unit: "kg"},
		{value: ".5", unit: "kg"},
		{value: "1.", unit: "kg"},
		{value: "1e3", unit: "kg"},
		{value: "123456789012345.0", unit: "kg"},
		{value: "1.1234567", unit: "kg"},
		{value: "1", unit: "piece"},
	} {
		if got := validQuantity(test.value, test.unit); got != test.want {
			t.Errorf("validQuantity(%q, %q) = %t, want %t", test.value, test.unit, got, test.want)
		}
	}
}

func TestCleanFilenameRemovesPathsAndControlCharacters(t *testing.T) {
	if got := cleanFilename(`../../\private\expense\u0000.pdf`); got != "u0000.pdf" {
		t.Fatalf("cleanFilename() = %q, want u0000.pdf", got)
	}
	if got := cleanFilename("\x00\n "); got != "expense" {
		t.Fatalf("cleanFilename(empty) = %q, want expense", got)
	}
	long := strings.Repeat("a", 260)
	if got := cleanFilename(long); len([]rune(got)) != 255 {
		t.Fatalf("cleanFilename() returned %d runes, want 255", len([]rune(got)))
	}
}

func TestSpreadsheetSafeNeutralizesFormulaPrefixes(t *testing.T) {
	for _, value := range []string{"=1+1", " +1", "\t-1", "\n@SUM(A1:A2)"} {
		if got := spreadsheetSafe(value); !strings.HasPrefix(got, "'") {
			t.Errorf("spreadsheetSafe(%q) = %q, want apostrophe prefix", value, got)
		}
	}
	if got := spreadsheetSafe("ordinary text"); got != "ordinary text" {
		t.Fatalf("spreadsheetSafe(ordinary text) = %q", got)
	}
}

func TestParseFilterTimeUsesTehranCalendarDays(t *testing.T) {
	from, err := parseFilterTime("2026-10-11", false)
	if err != nil {
		t.Fatal(err)
	}
	to, err := parseFilterTime("2026-10-11", true)
	if err != nil {
		t.Fatal(err)
	}
	if got := from.Format(time.RFC3339); got != "2026-10-11T00:00:00+03:30" {
		t.Fatalf("from = %s, want Tehran midnight", got)
	}
	if !to.Equal(from.AddDate(0, 0, 1)) {
		t.Fatalf("to = %s, want exclusive next Tehran day", to.Format(time.RFC3339))
	}

	instant, err := parseFilterTime("2026-10-10T20:30:00-04:00", false)
	if err != nil {
		t.Fatal(err)
	}
	if got := instant.UTC().Format(time.RFC3339); got != "2026-10-11T00:30:00Z" {
		t.Fatalf("instant = %s, want normalized instant", got)
	}
}

// limitStopStore fails Create at its first metadata write, so a test can tell
// that the text limits accepted the input without a database. Create maps that
// failure to errExpenseMetadata.
type limitStopStore struct {
	Store
}

func (limitStopStore) InsertExpense(context.Context, ExpenseInsert) error {
	return errors.New("stop at insert")
}

func TestExpenseTitleAndNotesLimitsCountCharactersNotBytes(t *testing.T) {
	app := NewExpenseCreationApplication(limitStopStore{}, nil)
	for _, test := range []struct {
		name  string
		input CreateExpenseInput
		want  error
	}{
		{name: "200 Persian letters title accepted", input: CreateExpenseInput{Title: strings.Repeat("ش", 200)}, want: errExpenseMetadata},
		{name: "201 Persian letters title refused", input: CreateExpenseInput{Title: strings.Repeat("ش", 201)}, want: errExpenseTitleTooLong},
		{name: "10000 Persian letters notes accepted", input: CreateExpenseInput{Notes: strings.Repeat("ش", 10000)}, want: errExpenseMetadata},
		{name: "10001 Persian letters notes refused", input: CreateExpenseInput{Notes: strings.Repeat("ش", 10001)}, want: errExpenseNotesTooLong},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := app.Create(context.Background(), test.input)
			if !errors.Is(err, test.want) {
				t.Fatalf("Create() error = %v, want %v", err, test.want)
			}
		})
	}
}
