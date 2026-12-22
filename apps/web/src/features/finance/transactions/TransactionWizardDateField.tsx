import { Button } from "@manovaspace/ui";
import { FormField, WheelDateTimePicker } from "@manovaspace/ui/experimental";
import { Fragment } from "react";
import { useI18n } from "../../../lib/i18n";
import { shiftInstantToTehranDay } from "../../../lib/transaction-edit";
import type { TransactionWizardFields } from "./use-transaction-wizard-fields";

/** Purchase/occurred date picker with Tehran today/yesterday shortcuts. */
export function TransactionWizardDateField({
  fields,
  todayTehranDay,
  yesterdayTehranDay,
  purchaseTehranDay,
  markDirty,
}: {
  fields: TransactionWizardFields;
  todayTehranDay: string;
  yesterdayTehranDay: string;
  purchaseTehranDay: string;
  markDirty: () => void;
}) {
  const { locale, t } = useI18n();
  return (
    <FormField
      control={fields.form.control}
      name="purchaseAt"
      render={({ field }) => (
        <div className="flex flex-col gap-1.5">
          <div className="flex items-center justify-between">
            <span className="text-xs font-semibold text-foreground">
              {t("transactionDate")}
            </span>
            <div className="flex items-center gap-1.5 text-xs">
              {(
                [
                  { day: todayTehranDay, label: t("today") },
                  { day: yesterdayTehranDay, label: t("yesterday") },
                ] as const
              ).map((item, idx) => (
                <Fragment key={item.day}>
                  {idx > 0 && (
                    <span className="text-muted-foreground/40">•</span>
                  )}
                  <Button
                    type="button"
                    variant="link"
                    size="sm"
                    onClick={() => {
                      markDirty();
                      fields.setPurchaseAt(
                        shiftInstantToTehranDay(field.value, item.day),
                      );
                    }}
                  >
                    <span
                      className={
                        purchaseTehranDay === item.day
                          ? "font-semibold"
                          : "text-muted-foreground"
                      }
                    >
                      {item.label}
                    </span>
                  </Button>
                </Fragment>
              ))}
            </div>
          </div>
          <WheelDateTimePicker
            placeholder={t("transactionDate")}
            value={field.value}
            onValueChange={(next) => {
              if (next) {
                markDirty();
                fields.setPurchaseAt(next);
              }
            }}
            locale={locale}
            timeZone="Asia/Tehran"
            size="touch"
            className="w-full"
          />
        </div>
      )}
    />
  );
}
