package rates

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"
)

var (
	ErrUnknownUnit        = errors.New("unknown reference unit")
	ErrInvalidQuoteRate   = errors.New("rate_in_irr must be a positive decimal with at most 4 fractional digits")
	ErrInvalidQuoteReason = errors.New("reason must be between 1 and 500 characters")
	ErrInvalidQuoteActor  = errors.New("manual quote actor is required")
	ErrQuoteConflict      = errors.New("a manual quote for this unit and timestamp already exists")
)

// ReferenceUnit describes one platform-wide valuation unit (for example USD or GOLD_18K_GRAM).
type ReferenceUnit struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Decimals int    `json:"decimals"`
}

// Quote is one quote parsed from an external rate feed source.
type Quote struct {
	UnitCode      string
	RateInIRR     string
	QuotedAt      time.Time
	Source        string
	SourceVersion string
	SourceKey     string
}

// RateQuote is a persisted row from rates.rate_quotes.
type RateQuote struct {
	ID            string    `json:"id"`
	UnitCode      string    `json:"unit_code"`
	RateInIRR     string    `json:"rate_in_irr"`
	QuotedAt      time.Time `json:"quoted_at"`
	FetchedAt     time.Time `json:"fetched_at"`
	Source        string    `json:"source"`
	SourceVersion string    `json:"source_version"`
	SourceKey     string    `json:"source_key"`
	IsManual      bool      `json:"is_manual"`
	ManualActor   *string   `json:"manual_actor,omitempty"`
	ManualReason  *string   `json:"manual_reason,omitempty"`
}

// RateQuoteFilter narrows GET /api/v1/rate-quotes.
type RateQuoteFilter struct {
	UnitCode string
	From     *time.Time
	To       *time.Time
	Limit    int
	Offset   int
}

// ManualQuoteInput carries validated inputs for a staff manual quote.
type ManualQuoteInput struct {
	UnitCode  string
	RateInIRR string
	QuotedAt  time.Time
	Actor     string
	Reason    string
}

// Source fetches rate quotes from a configured external feed.
type Source interface {
	Name() string
	Version() string
	Fetch(ctx context.Context) ([]Quote, error)
}

// ParsePositiveDecimal validates a positive decimal string with up to maxInt
// integer digits and maxFrac fractional digits, returning its normalized
// canonical string with trailing fractional zeros trimmed.
func ParsePositiveDecimal(raw string, maxInt, maxFrac int) (string, error) {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return "", fmt.Errorf("empty decimal")
	}
	parts := strings.Split(cleaned, ".")
	if len(parts) > 2 || len(parts[0]) == 0 || len(parts[0]) > maxInt {
		return "", fmt.Errorf("invalid decimal integer part")
	}
	for _, ch := range parts[0] {
		if ch < '0' || ch > '9' {
			return "", fmt.Errorf("invalid decimal digit")
		}
	}
	if len(parts) == 2 {
		if len(parts[1]) == 0 || len(parts[1]) > maxFrac {
			return "", fmt.Errorf("invalid decimal fractional part")
		}
		for _, ch := range parts[1] {
			if ch < '0' || ch > '9' {
				return "", fmt.Errorf("invalid decimal fractional digit")
			}
		}
	}
	rat, ok := new(big.Rat).SetString(cleaned)
	if !ok || rat.Sign() <= 0 {
		return "", fmt.Errorf("decimal must be positive")
	}
	return TrimDecimal(cleaned), nil
}

// TrimDecimal removes leading integer zeros (except a single 0) and trailing
// fractional zeros from a valid unsigned decimal string.
func TrimDecimal(value string) string {
	parts := strings.SplitN(strings.TrimSpace(value), ".", 2)
	intPart := strings.TrimLeft(parts[0], "0")
	if intPart == "" {
		intPart = "0"
	}
	if len(parts) == 1 {
		return intPart
	}
	frac := strings.TrimRight(parts[1], "0")
	if frac == "" {
		return intPart
	}
	return intPart + "." + frac
}
