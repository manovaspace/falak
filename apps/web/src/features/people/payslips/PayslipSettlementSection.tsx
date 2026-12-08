"use client";

import type { PayslipDetail } from "@falak/core/api/generated";
import { Button, Field, Input } from "@manovaspace/ui";
import { useEffect, useState } from "react";
import { useI18n } from "../../../lib/i18n";
import { minorUnitsToToman } from "../../../lib/payment-rules";
import { apiErrorMessageKey } from "../../../shared/errors";
import {
  advanceErrorKey,
  parseWholeTomanZeroOrMoreMinorUnits,
  validateSettlementMinorUnits,
} from "../advances/model/advance-helpers";
import { useSetPayslipAdvanceSettlement } from "../api/advances";

/** Draft payslip advance settlement editor (`PUT /api/v1/people/payslips/{id}/advance-settlement`). */
export function PayslipSettlementSection({
  detail,
  period,
}: {
  detail: PayslipDetail;
  period: string;
}) {
  const { t } = useI18n();
  const settlementMutation = useSetPayslipAdvanceSettlement(detail.id, period);
  const [value, setValue] = useState(() =>
    String(minorUnitsToToman(detail.advance_settlement_minor_units)),
  );
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    setValue(String(minorUnitsToToman(detail.advance_settlement_minor_units)));
    setError(null);
  }, [detail.id, detail.advance_settlement_minor_units, detail.version]);

  const handleSave = async () => {
    setError(null);
    const minorUnits = parseWholeTomanZeroOrMoreMinorUnits(value);
    if (minorUnits === null) {
      setError(t("advanceSettlementRule"));
      return;
    }
    const netCheck = validateSettlementMinorUnits(
      minorUnits,
      detail.net_minor_units,
    );
    if (netCheck === "above_net") {
      setError(t("advanceSettlementAboveNet"));
      return;
    }
    try {
      await settlementMutation.mutateAsync({
        version: detail.version,
        amount_minor_units: minorUnits,
      });
    } catch (err) {
      const key = advanceErrorKey(err);
      setError(key ? t(key) : t(apiErrorMessageKey(err)));
    }
  };

  return (
    <div className="flex flex-col gap-2 rounded-lg border border-border p-3">
      <Field
        label={t("payslipsAdvanceSettlement")}
        htmlFor="payslip-advance-settlement"
        error={error ?? undefined}
      >
        <Input
          id="payslip-advance-settlement"
          size="touch"
          inputMode="decimal"
          value={value}
          onChange={(e) => setValue(e.target.value)}
        />
      </Field>
      <div>
        <Button
          type="button"
          size="touch"
          variant="outline"
          disabled={settlementMutation.isPending}
          onClick={() => void handleSave()}
        >
          {t("advanceSettlementSave")}
        </Button>
      </div>
    </div>
  );
}
