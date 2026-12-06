"use client";

import { apiErrorCode } from "@falak/core";
import type { ClosedPaymentMethod } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  AmountInput,
  Badge,
  Button,
  Field,
  FieldMessage,
  Input,
  SegmentedControl,
} from "@manovaspace/ui";
import {
  PickerTrigger,
  Textarea,
  WheelDateTimePicker,
} from "@manovaspace/ui/experimental";
import {
  useCallback,
  useEffect,
  useMemo,
  useReducer,
  useRef,
  useState,
} from "react";
import Icon from "../../components/Icon";
import { LoadingSpinner } from "../../components/loading/LoadingSpinner";
import { PriceValue } from "../../components/PriceValue";
import ResponsiveSheet from "../../components/Sheet";
import {
  type EntityPickerOption,
  EntityPickerSheet,
} from "../../components/wizards/EntityPicker";
import { usePermissions } from "../../lib/auth";
import { useMoneyAccounts } from "../../lib/data/money-accounts";
import { usePartyOptions } from "../../lib/data/parties";
import {
  usePartyPaymentDetails,
  useRecordFinancePayment,
  useSpreadFinancePayment,
} from "../../lib/data/payments";
import { useProviders } from "../../lib/data/providers";
import {
  formatExpenseDate,
  paymentMethodLabelKeys,
} from "../../lib/expense-payments";
import { useI18n } from "../../lib/i18n";
import {
  applySpreadProposal,
  CLOSED_PAYMENT_METHODS,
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
import { apiErrorMessageKey } from "../../shared/errors";

const IDLE_PHASE: SubmitPhase = { kind: "idle" };

export function RecordFinancePaymentSheet({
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
  const permissions = usePermissions();
  const canReadParties = permissions.has("parties.read");

  const accountsQuery = useMoneyAccounts({
    includeInactive: false,
    enabled: open,
  });
  const partiesQuery = usePartyOptions({
    includeInactive: false,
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
  const [method, setMethod] = useState<ClosedPaymentMethod>("bank_transfer");
  const [reference, setReference] = useState("");
  const [note, setNote] = useState("");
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
    setMethod("bank_transfer");
    setReference("");
    setNote("");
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
  const canSubmit =
    canSubmitPhase(phase) && Object.keys(validation).length === 0;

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

  async function handleSubmit() {
    if (!canSubmit || !canSubmitPhase(phaseRef.current)) return;
    send({ type: "submit" });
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
        ...(counterpartyId ? { counterparty_party_id: counterpartyId } : {}),
        ...(paymentDetailId ? { payment_detail_id: paymentDetailId } : {}),
        ...(reference.trim() ? { reference: reference.trim() } : {}),
        ...(note.trim() ? { note: note.trim() } : {}),
        idempotency_key: idempotencyKey.current,
        ...(allocations.length > 0 ? { allocations } : {}),
      });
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

  return (
    <ResponsiveSheet
      variant="full"
      title={t("recordStandalonePayment")}
      open={open}
      onClose={requestClose}
      footer={
        <>
          <Button
            type="button"
            variant="secondary"
            disabled={!canClose(phase)}
            onClick={requestClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            disabled={!canSubmit}
            aria-busy={phase.kind === "submitting" || undefined}
            onClick={() => void handleSubmit()}
          >
            {phase.kind === "submitting" && (
              <LoadingSpinner size="sm" tone="inverse" />
            )}
            <span>{t("recordStandalonePayment")}</span>
          </Button>
        </>
      }
    >
      <div className="space-y-4">
        <Field label={t("paymentDirectionLabel")}>
          <SegmentedControl
            size="lg"
            aria-label={t("paymentDirectionLabel")}
            value={direction}
            onChange={(val) => {
              const next = val === "in" ? "in" : "out";
              setDirection(next);
              setSpreadRows([]);
              setSpreadLoaded(false);
            }}
            options={[
              { value: "out", label: t("paymentDirectionOut") },
              { value: "in", label: t("paymentDirectionIn") },
            ]}
          />
        </Field>

        <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-2">
          <Field
            label={t("amount")}
            htmlFor="standalone-payment-amount"
            required
          >
            <AmountInput
              id="standalone-payment-amount"
              mode="digits"
              value={amount}
              onValueChange={(v) => {
                setAmount(v);
                send({ type: "edited" });
              }}
              unit={t("toman")}
              locale={kitLocale}
              words={false}
              size="touch"
              placeholder={localizeDigits("0")}
              aria-required="true"
            />
          </Field>

          <Field
            label={t("expenseAccount")}
            htmlFor="standalone-payment-account"
            required
          >
            <PickerTrigger
              id="standalone-payment-account"
              size="touch"
              icon={<Icon name="wallet" className="size-3" />}
              label={activeAccounts.find((a) => a.id === moneyAccountId)?.label}
              placeholder={t("selectAccount")}
              changeLabel={t("change")}
              aria-required="true"
              onClick={() => {
                setAccountQuery("");
                setAccountPickerOpen(true);
              }}
            />
          </Field>
        </div>

        <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-2">
          <Field
            label={t("paymentCounterparty")}
            htmlFor="standalone-payment-counterparty"
          >
            <PickerTrigger
              id="standalone-payment-counterparty"
              size="touch"
              icon={<Icon name="users" className="size-3" />}
              label={
                counterpartyOptions.find((p) => p.id === counterpartyId)?.label
              }
              placeholder={t("selectCounterparty")}
              changeLabel={t("change")}
              onClick={() => {
                setCounterpartyQuery("");
                setCounterpartyPickerOpen(true);
              }}
            />
          </Field>

          <Field label={t("paymentDate")}>
            <WheelDateTimePicker
              placeholder={t("paymentDate")}
              value={paidAt}
              onValueChange={(next) => {
                if (next) setPaidAt(next);
              }}
              locale={locale}
              timeZone="Asia/Tehran"
              size="touch"
              className="w-full"
            />
          </Field>
        </div>

        {counterpartyId && activeDetails.length > 0 && (
          <Field
            label={t("paymentDetailLabel")}
            htmlFor="standalone-payment-detail"
          >
            <PickerTrigger
              id="standalone-payment-detail"
              size="touch"
              icon={<Icon name="wallet" className="size-3" />}
              label={(() => {
                const det = activeDetails.find((d) => d.id === paymentDetailId);
                return det
                  ? `${det.value}${det.holder_name ? ` · ${det.holder_name}` : ""}`
                  : undefined;
              })()}
              placeholder={t("noPaymentDetail")}
              changeLabel={t("change")}
              onClick={() => {
                setDetailQuery("");
                setDetailPickerOpen(true);
              }}
            />
          </Field>
        )}

        <fieldset className="flex flex-col gap-1.5 border-0 p-0 m-0">
          <legend className="mb-1.5 p-0 text-xs font-semibold text-foreground">
            {t("paymentMethod")}
          </legend>
          <div className="flex flex-wrap items-center gap-1.5">
            {CLOSED_PAYMENT_METHODS.map((option) => (
              <Button
                key={option}
                type="button"
                variant={method === option ? "default" : "secondary"}
                size="touch"
                aria-pressed={method === option}
                onClick={() => setMethod(option)}
              >
                {t(paymentMethodLabelKeys[option])}
              </Button>
            ))}
          </div>
        </fieldset>

        {counterpartyId && (
          <section className="space-y-3 rounded-xl border border-border bg-muted/30 p-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <h3 className="m-0 text-xs font-semibold text-foreground">
                {t("spreadBillsTitle")}
              </h3>
              <Button
                type="button"
                variant="outline"
                size="touch"
                disabled={parsedAmount <= 0 || spreadMutation.isPending}
                onClick={() => void runSpreadPreview()}
              >
                <Icon name="sort" className="size-4" />
                <span>{t("spreadBillsAction")}</span>
              </Button>
            </div>

            {spreadLoaded && spreadRows.length === 0 && (
              <p className="m-0 text-xs text-muted-foreground">
                {t("spreadBillsEmpty")}
              </p>
            )}

            {spreadRows.length > 0 && (
              <div className="space-y-2.5">
                {spreadRows.map((row) => (
                  <div
                    key={row.entryId}
                    className="rounded-lg border border-border bg-card p-3 space-y-2"
                  >
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div className="min-w-0">
                        <p className="m-0 text-xs font-semibold text-foreground truncate">
                          {row.title ||
                            (locale === "fa"
                              ? row.categoryNameFa
                              : row.categoryNameEn) ||
                            row.entryId}
                        </p>
                        <p className="m-0 text-xs text-muted-foreground tabular-nums">
                          {formatExpenseDate(row.occurredAt, locale)} ·{" "}
                          {t("billRemainingLabel")}:{" "}
                          <PriceValue
                            amount={row.remainingToman}
                            locale={locale}
                          />{" "}
                          {t("toman")}
                        </p>
                      </div>
                      <Badge variant="outline">
                        <PriceValue amount={row.totalToman} locale={locale} />
                      </Badge>
                    </div>
                    <Field label={t("paymentAmount")}>
                      <AmountInput
                        mode="digits"
                        value={
                          row.allocatedToman > 0
                            ? String(row.allocatedToman)
                            : ""
                        }
                        onValueChange={(v) =>
                          updateRowAllocation(row.entryId, v)
                        }
                        unit={t("toman")}
                        locale={kitLocale}
                        words={false}
                        size="touch"
                        placeholder={localizeDigits("0")}
                      />
                    </Field>
                  </div>
                ))}
              </div>
            )}

            {parsedAmount > 0 && (
              <div className="flex flex-wrap items-center justify-between gap-2 border-t border-border pt-2 text-xs">
                <span className="text-muted-foreground tabular-nums">
                  {t("spreadAllocatedSummary")}:{" "}
                  <PriceValue amount={allocatedSum} locale={locale} />{" "}
                  {t("toman")}
                </span>
                <span className="font-semibold text-foreground tabular-nums">
                  {t("unallocatedPrepaymentHint")}:{" "}
                  <PriceValue amount={unallocatedSum} locale={locale} />{" "}
                  {t("toman")}
                </span>
              </div>
            )}
          </section>
        )}

        {validation.allocations && (
          <FieldMessage variant="error">
            {t(validation.allocations)}
          </FieldMessage>
        )}

        <Field label={t("paymentReference")} htmlFor="standalone-payment-ref">
          <Input
            id="standalone-payment-ref"
            size="touch"
            value={reference}
            onChange={(e) => setReference(e.target.value)}
            placeholder={t("paymentReferencePlaceholder")}
          />
        </Field>

        <Field label={t("paymentNote")} htmlFor="standalone-payment-note">
          <Textarea
            id="standalone-payment-note"
            rows={2}
            value={note}
            onChange={(e) => setNote(e.target.value)}
            placeholder={t("paymentNotePlaceholder")}
          />
        </Field>

        {error && (
          <Alert variant="destructive" role="alert">
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}
      </div>

      <EntityPickerSheet
        open={accountPickerOpen}
        onClose={() => setAccountPickerOpen(false)}
        title={t("expenseAccount")}
        searchPlaceholder={t("searchFinanceAccounts")}
        query={accountQuery}
        onQueryChange={setAccountQuery}
        options={activeAccounts
          .filter((a) =>
            `${a.label} ${a.bankName ?? ""}`
              .toLowerCase()
              .includes(accountQuery.trim().toLowerCase()),
          )
          .map((a) => ({
            id: a.id,
            label: a.label,
            description: a.bankName,
            icon: "wallet",
          }))}
        isLoading={accountsQuery.isPending}
        isError={accountsQuery.isError}
        onRetry={() => void accountsQuery.refetch()}
        selectedId={moneyAccountId || null}
        onSelect={(id) => {
          setMoneyAccountId(id ?? "");
          setAccountPickerOpen(false);
        }}
      />

      <EntityPickerSheet
        open={counterpartyPickerOpen}
        onClose={() => setCounterpartyPickerOpen(false)}
        title={t("paymentCounterparty")}
        searchPlaceholder={t("searchProviders")}
        query={counterpartyQuery}
        onQueryChange={setCounterpartyQuery}
        options={counterpartyOptions.filter((opt) =>
          `${opt.label} ${opt.description ?? ""}`
            .toLowerCase()
            .includes(counterpartyQuery.trim().toLowerCase()),
        )}
        isLoading={
          (canReadParties && partiesQuery.isPending) || providersQuery.isPending
        }
        isError={false}
        onRetry={() => {
          void providersQuery.refetch();
          if (canReadParties) void partiesQuery.refetch();
        }}
        selectedId={counterpartyId || null}
        onSelect={(id) => {
          setCounterpartyId(id ?? "");
          setPaymentDetailId("");
          setSpreadRows([]);
          setSpreadLoaded(false);
          setCounterpartyPickerOpen(false);
        }}
        noneOption={{ label: t("noCounterparty") }}
      />

      <EntityPickerSheet
        open={detailPickerOpen}
        onClose={() => setDetailPickerOpen(false)}
        title={t("paymentDetailLabel")}
        searchPlaceholder={t("search")}
        query={detailQuery}
        onQueryChange={setDetailQuery}
        options={activeDetails
          .filter((d) =>
            `${d.value} ${d.holder_name ?? ""}`
              .toLowerCase()
              .includes(detailQuery.trim().toLowerCase()),
          )
          .map((d) => ({
            id: d.id,
            label: d.value,
            description: d.holder_name,
            icon: "wallet",
          }))}
        isLoading={detailsQuery.isPending}
        isError={detailsQuery.isError}
        onRetry={() => void detailsQuery.refetch()}
        selectedId={paymentDetailId || null}
        onSelect={(id) => {
          setPaymentDetailId(id ?? "");
          setDetailPickerOpen(false);
        }}
        noneOption={{ label: t("noPaymentDetail") }}
      />
    </ResponsiveSheet>
  );
}
