"use client";

import type { Cheque, ChequeTransitionInput } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  Button,
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  Field,
  FieldMessage,
  Input,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { Textarea } from "@manovaspace/ui/experimental";
import { useEffect, useState } from "react";
import { useI18n } from "../../../lib/i18n";
import { useCan } from "../../../shared/capabilities";
import { useMoneyAccounts } from "../api/money-accounts";
import { usePartyOptions } from "../api/parties";
import {
  useReverseBounceCheque,
  useTransitionCheque,
  useUpdateChequeFollowUp,
} from "./api/cheques";
import {
  type BounceFormState,
  buildBouncePayload,
  ChequeBounceFields,
  createInitialBounceState,
} from "./ChequeBounceFields";
import {
  buildTransferSupplierPayment,
  ChequeTransferPaymentFields,
  createInitialTransferPaymentState,
  type TransferPaymentFormState,
} from "./ChequeTransferPaymentFields";
import { actionLabelKey } from "./model/actions";
import {
  isValidSayad16,
  normalizeDigits,
  transitionErrorKey,
} from "./model/transitions";

export type ChequeTransitionDialogProps = {
  cheque: Cheque | null;
  kind: string | null;
  onClose: () => void;
};

/** Transition, follow-up, and owner reverse-bounce dialogs for a single cheque. */
export function ChequeTransitionDialog({
  cheque,
  kind,
  onClose,
}: ChequeTransitionDialogProps) {
  const { t } = useI18n();
  const can = useCan();
  const [sayadId, setSayadId] = useState("");
  const [reason, setReason] = useState("");
  const [depositAccountId, setDepositAccountId] = useState("");
  const [transferPartyId, setTransferPartyId] = useState("");
  const [transferPayment, setTransferPayment] =
    useState<TransferPaymentFormState>(createInitialTransferPaymentState);
  const [bounce, setBounce] = useState<BounceFormState>(() =>
    createInitialBounceState(cheque),
  );
  const [fieldError, setFieldError] = useState<string | null>(null);
  const [submitError, setSubmitError] = useState<string | null>(null);

  const accounts = useMoneyAccounts({ enabled: kind === "deposit" });
  const parties = usePartyOptions({ enabled: kind === "transfer" });
  const transition = useTransitionCheque(cheque?.id ?? "");
  const reverseBounce = useReverseBounceCheque(cheque?.id ?? "");
  const followUp = useUpdateChequeFollowUp(cheque?.id ?? "");

  useEffect(() => {
    if (!kind || !cheque) return;
    setSayadId(cheque.sayad_id ?? "");
    setReason("");
    setDepositAccountId(cheque.money_account_id ?? "");
    setTransferPartyId("");
    setTransferPayment(createInitialTransferPaymentState());
    setBounce(createInitialBounceState(cheque));
    setFieldError(null);
    setSubmitError(null);
  }, [kind, cheque]);

  if (!cheque || !kind) return null;

  const isPending =
    transition.isPending || reverseBounce.isPending || followUp.isPending;
  const canAttachTransferPayment =
    kind === "transfer" &&
    cheque.direction === "received" &&
    can("finance.payments.record");
  const needsReason =
    kind === "cancel" ||
    kind === "return" ||
    kind === "bounce" ||
    kind === "reverse_bounce";

  const titleKey =
    kind === "follow_up"
      ? "chequesActionFollowUp"
      : (actionLabelKey(cheque.direction, kind) ?? "chequesTitle");

  async function handleSubmit() {
    if (!cheque || !kind || isPending) return;
    setFieldError(null);
    setSubmitError(null);

    if (kind === "register") {
      if (!normalizeDigits(sayadId)) {
        setFieldError(t("chequesSayadRequired"));
        return;
      }
      if (!isValidSayad16(sayadId)) {
        setFieldError(t("chequesFormSayadInvalid"));
        return;
      }
    }
    if (needsReason && !reason.trim()) {
      setFieldError(t("chequesReasonRequired"));
      return;
    }

    try {
      if (kind === "follow_up") {
        await followUp.mutateAsync({
          follow_up_note: bounce.followUpNote.trim() || null,
          follow_up_on: bounce.followUpOn || null,
          non_payment_certificate_attachment_id: bounce.certificateId || null,
          expected_version: cheque.version,
        });
      } else if (kind === "reverse_bounce") {
        await reverseBounce.mutateAsync({
          reason: reason.trim(),
          expected_version: cheque.version,
          ...buildBouncePayload(bounce),
        });
      } else {
        const supplierPayment = canAttachTransferPayment
          ? buildTransferSupplierPayment(
              cheque,
              transferPayment,
              transferPartyId,
            )
          : undefined;
        const body: ChequeTransitionInput = {
          kind: kind as ChequeTransitionInput["kind"],
          expected_version: cheque.version,
          ...(kind === "register"
            ? { sayad_id: normalizeDigits(sayadId) }
            : {}),
          ...(kind === "deposit" && depositAccountId
            ? { money_account_id: depositAccountId }
            : {}),
          ...(kind === "transfer" && transferPartyId
            ? { party_id: transferPartyId }
            : {}),
          ...(supplierPayment ? { supplier_payment: supplierPayment } : {}),
          ...(needsReason ? { reason: reason.trim() } : {}),
          ...(kind === "bounce" ? buildBouncePayload(bounce) : {}),
        };
        await transition.mutateAsync(body);
      }
      onClose();
    } catch (err) {
      setSubmitError(t(transitionErrorKey(err)));
    }
  }

  const formBody = (
    <div className="flex flex-col gap-3">
      {submitError && (
        <Alert variant="destructive">
          <AlertDescription>{submitError}</AlertDescription>
        </Alert>
      )}

      {kind === "register" && (
        <Field
          label={t("chequesFormSayadId")}
          htmlFor="transition-sayad"
          required
        >
          <Input
            id="transition-sayad"
            dir="ltr"
            inputMode="numeric"
            maxLength={16}
            value={sayadId}
            placeholder={t("chequesSayadPlaceholder")}
            onChange={(e) => {
              setSayadId(e.target.value);
              setFieldError(null);
            }}
          />
          {fieldError && (
            <FieldMessage variant="error">{fieldError}</FieldMessage>
          )}
        </Field>
      )}

      {(kind === "deliver" || kind === "confirm" || kind === "clear") && (
        <p className="m-0 text-sm text-muted-foreground">
          {t("chequesTransitionConfirmBody")}
        </p>
      )}

      {kind === "deposit" && (
        <Field label={t("chequesDepositAccount")}>
          <Select
            value={depositAccountId || "__none__"}
            onValueChange={(v) =>
              setDepositAccountId(v === "__none__" ? "" : v)
            }
          >
            <SelectTrigger>
              <SelectValue
                placeholder={t("chequesDepositAccountPlaceholder")}
              />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="__none__">—</SelectItem>
              {(accounts.data ?? []).map((acc) => (
                <SelectItem key={acc.id} value={acc.id}>
                  {acc.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </Field>
      )}

      {kind === "transfer" && (
        <>
          <Field label={t("chequesTransferParty")}>
            <Select
              value={transferPartyId || "__none__"}
              onValueChange={(v) =>
                setTransferPartyId(v === "__none__" ? "" : v)
              }
            >
              <SelectTrigger>
                <SelectValue
                  placeholder={t("chequesTransferPartyPlaceholder")}
                />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="__none__">—</SelectItem>
                {(parties.parties ?? []).map((p) => (
                  <SelectItem key={p.id} value={p.id}>
                    {p.displayName}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
          {canAttachTransferPayment && (
            <ChequeTransferPaymentFields
              state={transferPayment}
              onChange={(patch) =>
                setTransferPayment((prev) => ({ ...prev, ...patch }))
              }
            />
          )}
        </>
      )}

      {needsReason && (
        <Field
          label={t("chequesReasonLabel")}
          htmlFor="transition-reason"
          required
        >
          <Textarea
            id="transition-reason"
            rows={3}
            maxLength={1000}
            value={reason}
            placeholder={t("chequesReasonPlaceholder")}
            onChange={(e) => {
              setReason(e.target.value);
              setFieldError(null);
            }}
          />
          {fieldError && (
            <FieldMessage variant="error">{fieldError}</FieldMessage>
          )}
        </Field>
      )}

      {(kind === "bounce" ||
        kind === "reverse_bounce" ||
        kind === "follow_up") && (
        <ChequeBounceFields
          cheque={cheque}
          state={bounce}
          followUpOnly={kind === "follow_up"}
          onChange={(patch) => setBounce((prev) => ({ ...prev, ...patch }))}
        />
      )}
    </div>
  );

  if (kind === "reverse_bounce") {
    return (
      <AlertDialog
        open
        onOpenChange={(open) => {
          if (!open && !isPending) onClose();
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {t("chequesReverseBounceTitle")}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {t("chequesReverseBounceWarning")}
            </AlertDialogDescription>
          </AlertDialogHeader>
          {formBody}
          <AlertDialogFooter>
            <AlertDialogCancel disabled={isPending} onClick={onClose}>
              {t("cancel")}
            </AlertDialogCancel>
            <AlertDialogAction
              disabled={isPending}
              onClick={(e) => {
                e.preventDefault();
                void handleSubmit();
              }}
            >
              {t("chequesReverseBounceConfirm")}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    );
  }

  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open && !isPending) onClose();
      }}
    >
      <DialogContent className="max-w-lg">
        <DialogHeader>
          <DialogTitle>{t(titleKey)}</DialogTitle>
        </DialogHeader>
        {formBody}
        <DialogFooter>
          <Button
            type="button"
            variant="secondary"
            disabled={isPending}
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            disabled={isPending}
            onClick={() => void handleSubmit()}
          >
            {t(titleKey)}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
