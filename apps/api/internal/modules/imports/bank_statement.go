package imports

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

const bankStatementSourceKey = "bank_statement"

// BankStatementMapping is the normalized MappingResult written by the bank
// statement adapter for each staged line (#461).
type BankStatementMapping struct {
	Direction        string `json:"direction"`
	AmountMinorUnits string `json:"amount_minor_units"`
	OccurredOn       string `json:"occurred_on"`
	Reference        string `json:"reference,omitempty"`
	Description      string `json:"description,omitempty"`
}

type bankStatementRequest struct {
	IdempotencyKey string  `json:"idempotency_key"`
	AccountID      string  `json:"account_id"`
	PeriodStart    string  `json:"period_start"`
	PeriodEnd      string  `json:"period_end"`
	Content        string  `json:"content"`
	CSV            string  `json:"csv"`
	AmountUnit     string  `json:"amount_unit"`
	SiteID         *string `json:"site_id"`
}

// ParseBankStatementCSV parses an Iranian or standard bank statement CSV/TSV
// into staged LineInputs (#461). Supported headers (Persian or English):
//   - date / تاریخ
//   - description / شرح / بابت
//   - reference / شماره پیگیری / پیگیری / کد پیگیری / رفرنس
//   - debit / برداشت / بدهکار
//   - credit / واریز / بستانکار
//   - amount / مبلغ
func ParseBankStatementCSV(raw, amountUnit string) ([]LineInput, error) {
	cleaned := strings.TrimPrefix(strings.TrimSpace(raw), "\uFEFF")
	if cleaned == "" {
		return nil, errors.New("bank statement content is required")
	}

	firstLine := cleaned
	if idx := strings.IndexByte(cleaned, '\n'); idx >= 0 {
		firstLine = cleaned[:idx]
	}
	comma := ','
	if strings.Count(firstLine, "\t") > strings.Count(firstLine, ",") {
		comma = '\t'
	}

	r := csv.NewReader(strings.NewReader(cleaned))
	r.Comma = comma
	r.TrimLeadingSpace = true
	r.FieldsPerRecord = -1

	headers, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read bank statement header: %w", err)
	}
	cols := mapBankStatementColumns(headers)
	if cols.date < 0 {
		return nil, errors.New("bank statement header must include date (تاریخ / date)")
	}
	if cols.amount < 0 && (cols.debit < 0 && cols.credit < 0) {
		return nil, errors.New("bank statement header must include amount or debit/credit columns")
	}

	multiplier := int64(1)
	if strings.EqualFold(strings.TrimSpace(amountUnit), "toman") {
		multiplier = 10
	}

	var lines []LineInput
	rowNo := 0
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read bank statement row %d: %w", rowNo+1, err)
		}
		rowNo++
		if isBlankRow(rec) {
			continue
		}
		if len(lines) >= MaxLinesPerBatch {
			return nil, fmt.Errorf("bank statement exceeds %d lines", MaxLinesPerBatch)
		}

		dateVal := cell(rec, cols.date)
		descVal := cell(rec, cols.description)
		refVal := cell(rec, cols.reference)

		dir, minor, err := parseBankStatementAmount(rec, cols, multiplier)
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", rowNo, err)
		}

		rawMap := make(map[string]string, len(headers))
		for i, h := range headers {
			key := strings.TrimSpace(h)
			if key != "" && i < len(rec) {
				rawMap[key] = strings.TrimSpace(rec[i])
			}
		}
		rawJSON, _ := json.Marshal(rawMap)
		mapJSON, _ := json.Marshal(BankStatementMapping{
			Direction:        dir,
			AmountMinorUnits: strconv.FormatInt(minor, 10),
			OccurredOn:       normalizeBankDigits(dateVal),
			Reference:        normalizeBankDigits(refVal),
			Description:      descVal,
		})

		extID := buildBankExternalID(dateVal, dir, minor, refVal, descVal, rowNo)
		lines = append(lines, LineInput{
			ExternalID:     extID,
			RawValues:      rawJSON,
			MappingResult:  mapJSON,
			SuggestedMatch: json.RawMessage(`{}`),
		})
	}
	if len(lines) == 0 {
		return nil, errors.New("bank statement has no transaction rows")
	}
	return lines, nil
}

type bankColumns struct {
	date        int
	description int
	reference   int
	debit       int
	credit      int
	amount      int
}

func mapBankStatementColumns(headers []string) bankColumns {
	cols := bankColumns{date: -1, description: -1, reference: -1, debit: -1, credit: -1, amount: -1}
	for i, h := range headers {
		norm := strings.ToLower(strings.TrimSpace(h))
		switch norm {
		case "date", "occurred_on", "transaction_date", "تاریخ":
			cols.date = i
		case "description", "memo", "note", "شرح", "بابت", "توضیحات":
			cols.description = i
		case "reference", "ref", "trace", "trace_id", "شماره پیگیری", "پیگیری", "کد پیگیری", "رفرنس":
			cols.reference = i
		case "debit", "out", "withdrawal", "برداشت", "بدهکار":
			cols.debit = i
		case "credit", "in", "deposit", "واریز", "بستانکار":
			cols.credit = i
		case "amount", "مبلغ":
			cols.amount = i
		}
	}
	return cols
}

func cell(rec []string, idx int) string {
	if idx < 0 || idx >= len(rec) {
		return ""
	}
	return strings.TrimSpace(rec[idx])
}

func isBlankRow(rec []string) bool {
	for _, v := range rec {
		if strings.TrimSpace(v) != "" {
			return false
		}
	}
	return true
}

func parseBankStatementAmount(rec []string, cols bankColumns, multiplier int64) (string, int64, error) {
	if cols.amount >= 0 {
		raw := cell(rec, cols.amount)
		val, err := parseSignedInt(raw)
		if err != nil {
			return "", 0, fmt.Errorf("invalid amount %q: %w", raw, err)
		}
		if val == 0 {
			return "", 0, errors.New("amount must be non-zero")
		}
		if val < 0 {
			return "out", -val * multiplier, nil
		}
		return "in", val * multiplier, nil
	}

	var debitVal, creditVal int64
	if raw := cell(rec, cols.debit); raw != "" {
		v, err := parseSignedInt(raw)
		if err != nil || v < 0 {
			return "", 0, fmt.Errorf("invalid debit %q", raw)
		}
		debitVal = v
	}
	if raw := cell(rec, cols.credit); raw != "" {
		v, err := parseSignedInt(raw)
		if err != nil || v < 0 {
			return "", 0, fmt.Errorf("invalid credit %q", raw)
		}
		creditVal = v
	}
	switch {
	case debitVal > 0 && creditVal > 0:
		return "", 0, errors.New("row cannot have both debit and credit")
	case debitVal > 0:
		return "out", debitVal * multiplier, nil
	case creditVal > 0:
		return "in", creditVal * multiplier, nil
	default:
		return "", 0, errors.New("row must have a non-zero debit or credit")
	}
}

func parseSignedInt(raw string) (int64, error) {
	norm := normalizeBankDigits(raw)
	norm = strings.ReplaceAll(norm, ",", "")
	norm = strings.ReplaceAll(norm, "٬", "")
	norm = strings.ReplaceAll(norm, " ", "")
	if norm == "" {
		return 0, errors.New("empty number")
	}
	return strconv.ParseInt(norm, 10, 64)
}

func normalizeBankDigits(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r >= '۰' && r <= '۹':
			b.WriteRune('0' + (r - '۰'))
		case r >= '٠' && r <= '٩':
			b.WriteRune('0' + (r - '٠'))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func buildBankExternalID(dateVal, dir string, minor int64, refVal, descVal string, rowNo int) string {
	refNorm := normalizeBankDigits(strings.TrimSpace(refVal))
	if refNorm != "" {
		return "ref:" + refNorm
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%d|%s|%d", normalizeBankDigits(dateVal), dir, minor, strings.TrimSpace(descVal), rowNo)))
	return "row:" + hex.EncodeToString(sum[:12])
}

func (h Handler) importBankStatement(c fiber.Ctx) error {
	if err := h.ready(c); err != nil {
		return err
	}
	var req bankStatementRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid bank statement body")
	}
	rawCSV := req.Content
	if strings.TrimSpace(rawCSV) == "" {
		rawCSV = req.CSV
	}
	lines, err := ParseBankStatementCSV(rawCSV, req.AmountUnit)
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, err.Error())
	}

	accountID, err := uuid.Parse(strings.TrimSpace(req.AccountID))
	if err != nil || accountID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "account_id must be a valid uuid")
	}
	idem := strings.TrimSpace(req.IdempotencyKey)
	if idem == "" {
		sum := sha256.Sum256([]byte(accountID.String() + "|" + strings.TrimSpace(req.PeriodStart) + "|" + strings.TrimSpace(req.PeriodEnd) + "|" + strings.TrimSpace(rawCSV)))
		idem = "bank_statement:" + hex.EncodeToString(sum[:16])
	}

	reqLines := make([]lineRequest, 0, len(lines))
	for _, l := range lines {
		reqLines = append(reqLines, lineRequest{
			ExternalID:     l.ExternalID,
			RawValues:      l.RawValues,
			MappingResult:  l.MappingResult,
			SuggestedMatch: l.SuggestedMatch,
		})
	}
	in, err := h.validateCreate(c, createRequest{
		IdempotencyKey: idem,
		ScopeKind:      string(ScopeAccount),
		AccountID:      &req.AccountID,
		SiteID:         req.SiteID,
		SourceKey:      bankStatementSourceKey,
		PeriodStart:    req.PeriodStart,
		PeriodEnd:      req.PeriodEnd,
		Lines:          reqLines,
	})
	if err != nil {
		return err
	}

	subject := strings.TrimSpace(middleware.SubjectFromContext(c.Context()))
	if subject == "" {
		return apierr.New(fiber.StatusUnauthorized, apierr.AuthenticationRequired, "authentication required")
	}
	in.CreatedBy = subject

	result, err := h.Store.CreateBatch(c.Context(), in)
	if err != nil {
		return importError(err)
	}
	alreadySeen := result.AlreadySeen
	if alreadySeen == nil {
		alreadySeen = []string{}
	}
	status := fiber.StatusCreated
	if result.Replayed {
		status = fiber.StatusOK
	}
	return c.Status(status).JSON(createResponse{
		Batch:        result.Batch,
		CreatedCount: result.Created,
		AlreadySeen:  alreadySeen,
		Replayed:     result.Replayed,
	})
}
