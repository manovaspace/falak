import type {
  ChequeDirection,
  GuaranteeCreate,
  GuaranteeReason,
  GuaranteeStatus,
} from "@falak/core/api/generated";
import type { MessageKey } from "../../../../../lib/i18n/messages";

export type GuaranteeForm = {
  direction: ChequeDirection | "";
  partyId: string;
  reason: GuaranteeReason | "";
  expectedReturnOn: string;
  serial: string;
  bankCode: string;
  branch: string;
  sayadId: string;
  amountToman: string;
  issueDate: string;
  dueDate: string;
  moneyAccountId: string;
  note: string;
};

export const EMPTY_GUARANTEE_FORM: GuaranteeForm = {
  direction: "",
  partyId: "",
  reason: "",
  expectedReturnOn: "",
  serial: "",
  bankCode: "",
  branch: "",
  sayadId: "",
  amountToman: "",
  issueDate: "",
  dueDate: "",
  moneyAccountId: "",
  note: "",
};

export type GuaranteeFormErrors = Partial<
  Record<keyof GuaranteeForm, MessageKey>
>;

export function normalizeDigits(raw: string): string {
  return raw
    .replace(/[\u06F0-\u06F9]/g, (d) => String(d.charCodeAt(0) - 0x06f0))
    .replace(/[\u0660-\u0669]/g, (d) => String(d.charCodeAt(0) - 0x0660))
    .trim();
}

export function validateGuaranteeForm(
  form: GuaranteeForm,
): GuaranteeFormErrors {
  const errors: GuaranteeFormErrors = {};
  if (!form.direction) errors.direction = "guaranteesRequiredField";
  if (!form.partyId) errors.partyId = "guaranteesRequiredField";
  if (!form.reason) errors.reason = "guaranteesRequiredField";
  if (!form.expectedReturnOn) {
    errors.expectedReturnOn = "guaranteesRequiredField";
  }
  if (!form.serial.trim()) errors.serial = "guaranteesRequiredField";
  if (!form.bankCode.trim()) errors.bankCode = "guaranteesRequiredField";

  const sayad = normalizeDigits(form.sayadId);
  if (sayad && !/^\d{16}$/.test(sayad)) {
    errors.sayadId = "guaranteesSayadInvalid";
  }

  const amount = Number(normalizeDigits(form.amountToman || "0"));
  if (!Number.isFinite(amount) || amount <= 0) {
    errors.amountToman = "guaranteesAmountRequired";
  }

  if (form.issueDate && form.dueDate && form.dueDate < form.issueDate) {
    errors.dueDate = "guaranteesDueBeforeIssue";
  }
  return errors;
}

export function buildGuaranteeCreateBody(form: GuaranteeForm): GuaranteeCreate {
  const sayad = normalizeDigits(form.sayadId);
  const amount = Number(normalizeDigits(form.amountToman));
  return {
    direction: form.direction as ChequeDirection,
    party_id: form.partyId,
    reason: form.reason as GuaranteeReason,
    expected_return_on: form.expectedReturnOn,
    serial: form.serial.trim(),
    bank_code: form.bankCode.trim(),
    branch: form.branch.trim() || null,
    sayad_id: sayad || null,
    amount_minor_units: Math.round(amount * 10),
    issue_date: form.issueDate || null,
    due_date: form.dueDate || null,
    money_account_id: form.moneyAccountId || null,
    note: form.note.trim() || null,
  };
}

export function guaranteeReasonLabelKey(reason: GuaranteeReason): MessageKey {
  if (reason === "rent_deposit") return "guaranteesReasonRentDeposit";
  if (reason === "employment") return "guaranteesReasonEmployment";
  return "guaranteesReasonContract";
}

export function guaranteeStatusLabelKey(status: GuaranteeStatus): MessageKey {
  if (status === "held") return "guaranteesStatusHeld";
  if (status === "returned") return "guaranteesStatusReturned";
  return "guaranteesStatusEnforced";
}

export function guaranteeStatusTone(
  status: GuaranteeStatus,
): "neutral" | "success" | "danger" {
  if (status === "held") return "neutral";
  if (status === "returned") return "success";
  return "danger";
}
