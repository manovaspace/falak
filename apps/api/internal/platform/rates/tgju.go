package rates

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
	_ "time/tzdata"
)

const (
	TGJUSourceName    = "tgju"
	TGJUSourceVersion = "tgju-ajax-v1"
	DefaultTGJUURL    = "https://call1.tgju.org/ajax.json"
)

var tgjuUnitMappings = []struct {
	sourceKey string
	unitCode  string
}{
	{sourceKey: "price_dollar_rl", unitCode: "USD"},
	{sourceKey: "geram18", unitCode: "GOLD_18K_GRAM"},
}

type tgjuResponse struct {
	Current map[string]tgjuEntry `json:"current"`
}

type tgjuEntry struct {
	Price     string `json:"p"`
	Timestamp string `json:"ts"`
}

// TGJUSource fetches free-market USD and 18k gold quotes from tgju.org.
type TGJUSource struct {
	url       string
	client    *http.Client
	logger    *slog.Logger
	tehranLoc *time.Location
}

// NewTGJUSource constructs a TGJU feed adapter with a 10s default HTTP timeout.
func NewTGJUSource(url string, client *http.Client, logger *slog.Logger) *TGJUSource {
	if strings.TrimSpace(url) == "" {
		url = DefaultTGJUURL
	}
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	if logger == nil {
		logger = slog.Default()
	}
	loc, err := time.LoadLocation("Asia/Tehran")
	if err != nil {
		loc = time.FixedZone("Asia/Tehran", 3*3600+30*60)
	}
	return &TGJUSource{
		url:       url,
		client:    client,
		logger:    logger,
		tehranLoc: loc,
	}
}

func (s *TGJUSource) Name() string    { return TGJUSourceName }
func (s *TGJUSource) Version() string { return TGJUSourceVersion }

// Fetch retrieves tgju.org's ajax.json and maps USD and GOLD_18K_GRAM quotes.
// A missing key or unparsable unit is logged as a source-shape warning without
// discarding the other unit.
func (s *TGJUSource) Fetch(ctx context.Context) ([]Quote, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url, nil)
	if err != nil {
		return nil, fmt.Errorf("build tgju request: %w", err)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch tgju rates: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tgju returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("read tgju response: %w", err)
	}

	var payload tgjuResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("decode tgju payload (%s): %w", TGJUSourceVersion, err)
	}
	if payload.Current == nil {
		s.logger.Warn("tgju source-shape error: missing current object", "source", TGJUSourceName, "source_version", TGJUSourceVersion)
		return nil, nil
	}

	quotes := make([]Quote, 0, len(tgjuUnitMappings))
	for _, mapping := range tgjuUnitMappings {
		entry, ok := payload.Current[mapping.sourceKey]
		if !ok {
			s.logger.Warn("tgju source-shape error: missing unit key",
				"source", TGJUSourceName, "source_version", TGJUSourceVersion,
				"source_key", mapping.sourceKey, "unit", mapping.unitCode)
			continue
		}
		cleanedPrice := strings.ReplaceAll(strings.TrimSpace(entry.Price), ",", "")
		rate, err := ParsePositiveDecimal(cleanedPrice, 20, 4)
		if err != nil {
			s.logger.Warn("tgju source-shape error: invalid price",
				"source", TGJUSourceName, "source_version", TGJUSourceVersion,
				"source_key", mapping.sourceKey, "unit", mapping.unitCode, "error", err.Error())
			continue
		}
		quotedAt, err := time.ParseInLocation("2006-01-02 15:04:05", strings.TrimSpace(entry.Timestamp), s.tehranLoc)
		if err != nil {
			s.logger.Warn("tgju source-shape error: invalid timestamp",
				"source", TGJUSourceName, "source_version", TGJUSourceVersion,
				"source_key", mapping.sourceKey, "unit", mapping.unitCode, "error", err.Error())
			continue
		}
		quotes = append(quotes, Quote{
			UnitCode:      mapping.unitCode,
			RateInIRR:     rate,
			QuotedAt:      quotedAt.UTC(),
			Source:        TGJUSourceName,
			SourceVersion: TGJUSourceVersion,
			SourceKey:     mapping.sourceKey,
		})
	}
	return quotes, nil
}
