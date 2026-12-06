import { AmountInput, Checkbox, Field } from "@manovaspace/ui";
import { PickerTrigger } from "@manovaspace/ui/experimental";
import Icon from "../../../components/Icon";
import { OptionalWheelDatePicker } from "../../../components/OptionalWheelDatePicker";
import type {
  entryCoreFieldErrors,
  entryFieldVisibility,
} from "../../../lib/entry-rules";
import { useI18n } from "../../../lib/i18n";
import type { ExpenseCategory } from "../model/categories";
import { EntryWizardCoreFields } from "./EntryWizardSections";
import { ExpenseSiteField } from "./ExpenseSiteField";
import type { ExpenseWizardFields } from "./use-expense-wizard-fields";
import type { ExpenseWizardPickers } from "./use-expense-wizard-pickers";

/** The counterparty, paid, due, person, period and site fields of a non-transfer entry. */
export function ExpenseWizardDetailFields({
  fields,
  pickers,
  markDirty,
  paidDigits,
  paidExceedsTotal,
  showDueDate,
  vis,
  coreErrors,
  selectedCategory,
}: {
  fields: ExpenseWizardFields;
  pickers: ExpenseWizardPickers;
  markDirty: () => void;
  paidDigits: string;
  paidExceedsTotal: boolean;
  showDueDate: boolean;
  vis: ReturnType<typeof entryFieldVisibility>;
  coreErrors: ReturnType<typeof entryCoreFieldErrors>;
  selectedCategory: ExpenseCategory | undefined;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const {
    amount,
    periodFrom,
    setPeriodFrom,
    periodTo,
    setPeriodTo,
    siteId,
    setSiteId,
    setPaidAmount,
    paidAll,
    setPaidAll,
    dueOn,
    setDueOn,
  } = fields;
  const {
    setIsProviderPageOpen,
    setProviderQuery,
    setIsPersonPageOpen,
    setPersonQuery,
    selectedProvider,
    selectedPerson,
  } = pickers;

  return (
    <>
      {/* Counterparty and paid amount */}
      <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
        {vis.counterparty !== "hidden" && (
          <Field
            label={t("provider")}
            htmlFor="wizard-expense-provider"
            required={vis.counterparty === "required"}
            error={
              coreErrors.counterparty ? t(coreErrors.counterparty) : undefined
            }
          >
            <PickerTrigger
              id="wizard-expense-provider"
              size="touch"
              icon={<Icon name="users" className="size-3" />}
              label={selectedProvider?.name}
              placeholder={t("selectProvider")}
              changeLabel={t("change")}
              aria-required={vis.counterparty === "required" || undefined}
              onClick={() => {
                setProviderQuery("");
                setIsProviderPageOpen(true);
              }}
            />
          </Field>
        )}

        <div className="flex flex-col gap-1.5">
          <Field
            label={t("expensePaid")}
            htmlFor="wizard-expense-paid"
            error={paidExceedsTotal ? t("expensePaidExceedsTotal") : undefined}
          >
            <AmountInput
              id="wizard-expense-paid"
              mode="digits"
              value={paidDigits}
              onValueChange={(digits) => {
                markDirty();
                setPaidAll(false);
                setPaidAmount(digits);
              }}
              unit={t("toman")}
              locale={locale === "fa" ? "fa-IR" : "en-US"}
              words={false}
              size="touch"
              placeholder={localizeDigits("0")}
              disabled={paidAll}
            />
          </Field>
          <div className="flex min-h-11 items-center gap-2">
            <Checkbox
              id="wizard-expense-paid-all"
              checked={paidAll}
              onCheckedChange={(checked) => {
                markDirty();
                const next = checked === true;
                // Unchecking keeps the figure on screen as the typed value.
                setPaidAmount(next ? amount : paidDigits);
                setPaidAll(next);
              }}
            />
            <label
              htmlFor="wizard-expense-paid-all"
              className="text-xs font-medium text-foreground cursor-pointer"
            >
              {t("paidInFull")}
            </label>
          </div>
        </div>
      </div>

      {/* Due date only while money is still owed */}
      {showDueDate && (
        <Field label={t("expenseDueDate")}>
          <OptionalWheelDatePicker
            placeholder={t("expenseDueDate")}
            value={dueOn}
            onChange={(v) => {
              markDirty();
              setDueOn(v);
            }}
          />
        </Field>
      )}

      <EntryWizardCoreFields
        vis={vis}
        personLabel={selectedPerson?.displayName}
        personRequired={
          vis.person === "required" || selectedCategory?.nature === "owner"
        }
        onOpenPersonPicker={() => {
          setPersonQuery("");
          setIsPersonPageOpen(true);
        }}
        periodFrom={periodFrom}
        periodTo={periodTo}
        onPeriodFromChange={(day) => {
          markDirty();
          setPeriodFrom(day);
        }}
        onPeriodToChange={(day) => {
          markDirty();
          setPeriodTo(day);
        }}
        periodError={coreErrors.period ? t(coreErrors.period) : undefined}
      />

      {/* Site (shown only for multi-site organizations) */}
      {vis.site !== "hidden" && (
        <ExpenseSiteField
          id="wizard-expense-site"
          value={siteId}
          onChange={(next) => {
            markDirty();
            setSiteId(next);
          }}
        />
      )}
    </>
  );
}
