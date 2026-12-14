package expenses

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// hashSeparator joins the fields of a request before hashing: the ASCII unit
// separator, 0x1f.
const hashSeparator = "\x1f"

// hashFields returns the hex SHA-256 of the fields joined by hashSeparator.
func hashFields(fields ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(fields, hashSeparator)))
	return hex.EncodeToString(sum[:])
}

// hashTime formats an instant in UTC with nanosecond precision, so the same
// instant hashes the same way whatever zone the request was written in.
func hashTime(value time.Time) string {
	return value.UTC().Format(time.RFC3339Nano)
}

// optionalHashTime hashes a client-sent instant. An instant the request did not
// send is nil and hashes as "", so a server default never enters the hash.
func optionalHashTime(value *time.Time) string {
	if value == nil {
		return ""
	}
	return hashTime(*value)
}

// paymentRequestHash identifies the body of one payment request by the fields
// that define the money movement: the expense, the entered amount and its minor
// units, and the method. Reference, note and paid_at are not hashed, so a replay
// that omits them still matches the payment it repeats.
func paymentRequestHash(expenseID, enteredAmount, amountMinorUnits, method, siteID string) string {
	return hashFields(expenseID, enteredAmount, amountMinorUnits, method, siteID)
}

// paymentRequestHashWithCheque is paymentRequestHash plus the linked cheque. An
// empty cheque keeps the hash of a payment without a cheque, so stored replays still match.
func paymentRequestHashWithCheque(expenseID, enteredAmount, amountMinorUnits, method, siteID, chequeID string) string {
	if chequeID == "" {
		return paymentRequestHash(expenseID, enteredAmount, amountMinorUnits, method, siteID)
	}
	return hashFields(expenseID, enteredAmount, amountMinorUnits, method, siteID, chequeID)
}

// financePaymentRequestHash identifies a POST /api/v1/payments payload so an
// idempotent replay matches the original request and differing parameters trigger 409.
func financePaymentRequestHash(direction, moneyAccountID, amountMinorUnits, method, counterpartyID, paymentDetailID, allocationsJSON string) string {
	return hashFields(direction, moneyAccountID, amountMinorUnits, method, counterpartyID, paymentDetailID, allocationsJSON)
}

func financePaymentRequestHashWithCheque(direction, moneyAccountID, amountMinorUnits, method, counterpartyID, paymentDetailID, allocationsJSON, chequeID string) string {
	if chequeID == "" {
		return financePaymentRequestHash(direction, moneyAccountID, amountMinorUnits, method, counterpartyID, paymentDetailID, allocationsJSON)
	}
	return hashFields(direction, moneyAccountID, amountMinorUnits, method, counterpartyID, paymentDetailID, allocationsJSON, chequeID)
}

func draftPostRequestHash(draftID, key string, patch parsedDraftPatch) string {
	fileDigest := ""
	if len(patch.contents) > 0 {
		sum := sha256.Sum256(patch.contents)
		fileDigest = hex.EncodeToString(sum[:])
	}
	return hashFields(
		"draft-post",
		draftID,
		key,
		strconv.FormatBool(patch.hasTitle), derefString(patch.title),
		strconv.FormatBool(patch.hasCategoryID), uuidString(patch.categoryID),
		strconv.FormatBool(patch.hasAmount), derefString(patch.enteredAmount), derefString(patch.amountMinorUnits),
		strconv.FormatBool(patch.hasSiteID), uuidString(patch.siteID),
		strconv.FormatBool(patch.hasAccountID), uuidString(patch.accountID),
		strconv.FormatBool(patch.hasProviderID), uuidString(patch.providerID),
		strconv.FormatBool(patch.hasPaidAmount), derefString(patch.paidAmount),
		strconv.FormatBool(patch.hasPaymentMethod), derefString(patch.paymentMethod),
		strconv.FormatBool(patch.hasPaidAt), optionalHashTime(patch.paidAt),
		strconv.FormatBool(patch.hasPaidAll), strconv.FormatBool(patch.paidAll),
		strconv.FormatBool(patch.removeFile),
		fileDigest,
	)
}

func uuidString(id *uuid.UUID) string {
	if id == nil {
		return ""
	}
	return id.String()
}

// expenseHashFields is the body of one create request in plain values. Optional
// text is passed as "" when absent, the file as its digest from fileDigest, and
// the client-sent instants as their hashTime text or "" when the client sent none.
type expenseHashFields struct {
	Title            string
	CategoryID       string
	EnteredAmount    string
	AmountMinorUnits string
	Quantity         string
	QuantityUnit     string
	Notes            string
	PurchaseAt       string
	DueOn            string
	AccountID        string
	ProviderID       string
	SiteID           string
	FileDigest       string
	OriginalFilename string
	MediaType        string
	// HasPayment separates an absent initial payment from one whose fields are
	// all empty. The payment fields are hashed in every case.
	HasPayment              bool
	PaymentEnteredAmount    string
	PaymentAmountMinorUnits string
	PaymentMethod           string
	PaymentPaidAt           string
	Extras                  string
	Lines                   string
}

// expenseRequestHash identifies the body of one create request. Extras and
// lines are canonical JSON text (see canonicalJSON).
func expenseRequestHash(f expenseHashFields) string {
	payment := "absent"
	if f.HasPayment {
		payment = "present"
	}
	return hashFields(
		f.Title, f.CategoryID, f.EnteredAmount, f.AmountMinorUnits,
		f.Quantity, f.QuantityUnit, f.Notes, f.PurchaseAt, f.DueOn,
		f.AccountID, f.ProviderID, f.SiteID, f.FileDigest, f.OriginalFilename, f.MediaType,
		payment, f.PaymentEnteredAmount, f.PaymentAmountMinorUnits, f.PaymentMethod, f.PaymentPaidAt,
		f.Extras, f.Lines,
	)
}

// fileDigest returns the hex SHA-256 of an uploaded file, or "" when there is
// no file.
func fileDigest(contents []byte) string {
	if len(contents) == 0 {
		return ""
	}
	sum := sha256.Sum256(contents)
	return hex.EncodeToString(sum[:])
}

// canonicalJSON encodes a value with encoding/json, which sorts map keys, so
// equal values always produce the same text.
func canonicalJSON(value any) (string, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}
