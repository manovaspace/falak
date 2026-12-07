package inventory

import (
	"io"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

func TestMovementFilterArgsBindListsAndSkipsUnusedDimensions(t *testing.T) {
	store := &PostgresStore{}
	args, err := store.movementFilterArgs(testContext(), MovementFilters{})
	if err != nil {
		t.Fatal(err)
	}
	if len(args) != 17 {
		t.Fatalf("expected seventeen bound parameters, got %d", len(args))
	}
	if restrict, ok := args[12].(bool); !ok || restrict {
		t.Fatalf("unused visibility filter must bind restrict=false, got %v", args[12])
	}
	if args[2] != nil || args[3] != nil {
		t.Fatalf("unused list filters must bind as NULL, got items=%v types=%v", args[2], args[3])
	}
	if transaction, ok := args[10].(*uuid.UUID); !ok || transaction != nil {
		t.Fatalf("unused transaction filter must bind as a NULL uuid, got %v", args[10])
	}

	itemA, itemB := uuid.New(), uuid.New()
	args, err = store.movementFilterArgs(testContext(), MovementFilters{
		ItemID:        &itemA,
		ItemIDs:       []uuid.UUID{itemA, itemB},
		MovementTypes: []string{"usage", "waste"},
	})
	if err != nil {
		t.Fatal(err)
	}
	items, ok := args[2].([]string)
	if !ok || len(items) != 2 || items[0] != itemA.String() || items[1] != itemB.String() {
		t.Fatalf("item ids must be de-duplicated and kept in order, got %v", args[2])
	}
	types, ok := args[3].([]string)
	if !ok || strings.Join(types, ",") != "OUTBOUND,CONSUME,WASTE" {
		t.Fatalf("usage must expand to OUTBOUND and CONSUME, got %v", args[3])
	}
}

func TestMovementFilterArgsUnknownTypeMatchesNothing(t *testing.T) {
	store := &PostgresStore{}
	args, err := store.movementFilterArgs(testContext(), MovementFilters{MovementType: "bogus"})
	if err != nil {
		t.Fatal(err)
	}
	types, ok := args[3].([]string)
	if !ok || len(types) != 0 {
		t.Fatalf("an unknown type must bind an empty list, not NULL, got %#v", args[3])
	}
}

func TestMovementQueryListParsing(t *testing.T) {
	app := newErrorEnvelopeApp()
	app.Get("/", func(c fiber.Ctx) error {
		ids, err := queryIDList(c, "item_ids")
		if err != nil {
			return err
		}
		types, err := queryMovementTypes(c)
		if err != nil {
			return err
		}
		return c.SendString(strings.Join([]string{strconv.Itoa(len(ids)), strings.Join(types, "|")}, ";"))
	})
	good := uuid.NewString() + "," + uuid.NewString()
	cases := []struct {
		name, query string
		status      int
		body        string
	}{
		{"empty", "", 200, "0;"},
		{"lists", "?item_ids=" + good + "&movement_type=waste,usage", 200, "2;waste|usage"},
		{"bad uuid", "?item_ids=nope", 400, ""},
		{"bad type", "?movement_type=waste,bogus", 400, ""},
		{"too many ids", "?item_ids=" + strings.TrimSuffix(strings.Repeat(uuid.NewString()+",", maxFilterListLen+1), ","), 400, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := app.Test(httptest.NewRequest("GET", "/"+tc.query, nil))
			if err != nil {
				t.Fatal(err)
			}
			if res.StatusCode != tc.status {
				t.Fatalf("status %d, want %d", res.StatusCode, tc.status)
			}
			if tc.status == 200 {
				body, _ := io.ReadAll(res.Body)
				if string(body) != tc.body {
					t.Fatalf("body %q, want %q", body, tc.body)
				}
			}
		})
	}
}
