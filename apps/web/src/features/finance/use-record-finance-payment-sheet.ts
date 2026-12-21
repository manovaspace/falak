import { apiErrorCode } from "@falak/core";
import type { Cheque, ClosedPaymentMethod } from "@falak/core/api/generated";
import {
  useCallback,
  useEffect,
  useMemo,
  useReducer,
  useRef,
  useState,
} from "react";
import type { EntityPickerOption } from "../../components/wizards/EntityPicker";
import { useI18n } from "../../lib/i18n";
import {
  applySpreadProposal,
  minorUnitsToToman,
  type SpreadDraftRow,
  sumAllocatedToman,
  unallocatedToman,
  validateFinancePaymentInput,
} from "../../lib/payment-rules";
import {
  canClose,
  canSubmit as canSubmitPhase,
  reduceSubmit,
  type SubmitEvent,
  type SubmitPhase,
} from "../../lib/submit-phase";
import { useCan } from "../../shared/capabilities";
import { apiErrorMessageKey } from "../../shared/errors";
import { useMoneyAccounts } from "./api/money-accounts";
import { usePartyLookup } from "./api/parties";
import { uploadPendingPaymentAttachments } from "./api/payment-attachments";
import {
  usePartyPaymentDetails,
  useRecordFinancePayment,
  useSpreadFinancePayment,
} from "./api/payments";
import { useProviders } from "./api/providers";
import { defaultPaymentMethodForAccountKind } from "./model/expense-wizard-form";

const IDLE_PHASE: SubmitPhase = { kind: "idle" };

/** State, queries and handlers of the record-payment sheet. */
export function useRecordFinancePaymentSheet({
  open,
  onOpenChange,
  onRecorded,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onRecorded?: (paymentId: string) => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const kitLocale = locale === "fa" ? "fa-IR" : "en-US";
  const can = useCan();
  const canReadParties = can("parties.names.read") || can("parties.read");

  const accountsQuery = useMoneyAccounts({
    includeInactive: false,
    enabled: open,
  });
  const partiesQuery = usePartyLookup({
    enabled: open && canReadParties,
  });
  const providersQuery = useProviders({ enabled: open });
  const spreadMutation = useSpreadFinancePayment();
  const recordMutation = useRecordFinancePayment();

  const [direction, setDirection] = useState<"in" | "out">("out");
  const [moneyAccountId, setMoneyAccountId] = useState("");
  const [counterpartyId, setCounterpartyId] = useState("");
  const [paymentDetailId, setPaymentDetailId] = useState("");
  const [amount, setAmount] = useState("");
  const [paidAt, setPaidAt] = useState(() => new Date().toISOString());
  const [method, setMethodState] =
    useState<ClosedPaymentMethod>("bank_transfer");
  const [selectedCheque, setSelectedCheque] = useState<Cheque | null>(null);
  const [reference, setReference] = useState("");
  const [note, setNote] = useState("");
  const [pendingFiles, setPendingFiles] = useState<File[]>([]);
  const [savedPaymentId, setSavedPaymentId] = useState<string | null>(null);
  const [spreadRows, setSpreadRows] = useState<SpreadDraftRow[]>([]);
  const [spreadLoaded, setSpreadLoaded] = useState(false);

  const [accountPickerOpen, setAccountPickerOpen] = useState(false);
  const [accountQuery, setAccountQuery] = useState("");
  const [counterpartyPickerOpen, setCounterpartyPickerOpen] = useState(false);
  const [counterpartyQuery, setCounterpartyQuery] = useState("");
  const [detailPickerOpen, setDetailPickerOpen] = useState(false);
  const [detailQuery, setDetailQuery] = useState("");

  const [phase, dispatch] = useReducer(reduceSubmit, IDLE_PHASE);
  const phaseRef = useRef<SubmitPhase>(IDLE_PHASE);
  const idempotencyKey = useRef("");
  const wasOpen = useRef(false);

  const send = useCallback((event: SubmitEvent) => {
    phaseRef.current = reduceSubmit(phaseRef.current, event);
    dispatch(event);
  }, []);

  const activeAccounts = useMemo(
    () => accountsQuery.data ?? [],
    [accountsQuery.data],
  );
  const detailsQuery = usePartyPaymentDetails(
    counterpartyId,
    open && Boolean(counterpartyId),
  );
  const activeDetails = useMemo(
    () => (detailsQuery.data ?? []).filter((d) => d.is_active),
    [detailsQuery.data],
  );

  useEffect(() => {
    if (!open) {
      wasOpen.current = false;
      return;
    }
    if (wasOpen.current) return;
    wasOpen.current = true;
    send({ type: "reset" });
    if (phaseRef.current.kind === "submitting") return;
    setDirection("out");
    setMoneyAccountId("");
    setCounterpartyId("");
    setPaymentDetailId("");
    setAmount("");
    setPaidAt(new Date().toISOString());
    setMethodState("bank_transfer");
    setSelectedCheque(null);
    setReference("");
    setNote("");
    setPendingFiles([]);
    setSavedPaymentId(null);
    setSpreadRows([]);
    setSpreadLoaded(false);
    idempotencyKey.current = crypto.randomUUID();
  }, [open, send]);

  useEffect(() => {
    if (
      !open ||
      moneyAccountId ||
      activeAccounts.length !== 1 ||
      !activeAccounts[0]
    ) {
      return;
    }
    setMoneyAccountId(activeAccounts[0].id);
  }, [open, moneyAccountId, activeAccounts]);

  const counterpartyOptions = useMemo<EntityPickerOption[]>(() => {
    const rows: EntityPickerOption[] = [];
    const seen = new Set<string>();
    for (const party of partiesQuery.parties) {
      seen.add(party.id);
      rows.push({ id: party.id, label: party.displayName, icon: "users" });
    }
    for (const provider of providersQuery.data ?? []) {
      if (seen.has(provider.id)) continue;
      rows.push({
        id: provider.id,
        label: provider.name,
        description: provider.phone
          ? localizeDigits(provider.phone)
          : undefined,
        icon: "users",
      });
    }
    return rows;
  }, [partiesQuery.parties, providersQuery.data, localizeDigits]);

  const parsedAmount = Number(amount || "0");
  const allocatedSum = sumAllocatedToman(
    spreadRows.map((row) => ({ amount: row.allocatedToman })),
  );
  const unallocatedSum = unallocatedToman(
    parsedAmount,
    spreadRows.map((row) => ({ amount: row.allocatedToman })),
  );

  const validation = validateFinancePaymentInput({
    direction,
    moneyAccountId,
    amount: parsedAmount,
    paidAt,
    method,
    allocations: spreadRows.map((row) => ({
      entryId: row.entryId,
      amount: row.allocatedToman,
      remainingToman: row.remainingToman,
    })),
  });
  const setMethod = useCallback((next: ClosedPaymentMethod) => {
    setMethodState(next);
    if (next !== "cheque") {
      setSelectedCheque(null);
    }
  }, []);

  const selectCheque = useCallback((cheque: Cheque) => {
    setSelectedCheque(cheque);
    setAmount(String(minorUnitsToToman(cheque.amount_minor_units)));
    if (cheque.money_account_id) {
      setMoneyAccountId(cheque.money_account_id);
    }
    setSpreadRows([]);
    setSpreadLoaded(false);
  }, []);

  const selectMoneyAccount = useCallback(
    (id: string) => {
      setMoneyAccountId(id);
      const account = activeAccounts.find((item) => item.id === id);
      if (account && method !== "cheque") {
        setMethodState(defaultPaymentMethodForAccountKind(account.kind));
      }
    },
    [activeAccounts, method],
  );

  const canSubmit =
    canSubmitPhase(phase) &&
    (savedPaymentId !== null
      ? pendingFiles.length > 0
      : Object.keys(validation).length === 0 &&
        (method !== "cheque" || selectedCheque !== null));

  async function runSpreadPreview() {
    if (!counterpartyId || parsedAmount <= 0) return;
    try {
      const result = await spreadMutation.mutateAsync({
        direction,
        counterparty_party_id: counterpartyId,
        amount: String(parsedAmount),
      });
      setSpreadRows(applySpreadProposal(result));
      setSpreadLoaded(true);
    } catch (failure) {
      send({ type: "failed", error: t(apiErrorMessageKey(failure)) });
    }
  }

  function updateRowAllocation(entryId: string, rawDigits: string) {
    const val = Math.max(0, Number(rawDigits || "0"));
    setSpreadRows((prev) =>
      prev.map((row) =>
        row.entryId === entryId ? { ...row, allocatedToman: val } : row,
      ),
    );
    send({ type: "edited" });
  }

  function requestClose() {
    if (canClose(phaseRef.current)) onOpenChange(false);
  }

  async function uploadQueuedFiles(paymentId: string) {
    const failed = await uploadPendingPaymentAttachments(
      paymentId,
      pendingFiles,
    );
    if (failed.length > 0) {
      setPendingFiles(failed);
      send({ type: "failed", error: t("paymentSavedAttachFailed") });
      return;
    }
    setPendingFiles([]);
    send({ type: "succeeded" });
    onOpenChange(false);
    onRecorded?.(paymentId);
  }

  async function handleSubmit() {
    if (!canSubmit || !canSubmitPhase(phaseRef.current)) return;
    send({ type: "submit" });
    if (savedPaymentId) {
      await uploadQueuedFiles(savedPaymentId);
      return;
    }
    try {
      const allocations = spreadRows
        .filter((row) => row.allocatedToman > 0)
        .map((row) => ({
          entry_id: row.entryId,
          amount: String(row.allocatedToman),
        }));
      const created = await recordMutation.mutateAsync({
        direction,
        money_account_id: moneyAccountId,
        amount: String(parsedAmount),
        paid_at: paidAt,
        method,
        ...(method === "cheque" && selectedCheque
          ? { cheque_id: selectedCheque.id }
          : {}),
        ...(counterpartyId ? { counterparty_party_id: counterpartyId } : {}),
        ...(paymentDetailId ? { payment_detail_id: paymentDetailId } : {}),
        ...(reference.trim() ? { reference: reference.trim() } : {}),
        ...(note.trim() ? { note: note.trim() } : {}),
        idempotency_key: idempotencyKey.current,
        ...(allocations.length > 0 ? { allocations } : {}),
      });
      if (pendingFiles.length > 0) {
        setSavedPaymentId(created.id);
        await uploadQueuedFiles(created.id);
        return;
      }
      send({ type: "succeeded" });
      onOpenChange(false);
      onRecorded?.(created.id);
    } catch (failure) {
      const code = apiErrorCode(failure);
      send({
        type: "failed",
        error: t(
          code === "payment_exceeds_remaining"
            ? "paymentAllocationExceedsRemaining"
            : code === "expense_version_conflict"
              ? "paymentConflict"
              : apiErrorMessageKey(failure),
        ),
      });
    }
  }

  const error = phase.kind === "failed" ? phase.error : null;

  return {
    t,
    locale,
    localizeDigits,
    kitLocale,
    canReadParties,
    accountsQuery,
    partiesQuery,
    providersQuery,
    detailsQuery,
    spreadMutation,
    direction,
    setDirection,
    moneyAccountId,
    setMoneyAccountId: selectMoneyAccount,
    counterpartyId,
    setCounterpartyId,
    paymentDetailId,
    setPaymentDetailId,
    amount,
    setAmount,
    paidAt,
    setPaidAt,
    method,
    setMethod,
    selectedCheque,
    selectCheque,
    reference,
    setReference,
    note,
    setNote,
    pendingFiles,
    setPendingFiles,
    savedPaymentId,
    spreadRows,
    setSpreadRows,
    spreadLoaded,
    setSpreadLoaded,
    accountPickerOpen,
    setAccountPickerOpen,
    accountQuery,
    setAccountQuery,
    counterpartyPickerOpen,
    setCounterpartyPickerOpen,
    counterpartyQuery,
    setCounterpartyQuery,
    detailPickerOpen,
    setDetailPickerOpen,
    detailQuery,
    setDetailQuery,
    phase,
    send,
    canSubmit,
    activeAccounts,
    counterpartyOptions,
    activeDetails,
    parsedAmount,
    allocatedSum,
    unallocatedSum,
    validation,
    error,
    runSpreadPreview,
    updateRowAllocation,
    requestClose,
    handleSubmit,
  };
}

export type RecordFinancePaymentState = ReturnType<
  typeof useRecordFinancePaymentSheet
>;
