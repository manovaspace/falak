package people

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
)

// This file holds the whole-Toman rule (manovaspace/falak#1105). Pay amounts in the People
// document are Toman. Engagement rates are Rial minor units, ten per Toman. An amount that
// is not a whole Toman is refused at input, and generation refuses to run while one exists.
// Generation never rounds an input amount.

// ErrFractionalToman means an amount is not a whole Toman.
var ErrFractionalToman = errors.New("amount is not a whole Toman")

// FractionalItem names one amount that is not a whole Toman.
type FractionalItem struct {
	// Source is "people_state" for an amount in the People document, or "engagement_rate"
	// for a work rate.
	Source string `json:"source"`
	// ID is the employee id or the category id. For a rate it is the engagement id and the
	// effective date of the rate, which together identify one rate row.
	ID string `json:"id"`
	// Field names the amount inside its source, such as baseWageToman or allowances.food.
	Field string `json:"field"`
	// Value is the amount as stored.
	Value string `json:"value"`
}

// FractionalTomanError lists every amount that is not a whole Toman.
type FractionalTomanError struct {
	Items []FractionalItem
}

func (e *FractionalTomanError) Error() string {
	return fmt.Sprintf("%v: %d amount(s) are not whole Toman", ErrFractionalToman, len(e.Items))
}

// Unwrap lets errors.Is match ErrFractionalToman.
func (e *FractionalTomanError) Unwrap() error { return ErrFractionalToman }

// isWholeToman reports whether a Toman amount from the document has no fraction.
func isWholeToman(toman float64) bool {
	return !math.IsNaN(toman) && !math.IsInf(toman, 0) && toman == math.Trunc(toman)
}

// isWholeTomanMinor reports whether a Rial minor-unit amount is a whole Toman.
func isWholeTomanMinor(minor int64) bool { return minor%minorUnitsPerToman == 0 }

// moneyDocument reads only the pay amounts of a People document. Each amount stays raw, so
// a value that is not a number is skipped here, as it was before this rule existed.
type moneyDocument struct {
	Employees  []moneyEmployee `json:"employees"`
	Categories []moneyCategory `json:"categories"`
}

type moneyEmployee struct {
	ID            string          `json:"id"`
	BaseWageToman json.RawMessage `json:"baseWageToman"`
	Allowances    json.RawMessage `json:"allowances"`
	Deductions    json.RawMessage `json:"deductions"`
}

type moneyCategory struct {
	ID            string          `json:"id"`
	MaxBonusToman json.RawMessage `json:"maxBonusToman"`
}

// wholeTomanItems returns every number of the document's pay amounts that has a fraction, in
// document order. Employees come first, then categories. Keys of a map are sorted.
func wholeTomanItems(data []byte) ([]FractionalItem, error) {
	var doc moneyDocument
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidDocument, err)
	}
	var items []FractionalItem
	for _, employee := range doc.Employees {
		items = appendFractional(items, "people_state", employee.ID, "baseWageToman", employee.BaseWageToman)
		for _, group := range []struct {
			name string
			raw  json.RawMessage
		}{{"allowances", employee.Allowances}, {"deductions", employee.Deductions}} {
			var values map[string]json.RawMessage
			if json.Unmarshal(group.raw, &values) != nil {
				continue
			}
			keys := make([]string, 0, len(values))
			for key := range values {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			for _, key := range keys {
				items = appendFractional(items, "people_state", employee.ID, group.name+"."+key, values[key])
			}
		}
	}
	for _, category := range doc.Categories {
		items = appendFractional(items, "people_state", category.ID, "maxBonusToman", category.MaxBonusToman)
	}
	return items, nil
}

// appendFractional adds one item when raw is a JSON number that is not a whole Toman.
func appendFractional(items []FractionalItem, source, id, field string, raw json.RawMessage) []FractionalItem {
	var value float64
	if err := json.Unmarshal(raw, &value); err != nil || isWholeToman(value) {
		return items
	}
	return append(items, FractionalItem{
		Source: source, ID: id, Field: field, Value: strconv.FormatFloat(value, 'f', -1, 64),
	})
}

// fractionalRates returns the rates of the engagements that are not a whole Toman. Each rate
// is identified by its engagement and its effective date.
func fractionalRates(engagements []WorkLogEngagement) []FractionalItem {
	var items []FractionalItem
	for _, engagement := range engagements {
		for _, rate := range engagement.Rates {
			if isWholeTomanMinor(rate.RateMinor) {
				continue
			}
			items = append(items, FractionalItem{
				Source: "engagement_rate",
				ID:     engagement.ID.String() + " " + civilDay(rate.EffectiveFrom),
				Field:  "rate_minor_units",
				Value:  strconv.FormatInt(rate.RateMinor, 10),
			})
		}
	}
	return items
}
