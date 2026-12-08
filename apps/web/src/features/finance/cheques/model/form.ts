import { apiErrorCode } from "@falak/core";
import type { ChequeCreate } from "@falak/core/api/generated";
import type { MessageKey } from "../../../../lib/i18n/messages";

/**
 * A Sayad ID has 16 digits (ValidateSayadID in the API, flow spec
 * cheques-register). The issue text says 15; the API and the approved flow
 * spec say 16, so the API wins.
 */
export const SAYAD_ID_DIGITS = 16;

/** Rials per toman. The API stores amounts in minor units. */
const MINOR_UNITS_PER_TOMAN = 10;

export type ReceivedChequeForm = {
  serial: string;
  bankCode: string;
  branch: string;
  sayadId: string;
  drawerPartyId: string | null;
  depositAccountId: string | null;
  /** Whole toman as typed; Latin digits. */
  amountToman: string;
  /** "YYYY-MM-DD", or "" when unset. */
  issueDate: string;
  dueDate: string;
  note: string;
};

export const EMPTY_RECEIVED_FORM: ReceivedChequeForm = {
  serial: "",
  bankCode: "",
  branch: "",
  sayadId: "",
  drawerPartyId: null,
  depositAccountId: null,
  amountToman: "",
  issueDate: "",
  dueDate: "",
  note: "",
};

export type ReceivedChequeErrors = Partial<
  Record<
    "serial" | "bankCode" | "sayadId" | "amount" | "issueDate" | "dueDate",
    MessageKey
  >
>;

/** True for an empty value or exactly SAYAD_ID_DIGITS ASCII digits. */
export function isValidSayadId(value: string): boolean {
  const trimmed = value.trim();
  return (
    trimmed === "" || new RegExp(`^\\d{${SAYAD_ID_DIGITS}}$`).test(trimmed)
  );
}

/** Whole toman from the amount field. Non-digits are dropped. */
export function parseTomanAmount(value: string): number {
  const digits = value.replace(/\D/g, "");
  return digits === "" ? 0 : Number(digits);
}

export function tomanToMinorUnits(toman: number): number {
  return toman * MINOR_UNITS_PER_TOMAN;
}

/**
 * Field errors for the create-received form. Submit stays blocked while this
 * is not empty, so no request is sent. Dates are "YYYY-MM-DD", so the string
 * order is the calendar order.
 */
export function validateReceivedCheque(
  form: ReceivedChequeForm,
): ReceivedChequeErrors {
  const errors: ReceivedChequeErrors = {};
  if (form.serial.trim() === "") errors.serial = "chequesFormRequired";
  if (form.bankCode.trim() === "") errors.bankCode = "chequesFormRequired";
  if (!isValidSayadId(form.sayadId)) errors.sayadId = "chequesFormSayadInvalid";
  if (parseTomanAmount(form.amountToman) < 1) {
    errors.amount = "chequesFormAmountInvalid";
  }
  if (form.issueDate === "") errors.issueDate = "chequesFormRequired";
  if (form.dueDate === "") {
    errors.dueDate = "chequesFormRequired";
  } else if (form.issueDate !== "" && form.dueDate < form.issueDate) {
    errors.dueDate = "chequesFormDueBeforeIssue";
  }
  return errors;
}

/** The request body for a valid form. Empty optional text is sent as null. */
export function buildReceivedChequeBody(
  form: ReceivedChequeForm,
): ChequeCreate {
  const text = (value: string) => (value.trim() === "" ? null : value.trim());
  return {
    direction: "received",
    serial: form.serial.trim(),
    bank_code: form.bankCode.trim(),
    branch: text(form.branch),
    sayad_id: text(form.sayadId),
    drawer_party_id: form.drawerPartyId,
    money_account_id: form.depositAccountId,
    amount_minor_units: tomanToMinorUnits(parseTomanAmount(form.amountToman)),
    issue_date: form.issueDate,
    due_date: form.dueDate,
    note: text(form.note),
  };
}

/**
 * The message for a failed save, by the API code. Unknown codes return null
 * and the caller shows the generic save failure.
 */
export function saveErrorKey(error: unknown): MessageKey | null {
  switch (apiErrorCode(error)) {
    case "cheque_duplicate_sayad_id":
      return "chequesErrorDuplicateSayad";
    case "cheque_invalid_sayad_id":
      return "chequesFormSayadInvalid";
    case "cheque_invalid_dates":
      return "chequesFormDueBeforeIssue";
    default:
      return null;
  }
}
