"use client";

import type { CurrentAccountDetail } from "@falak/core/api/generated";
import {
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@manovaspace/ui";
import Link from "next/link";
import { useState } from "react";
import { PriceValue } from "../../components/PriceValue";
import { useI18n } from "../../lib/i18n";
import { minorUnitsToToman } from "../../lib/payment-rules";
import { useCan } from "../../shared/capabilities";
import { AdvanceRecordSheet } from "./advances/AdvanceRecordSheet";

export type EmployeeAccountBlockProps = {
  partyId: string | null | undefined;
  employeeName?: string;
  account: CurrentAccountDetail | undefined;
  isLoading: boolean;
  isError: boolean;
  onRetry: () => void;
};

/** Current account balance & advance link card; owed balance requires `finance.entries.read`. */
export function EmployeeAccountBlock({
  partyId,
  employeeName = "",
  account,
  isLoading,
  isError,
  onRetry,
}: EmployeeAccountBlockProps) {
  const { locale, t } = useI18n();
  const can = useCan();
  const [advanceOpen, setAdvanceOpen] = useState(false);

  const canReadOwed = can("finance.entries.read");
  const canRecordAdvance =
    can("finance.entries.write") && can("finance.payments.record");

  if (!canReadOwed && !canRecordAdvance) return null;

  const canAdvance = Boolean(partyId) && canRecordAdvance;
  const balanceToman = account
    ? minorUnitsToToman(account.balance_minor_units)
    : 0;

  return (
    <>
      <Card>
        <CardHeader>
          <CardTitle>{t("employeePartyAccountTitle")}</CardTitle>
        </CardHeader>
        <CardContent className="flex flex-col gap-3">
          {!partyId ? (
            <p className="m-0 text-sm text-muted-foreground">
              {t("employeePartyPendingLink")}
            </p>
          ) : canReadOwed ? (
            isLoading ? (
              <div
                className="h-14 w-full rounded-md bg-muted"
                aria-busy="true"
              />
            ) : isError ? (
              <div className="flex items-center justify-between gap-2 text-sm text-destructive">
                <span>{t("employeePartyLoadError")}</span>
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  onClick={onRetry}
                >
                  {t("retry")}
                </Button>
              </div>
            ) : (
              <div>
                <p className="m-0 text-xs text-muted-foreground">
                  {t("employeePartyOwed")}
                </p>
                <p className="m-0 text-lg font-semibold">
                  <PriceValue amount={balanceToman} locale={locale} />{" "}
                  {t("toman")}
                </p>
              </div>
            )
          ) : null}

          <div className="flex flex-wrap items-center gap-2">
            {canReadOwed && (
              <Button asChild variant="outline" size="touch">
                <Link href="/finance/current-accounts">
                  {t("employeePartyCurrentAccount")}
                </Link>
              </Button>
            )}
            {canRecordAdvance && (
              <Button
                type="button"
                size="touch"
                disabled={!canAdvance}
                onClick={() => setAdvanceOpen(true)}
              >
                {t("employeePartyRecordAdvance")}
              </Button>
            )}
          </div>
        </CardContent>
      </Card>

      {partyId && (
        <AdvanceRecordSheet
          open={advanceOpen}
          onClose={() => setAdvanceOpen(false)}
          partyId={partyId}
          employeeName={employeeName}
          account={account}
        />
      )}
    </>
  );
}
