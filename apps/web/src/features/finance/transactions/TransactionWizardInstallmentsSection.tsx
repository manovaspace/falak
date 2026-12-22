import { AmountInput, Button, Checkbox } from "@manovaspace/ui";
import Icon from "../../../components/Icon";
import { OptionalWheelDatePicker } from "../../../components/OptionalWheelDatePicker";
import { useI18n } from "../../../lib/i18n";
import type {
  WizardInstallmentDraft,
  WizardInstallmentValidation,
} from "../model/installments";

export type TransactionWizardInstallmentsProps = {
  enabled: boolean;
  onToggle: (next: boolean) => void;
  rows: readonly WizardInstallmentDraft[];
  onChange: (rows: WizardInstallmentDraft[]) => void;
  validation: WizardInstallmentValidation;
  defaultDueOn?: string;
};

/** Optional installment schedule builder shown when paid < total. */
export function TransactionWizardInstallmentsSection({
  enabled,
  onToggle,
  rows,
  onChange,
  validation,
  defaultDueOn = "",
}: TransactionWizardInstallmentsProps) {
  const { t, locale, localizeDigits } = useI18n();
  const kitLocale = locale === "fa" ? "fa-IR" : "en-US";

  const addRow = () => {
    onChange([
      ...rows,
      { id: crypto.randomUUID(), dueOn: defaultDueOn, amount: "" },
    ]);
  };

  return (
    <div className="space-y-3 rounded-xl border border-border p-3 bg-muted/20">
      <div className="flex min-h-11 items-center gap-2">
        <Checkbox
          id="wizard-installments-toggle"
          checked={enabled}
          onCheckedChange={(checked) => {
            const next = checked === true;
            onToggle(next);
            if (next && rows.length === 0) {
              onChange([
                { id: crypto.randomUUID(), dueOn: defaultDueOn, amount: "" },
              ]);
            }
          }}
        />
        <label
          htmlFor="wizard-installments-toggle"
          className="text-xs font-semibold text-foreground cursor-pointer"
        >
          {t("installmentScheduleToggle")}
        </label>
      </div>

      {enabled && (
        <div className="space-y-2.5">
          <p className="text-xs text-muted-foreground m-0">
            {t("installmentScheduleHint")}
          </p>
          {rows.map((row, idx) => (
            <div
              key={row.id}
              className="flex flex-col sm:flex-row gap-2 sm:items-end"
            >
              <div className="flex flex-1 flex-col gap-1">
                <span className="text-xs font-medium text-foreground">
                  {t("installmentDueDate")} ({localizeDigits(String(idx + 1))})
                </span>
                <OptionalWheelDatePicker
                  placeholder={t("installmentDueDate")}
                  value={row.dueOn}
                  onChange={(next) => {
                    onChange(
                      rows.map((r) =>
                        r.id === row.id ? { ...r, dueOn: next } : r,
                      ),
                    );
                  }}
                />
              </div>
              <div className="flex flex-1 flex-col gap-1">
                <span className="text-xs font-medium text-foreground">
                  {t("installmentAmount")}
                </span>
                <AmountInput
                  mode="digits"
                  value={row.amount}
                  onValueChange={(digits) => {
                    onChange(
                      rows.map((r) =>
                        r.id === row.id ? { ...r, amount: digits } : r,
                      ),
                    );
                  }}
                  unit={t("toman")}
                  locale={kitLocale}
                  words={false}
                  size="touch"
                  placeholder={localizeDigits("0")}
                />
              </div>
              <Button
                type="button"
                variant="ghost"
                size="icon-touch"
                aria-label={t("installmentRemove")}
                onClick={() => onChange(rows.filter((r) => r.id !== row.id))}
              >
                <Icon name="close" className="size-4" />
              </Button>
            </div>
          ))}
          <Button
            type="button"
            variant="secondary"
            size="sm"
            onClick={addRow}
            className="gap-1.5"
          >
            <Icon name="plus" className="size-3.5" />
            <span>{t("installmentAdd")}</span>
          </Button>
          {validation.hasErrors && validation.errorKey && (
            <p className="text-xs text-destructive m-0" role="alert">
              {t(validation.errorKey)}
            </p>
          )}
        </div>
      )}
    </div>
  );
}
