"use client";

import { apiErrorCode } from "@falak/core";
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
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  Field,
} from "@manovaspace/ui";
import { Textarea } from "@manovaspace/ui/experimental";
import { useState } from "react";
import { InlineLoadError } from "../../../../components/InlineLoadError";
import { PriceValue } from "../../../../components/PriceValue";
import ResponsiveSheet from "../../../../components/Sheet";
import { ToneBadge } from "../../../../components/ui";
import { useI18n } from "../../../../lib/i18n";
import { isNotFound } from "../../../../shared/errors";
import { formatChequeDate } from "../model/format";
import { useGuaranteeDetail, useTransitionGuarantee } from "./api/guarantees";
import {
  guaranteeReasonLabelKey,
  guaranteeStatusLabelKey,
  guaranteeStatusTone,
} from "./model/guarantee-helpers";

export type GuaranteeDetailSheetProps = {
  guaranteeId: string | null;
  onClose: () => void;
};

/** Detail sheet for a guarantee cheque, with `return` and `enforce` AlertDialogs from `allowed_actions`. */
export function GuaranteeDetailSheet({
  guaranteeId,
  onClose,
}: GuaranteeDetailSheetProps) {
  const { locale, t, localizeDigits } = useI18n();
  const detail = useGuaranteeDetail(guaranteeId);
  const transition = useTransitionGuarantee(guaranteeId ?? "");
  const [confirmKind, setConfirmKind] = useState<"return" | "enforce" | null>(
    null,
  );
  const [reason, setReason] = useState("");
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  if (guaranteeId === null) return null;

  const g = detail.data;
  const partyLabel =
    g?.party_name ?? g?.drawer_party_name ?? g?.payee_party_name ?? "—";
  const toman = g ? Math.round(Number(g.amount_minor_units) / 10) : 0;

  async function runTransition() {
    if (!g || !confirmKind || transition.isPending) return;
    setErrorMsg(null);
    try {
      await transition.mutateAsync({
        kind: confirmKind,
        expected_version: g.version,
        ...(reason.trim() ? { reason: reason.trim() } : {}),
      });
      setConfirmKind(null);
      setReason("");
      void detail.refetch();
    } catch (err) {
      const code = apiErrorCode(err);
      if (code === "version_conflict" || code === "guarantee_invalid_status") {
        setErrorMsg(t("guaranteesStateChanged"));
        setConfirmKind(null);
        void detail.refetch();
      } else {
        setErrorMsg(t("guaranteesTransitionFailed"));
      }
    }
  }

  const allowedActions = g?.allowed_actions ?? [];

  return (
    <>
      <ResponsiveSheet
        variant="full"
        open
        title={
          g
            ? `${partyLabel} · ${t(guaranteeReasonLabelKey(g.reason))}`
            : t("guaranteesTitle")
        }
        onClose={onClose}
        footer={
          <>
            <Button
              type="button"
              variant="outline"
              size="touch"
              onClick={onClose}
            >
              {t("close")}
            </Button>
            {allowedActions.includes("return") && (
              <Button
                type="button"
                variant="secondary"
                size="touch"
                onClick={() => {
                  setReason("");
                  setErrorMsg(null);
                  setConfirmKind("return");
                }}
              >
                {t("guaranteesReturn")}
              </Button>
            )}
            {allowedActions.includes("enforce") && (
              <Button
                type="button"
                variant="destructive"
                size="touch"
                onClick={() => {
                  setReason("");
                  setErrorMsg(null);
                  setConfirmKind("enforce");
                }}
              >
                {t("guaranteesEnforce")}
              </Button>
            )}
          </>
        }
      >
        {detail.isError ? (
          <InlineLoadError
            message={
              isNotFound(detail.error)
                ? t("guaranteesNotFound")
                : t("guaranteesLoadError")
            }
            onRetry={() => void detail.refetch()}
          />
        ) : !g ? (
          <div className="flex flex-col gap-3" aria-busy="true">
            <div className="h-24 w-full rounded-md bg-muted" />
            <div className="h-40 w-full rounded-md bg-muted" />
          </div>
        ) : (
          <div className="flex flex-col gap-4">
            <Alert>
              <AlertDescription>{t("guaranteesNotPayment")}</AlertDescription>
            </Alert>

            {errorMsg && (
              <Alert variant="destructive">
                <AlertDescription>{errorMsg}</AlertDescription>
              </Alert>
            )}

            <div className="flex flex-wrap items-center gap-2">
              <ToneBadge tone={guaranteeStatusTone(g.status)}>
                {t(guaranteeStatusLabelKey(g.status))}
              </ToneBadge>
              {g.is_overdue && (
                <ToneBadge tone="warning">{t("guaranteesOverdue")}</ToneBadge>
              )}
              <span className="text-base font-semibold">
                <PriceValue amount={toman} locale={locale} /> {t("toman")}
              </span>
            </div>

            <Card>
              <CardHeader>
                <CardTitle>{t("guaranteesFacts")}</CardTitle>
              </CardHeader>
              <CardContent>
                <dl className="grid grid-cols-1 gap-2 text-sm sm:grid-cols-2">
                  <div>
                    <dt className="text-muted-foreground">
                      {t("guaranteesDirection")}
                    </dt>
                    <dd>
                      {t(
                        g.direction === "issued"
                          ? "guaranteesDirectionIssued"
                          : "guaranteesDirectionReceived",
                      )}
                    </dd>
                  </div>
                  <div>
                    <dt className="text-muted-foreground">
                      {t("guaranteesSerial")}
                    </dt>
                    <dd>{localizeDigits(g.serial)}</dd>
                  </div>
                  <div>
                    <dt className="text-muted-foreground">
                      {t("guaranteesBankCode")}
                    </dt>
                    <dd>{g.bank_code}</dd>
                  </div>
                  <div>
                    <dt className="text-muted-foreground">
                      {t("guaranteesExpectedReturn")}
                    </dt>
                    <dd>{formatChequeDate(g.expected_return_on, locale)}</dd>
                  </div>
                  {g.sayad_id && (
                    <div>
                      <dt className="text-muted-foreground">
                        {t("guaranteesSayadId")}
                      </dt>
                      <dd>{localizeDigits(g.sayad_id)}</dd>
                    </div>
                  )}
                  {g.money_account_label && (
                    <div>
                      <dt className="text-muted-foreground">
                        {t("guaranteesAccount")}
                      </dt>
                      <dd>{g.money_account_label}</dd>
                    </div>
                  )}
                  {g.note && (
                    <div className="sm:col-span-2">
                      <dt className="text-muted-foreground">
                        {t("guaranteesNote")}
                      </dt>
                      <dd>{g.note}</dd>
                    </div>
                  )}
                </dl>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle>{t("guaranteesTimeline")}</CardTitle>
              </CardHeader>
              <CardContent>
                {(g.events ?? []).length === 0 ? (
                  <p className="m-0 text-sm text-muted-foreground">
                    {t("guaranteesTimelineEmpty")}
                  </p>
                ) : (
                  <ul className="m-0 flex list-none flex-col gap-2 p-0 text-sm">
                    {(g.events ?? []).map((ev) => (
                      <li
                        key={ev.id}
                        className="flex flex-wrap items-center justify-between gap-2 border-b border-border pb-2 last:border-b-0 last:pb-0"
                      >
                        <div>
                          <span className="font-semibold">{ev.kind}</span>
                          {ev.note ? ` · ${ev.note}` : ""}
                          <p className="m-0 text-xs text-muted-foreground">
                            {ev.actor_name}
                          </p>
                        </div>
                        <span className="text-xs text-muted-foreground">
                          {formatChequeDate(ev.occurred_at, locale)}
                        </span>
                      </li>
                    ))}
                  </ul>
                )}
              </CardContent>
            </Card>
          </div>
        )}
      </ResponsiveSheet>

      <AlertDialog
        open={Boolean(confirmKind)}
        onOpenChange={(open) => {
          if (!open && !transition.isPending) setConfirmKind(null);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {t(
                confirmKind === "enforce"
                  ? "guaranteesEnforce"
                  : "guaranteesReturn",
              )}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {t(
                confirmKind === "enforce"
                  ? "guaranteesEnforceConfirm"
                  : "guaranteesReturnConfirm",
              )
                .replace("{party}", partyLabel)
                .replace(
                  "{amount}",
                  `${localizeDigits(String(toman))} ${t("toman")}`,
                )}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <Field label={t("guaranteesTransitionReason")} htmlFor="g-reason">
            <Textarea
              id="g-reason"
              rows={2}
              maxLength={1000}
              value={reason}
              onChange={(e) => setReason(e.target.value)}
            />
          </Field>
          <AlertDialogFooter>
            <AlertDialogCancel
              disabled={transition.isPending}
              onClick={() => setConfirmKind(null)}
            >
              {t("cancel")}
            </AlertDialogCancel>
            <AlertDialogAction
              disabled={transition.isPending}
              onClick={(e) => {
                e.preventDefault();
                void runTransition();
              }}
            >
              {t(
                confirmKind === "enforce"
                  ? "guaranteesEnforce"
                  : "guaranteesReturn",
              )}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
