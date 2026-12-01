package rates_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
)

const tgjuGoodFixture = `{
  "current": {
    "price_dollar_rl": {"p": "2,950,210", "ts": "2026-12-01 12:50:34"},
    "geram18":         {"p": "258,779,000", "ts": "2026-12-01 13:44:44"}
  }
}`

func TestTGJUSource_FetchFixtures(t *testing.T) {
	tehran, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("good shape parses USD and GOLD_18K_GRAM in Asia/Tehran", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(tgjuGoodFixture))
		}))
		defer srv.Close()

		var logBuf bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&logBuf, nil))
		src := rates.NewTGJUSource(srv.URL, nil, logger)
		if src.Name() != "tgju" || src.Version() != "tgju-ajax-v1" {
			t.Fatalf("source = (%q, %q), want (tgju, tgju-ajax-v1)", src.Name(), src.Version())
		}

		quotes, err := src.Fetch(context.Background())
		if err != nil {
			t.Fatalf("Fetch() error = %v", err)
		}
		if len(quotes) != 2 {
			t.Fatalf("Fetch() got %d quotes, want 2", len(quotes))
		}

		byUnit := make(map[string]rates.Quote, len(quotes))
		for _, q := range quotes {
			byUnit[q.UnitCode] = q
		}
		usd := byUnit["USD"]
		wantUSDTime := time.Date(2026, 12, 1, 12, 50, 34, 0, tehran).UTC()
		if usd.RateInIRR != "2950210" || !usd.QuotedAt.Equal(wantUSDTime) || usd.Source != "tgju" || usd.SourceVersion != "tgju-ajax-v1" || usd.SourceKey != "price_dollar_rl" {
			t.Fatalf("unexpected USD quote: %+v (want quoted_at %v)", usd, wantUSDTime)
		}
		gold := byUnit["GOLD_18K_GRAM"]
		wantGoldTime := time.Date(2026, 12, 1, 13, 44, 44, 0, tehran).UTC()
		if gold.RateInIRR != "258779000" || !gold.QuotedAt.Equal(wantGoldTime) || gold.Source != "tgju" || gold.SourceVersion != "tgju-ajax-v1" || gold.SourceKey != "geram18" {
			t.Fatalf("unexpected GOLD_18K_GRAM quote: %+v (want quoted_at %v)", gold, wantGoldTime)
		}
	})

	t.Run("missing key logs warn with source version and keeps other unit", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"current":{"price_dollar_rl":{"p":"2,950,210","ts":"2026-12-01 12:50:34"}}}`))
		}))
		defer srv.Close()

		var logBuf bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&logBuf, nil))
		src := rates.NewTGJUSource(srv.URL, nil, logger)

		quotes, err := src.Fetch(context.Background())
		if err != nil {
			t.Fatalf("Fetch() error = %v", err)
		}
		if len(quotes) != 1 || quotes[0].UnitCode != "USD" {
			t.Fatalf("Fetch() quotes = %+v, want only USD", quotes)
		}
		if !strings.Contains(logBuf.String(), "tgju-ajax-v1") {
			t.Fatalf("expected warning log to include source version tgju-ajax-v1, got: %s", logBuf.String())
		}
	})

	t.Run("bad price skips invalid unit and keeps other unit", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"current":{"price_dollar_rl":{"p":"0","ts":"2026-12-01 12:50:34"},"geram18":{"p":"258,779,000","ts":"2026-12-01 13:44:44"}}}`))
		}))
		defer srv.Close()

		var logBuf bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&logBuf, nil))
		src := rates.NewTGJUSource(srv.URL, nil, logger)

		quotes, err := src.Fetch(context.Background())
		if err != nil {
			t.Fatalf("Fetch() error = %v", err)
		}
		if len(quotes) != 1 || quotes[0].UnitCode != "GOLD_18K_GRAM" {
			t.Fatalf("Fetch() quotes = %+v, want only GOLD_18K_GRAM", quotes)
		}
		if !strings.Contains(logBuf.String(), "tgju-ajax-v1") {
			t.Fatalf("expected warning log to include source version, got: %s", logBuf.String())
		}
	})

	t.Run("bad time skips invalid unit and keeps other unit", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"current":{"price_dollar_rl":{"p":"2,950,210","ts":"bad-time"},"geram18":{"p":"258,779,000","ts":"2026-12-01 13:44:44"}}}`))
		}))
		defer srv.Close()

		var logBuf bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&logBuf, nil))
		src := rates.NewTGJUSource(srv.URL, nil, logger)

		quotes, err := src.Fetch(context.Background())
		if err != nil {
			t.Fatalf("Fetch() error = %v", err)
		}
		if len(quotes) != 1 || quotes[0].UnitCode != "GOLD_18K_GRAM" {
			t.Fatalf("Fetch() quotes = %+v, want only GOLD_18K_GRAM", quotes)
		}
	})

	t.Run("HTTP 500 returns error and no quotes", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()

		src := rates.NewTGJUSource(srv.URL, nil, slog.Default())
		quotes, err := src.Fetch(context.Background())
		if err == nil {
			t.Fatalf("expected error on HTTP 500, got quotes %+v", quotes)
		}
		if len(quotes) != 0 {
			t.Fatalf("expected 0 quotes on HTTP 500, got %d", len(quotes))
		}
	})

	t.Run("timeout returns error and no quotes", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-time.After(300 * time.Millisecond):
				_ = json.NewEncoder(w).Encode(map[string]any{})
			case <-r.Context().Done():
			}
		}))
		defer srv.Close()

		client := &http.Client{Timeout: 50 * time.Millisecond}
		src := rates.NewTGJUSource(srv.URL, client, slog.Default())
		quotes, err := src.Fetch(context.Background())
		if err == nil {
			t.Fatalf("expected error on timeout, got quotes %+v", quotes)
		}
		if len(quotes) != 0 {
			t.Fatalf("expected 0 quotes on timeout, got %d", len(quotes))
		}
	})
}

func TestRunner_InsertsQuotesAndIsIdempotent(t *testing.T) {
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("migrations.Up: %v", err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(tgjuGoodFixture))
	}))
	defer srv.Close()

	store := rates.NewPostgresStore(db)
	src := rates.NewTGJUSource(srv.URL, nil, slog.Default())
	runner := rates.NewRunner(src, store, 5*time.Minute, slog.Default())

	inserted, err := runner.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("first RunOnce() error = %v", err)
	}
	if inserted != 2 {
		t.Fatalf("first RunOnce() inserted = %d, want 2", inserted)
	}

	// Second run with same timestamps inserts nothing new.
	insertedAgain, err := runner.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("second RunOnce() error = %v", err)
	}
	if insertedAgain != 0 {
		t.Fatalf("second RunOnce() inserted = %d, want 0", insertedAgain)
	}

	quotes, total, err := store.ListRateQuotes(context.Background(), rates.RateQuoteFilter{Limit: 10})
	if err != nil {
		t.Fatalf("ListRateQuotes() error = %v", err)
	}
	if total != 2 || len(quotes) != 2 {
		t.Fatalf("stored quotes = (%d, total=%d), want 2", len(quotes), total)
	}
	for _, q := range quotes {
		if q.Source != "tgju" || q.SourceVersion != "tgju-ajax-v1" || q.SourceKey == "" || q.IsManual {
			t.Fatalf("unexpected stored quote metadata: %+v", q)
		}
	}

	// Insert-only trigger blocks UPDATE and DELETE on rates.rate_quotes.
	if _, err := db.Exec(`UPDATE rates.rate_quotes SET rate_in_irr = 1`); err == nil {
		t.Fatal("UPDATE on rates.rate_quotes succeeded, want trigger error")
	}
	if _, err := db.Exec(`DELETE FROM rates.rate_quotes`); err == nil {
		t.Fatal("DELETE on rates.rate_quotes succeeded, want trigger error")
	}
}
