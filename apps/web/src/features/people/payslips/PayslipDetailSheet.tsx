"use client";

import { Alert, AlertDescription, Button, Field, Input } from "@manovaspace/ui";
import { useEffect, useState } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { PriceValue } from "../../../components/PriceValue";
import ResponsiveSheet from "../../../components/Sheet";
import { ToneBadge } from "../../../components/ui";
import { useI18n } from "../../../lib/i18n";
import { minorUnitsToToman } from "../../../lib/payment-rules";
import { useCan } from "../../../shared/capabilities";
import { apiErrorMessageKey } from "../../../shared/errors";
import { usePayslipDetail, useUpdatePayslipNote } from "../api/payslips";
import {
  cashToPayMinorUnits,
  payslipErrorMessageKey,
  payslipLineKindLabelKey,
  payslipStatusLabelKey,
  payslipStatusTone,
} from "./model/payslip-helpers";
import { PayslipActionPanel } from "./PayslipActionPanel";
import { PayslipSettlementSection } from "./PayslipSettlementSection";

/** Sheet showing a server payslip's lines, advance settlement, note editor, and transitions. */
export function PayslipDetailSheet({
  payslipId,
  period,
  employeeName,
  onClose,
}: {
  payslipId: string | null;
  period: string;
  employeeName: string;
  onClose: () => void;
}) {
  if (payslipId === null) return null;
  return (
    <PayslipDetailBody
      payslipId={payslipId}
      period={period}
      employeeName={employeeName}
      onClose={onClose}
    />
  );
}

function PayslipDetailBody({
  payslipId,
  period,
  employeeName,
  onClose,
}: {
  payslipId: string;
  period: string;
  employeeName: string;
  onClose: () => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const can = useCan();
  const query = usePayslipDetail(payslipId);
  const detail = query.data;
  const noteMutation = useUpdatePayslipNote(payslipId, period);
  const [note, setNote] = useState("");
  const [noteError, setNoteError] = useState<string | null>(null);

  useEffect(() => {
    setNote(detail?.note ?? "");
    setNoteError(null);
  }, [detail?.id, detail?.note, detail?.version]);

  const canEditNote =
    detail?.status === "draft" &&
    (can("people.manage") || can("finance.entries.write"));

  const handleSaveNote = async () => {
    if (!detail) return;
    setNoteError(null);
    try {
      await noteMutation.mutateAsync({
        version: detail.version,
        note: note.trim() ? note.trim() : null,
      });
    } catch (err) {
      const key = payslipErrorMessageKey(err);
      setNoteError(key ? t(key) : t(apiErrorMessageKey(err)));
    }
  };

  return (
    <ResponsiveSheet
      open
      onClose={onClose}
      title={`${employeeName} · ${localizeDigits(period)}`}
    >
      {query.isLoading && (
        <p className="py-4 text-sm text-muted-foreground">
          {t("commonLoading")}
        </p>
      )}
      {query.isError && (
        <InlineLoadError
          message={t("payslipsLoadError")}
          onRetry={() => void query.refetch()}
        />
      )}
      {detail && (
        <div className="flex flex-col gap-4">
          <div className="flex items-center justify-between">
            <ToneBadge tone={payslipStatusTone(detail.status)}>
              {t(payslipStatusLabelKey(detail.status))}
            </ToneBadge>
            {detail.finance?.paid_at && (
              <span className="text-xs text-muted-foreground">
                {t("payslipsPaidAt")}:{" "}
                {localizeDigits(detail.finance.paid_at.slice(0, 10))}
              </span>
            )}
          </div>

          {detail.finance?.behind && (
            <Alert>
              <AlertDescription>{t("payslipsBehind")}</AlertDescription>
            </Alert>
          )}

          {detail.void_reason && (
            <Alert variant="destructive">
              <AlertDescription>
                {t("payslipsReasonLabel")}: {detail.void_reason}
              </AlertDescription>
            </Alert>
          )}

          <div className="grid grid-cols-2 gap-3 rounded-lg border border-border p-3 text-sm">
            <div>
              <div className="text-xs text-muted-foreground">
                {t("payslipsGross")}
              </div>
              <PriceValue
                amount={minorUnitsToToman(detail.gross_minor_units)}
                locale={locale}
              />
            </div>
            <div>
              <div className="text-xs text-muted-foreground">
                {t("payslipsDeductions")}
              </div>
              <PriceValue
                amount={minorUnitsToToman(detail.deduction_minor_units)}
                locale={locale}
              />
            </div>
            <div>
              <div className="text-xs text-muted-foreground">
                {t("payslipsNet")}
              </div>
              <PriceValue
                amount={minorUnitsToToman(detail.net_minor_units)}
                locale={locale}
              />
            </div>
            <div>
              <div className="text-xs text-muted-foreground">
                {t("payslipsAdvanceSettlement")}
              </div>
              <PriceValue
                amount={minorUnitsToToman(
                  detail.advance_settlement_minor_units,
                )}
                locale={locale}
              />
            </div>
            <div className="col-span-2 flex items-center justify-between border-t border-border pt-2">
              <span className="font-medium">{t("payslipsCashToPay")}</span>
              <PriceValue
                amount={minorUnitsToToman(
                  cashToPayMinorUnits(
                    detail.net_minor_units,
                    detail.advance_settlement_minor_units,
                  ),
                )}
                locale={locale}
              />
            </div>
          </div>

          <div className="flex flex-col gap-2">
            {detail.lines.length === 0 ? (
              <p className="text-sm text-muted-foreground">
                {t("payslipsNoLines")}
              </p>
            ) : (
              <ul className="divide-y divide-border rounded-lg border border-border">
                {detail.lines.map((line) => (
                  <li
                    key={`${line.position}-${line.code}`}
                    className="flex items-center justify-between px-3 py-2 text-sm"
                  >
                    <div>
                      <span className="font-medium">
                        {t(payslipLineKindLabelKey(line.kind))}
                      </span>
                      <span className="ms-2 text-xs text-muted-foreground">
                        {line.code}
                      </span>
                    </div>
                    <PriceValue
                      amount={minorUnitsToToman(line.amount_minor_units)}
                      locale={locale}
                    />
                  </li>
                ))}
              </ul>
            )}
          </div>

          {canEditNote ? (
            <div className="flex flex-col gap-2">
              <Field
                label={t("payslipsNoteLabel")}
                htmlFor="payslip-note"
                error={noteError ?? undefined}
              >
                <Input
                  id="payslip-note"
                  size="touch"
                  value={note}
                  onChange={(e) => setNote(e.target.value)}
                />
              </Field>
              <div>
                <Button
                  size="touch"
                  variant="outline"
                  disabled={noteMutation.isPending}
                  onClick={() => void handleSaveNote()}
                >
                  {t("payslipsSaveNote")}
                </Button>
              </div>
            </div>
          ) : (
            detail.note && (
              <p className="text-sm text-muted-foreground">
                {t("payslipsNoteLabel")}: {detail.note}
              </p>
            )
          )}

          {canEditNote && (
            <PayslipSettlementSection detail={detail} period={period} />
          )}

          <PayslipActionPanel detail={detail} period={period} />
        </div>
      )}
    </ResponsiveSheet>
  );
}
