package sales

import (
	"math/big"
	"sort"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// This file holds the pure rules of a tips payout (money design section 8,
// manovaspace/falak#547). Nothing here touches the database or Finance.
//
// A tip balance is derived: the tips of closed day closes minus the payouts already
// made. There are two pools per site: "person" (tips recorded for one person) and
// "shared" (tips recorded for nobody, split at payout).
//
// Split rule for a shared payout. Recipients are ordered by party id (text order).
// Each recipient gets floor(total * weight / sum of weights), where weight is 1 each for
// an equal split and the minutes worked in the period for an hours split. The units
// left over (fewer than the number of recipients) go one each to the recipients with the
// largest fractional remainder; a tie goes to the lower party id. The shares always add
// up to the total. An hours split with no minutes at all is refused.

const (
	TipPoolShared = "shared"
	TipPoolPerson = "person"

	TipPayoutKindCash = "cash"
	TipPayoutKindFood = "food"

	TipSplitDirect = "direct"
	TipSplitEqual  = "equal"
	TipSplitHours  = "hours"

	// minorUnitsPerToman is the Rial minor units in one whole Toman.
	minorUnitsPerToman = 10
)

// TipRecipient is one person who may receive a share. Minutes is the time worked in the
// payout period; it is read only for an hours split.
type TipRecipient struct {
	PartyID uuid.UUID
	Minutes int64
}

// TipShare is one recipient's amount of a shared payout.
type TipShare struct {
	PartyID     uuid.UUID
	Minutes     int64
	AmountMinor int64
}

// SplitSharedTip divides totalMinor among recipients in whole Toman units by mode
// (TipSplitEqual or TipSplitHours). The result is in party-id order. See the file comment
// for the remainder rule.
func SplitSharedTip(totalMinor int64, recipients []TipRecipient, mode string) ([]TipShare, error) {
	if totalMinor <= 0 {
		return nil, invalidError(apierr.InvalidAmount, "tip payout total must be positive")
	}
	if totalMinor%minorUnitsPerToman != 0 {
		return nil, invalidError(apierr.FractionalToman, "tip payout total must be a whole Toman (a multiple of 10 Rial minor units)")
	}
	totalToman := totalMinor / minorUnitsPerToman
	if len(recipients) == 0 {
		return nil, invalidError(apierr.InvalidBody, "at least one recipient is required")
	}
	ordered := make([]TipRecipient, len(recipients))
	copy(ordered, recipients)
	seen := make(map[uuid.UUID]struct{}, len(ordered))
	for _, r := range ordered {
		if r.PartyID == uuid.Nil {
			return nil, invalidError(apierr.InvalidID, "recipient party_id must be a valid UUID")
		}
		if _, dup := seen[r.PartyID]; dup {
			return nil, invalidError(apierr.InvalidBody, "recipient listed twice")
		}
		seen[r.PartyID] = struct{}{}
		if r.Minutes < 0 {
			return nil, invalidError(apierr.InvalidQuantity, "recipient minutes must be zero or positive")
		}
	}
	sort.Slice(ordered, func(i, j int) bool {
		return ordered[i].PartyID.String() < ordered[j].PartyID.String()
	})

	weights := make([]int64, len(ordered))
	var sum int64
	for i, r := range ordered {
		switch mode {
		case TipSplitEqual:
			weights[i] = 1
		case TipSplitHours:
			weights[i] = r.Minutes
		default:
			return nil, invalidError(apierr.InvalidRequest, "split_mode must be equal or hours")
		}
		sum += weights[i]
	}
	if sum == 0 {
		return nil, invalidError(apierr.InvalidRequest, "no hours recorded for the recipients in this period")
	}

	// totalToman * weight can exceed int64, so the products are computed with big.Int.
	total := big.NewInt(totalToman)
	den := big.NewInt(sum)
	shares := make([]int64, len(ordered))
	remainders := make([]*big.Int, len(ordered))
	var allocated int64
	for i, w := range weights {
		num := new(big.Int).Mul(total, big.NewInt(w))
		quo, rem := new(big.Int).QuoRem(num, den, new(big.Int))
		shares[i] = quo.Int64()
		remainders[i] = rem
		allocated += shares[i]
	}
	leftover := totalToman - allocated

	order := make([]int, len(ordered))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		return remainders[order[a]].Cmp(remainders[order[b]]) > 0
	})
	for k := int64(0); k < leftover; k++ {
		shares[order[k]]++
	}

	out := make([]TipShare, len(ordered))
	for i, r := range ordered {
		out[i] = TipShare{PartyID: r.PartyID, Minutes: r.Minutes, AmountMinor: shares[i] * minorUnitsPerToman}
	}
	return out, nil
}

// TipLedgerRow is one tip total of closed day closes: SplitMode "shared" has no person.
type TipLedgerRow struct {
	SplitMode     string
	PersonPartyID *uuid.UUID
	AmountMinor   int64
}

// TipPaidRow is one payout line total, with the pool it was paid from.
type TipPaidRow struct {
	Pool             string
	RecipientPartyID uuid.UUID
	AmountMinor      int64
}

// TipBalances is the money still held for staff at one site. Persons is keyed by party id.
type TipBalances struct {
	SharedMinor int64
	Persons     map[uuid.UUID]int64
}

// ComputeTipBalances derives the balances: the ledger minus what was paid out of each
// pool. A line paid from the shared pool does not reduce a person's own balance, and
// the reverse holds too. A negative result is returned as it is; the payout guard refuses it.
func ComputeTipBalances(ledger []TipLedgerRow, paid []TipPaidRow) TipBalances {
	out := TipBalances{Persons: make(map[uuid.UUID]int64)}
	for _, row := range ledger {
		if row.SplitMode == TipSplitShared || row.PersonPartyID == nil {
			out.SharedMinor += row.AmountMinor
			continue
		}
		out.Persons[*row.PersonPartyID] += row.AmountMinor
	}
	for _, row := range paid {
		if row.Pool == TipPoolShared {
			out.SharedMinor -= row.AmountMinor
			continue
		}
		out.Persons[row.RecipientPartyID] -= row.AmountMinor
	}
	return out
}
