import { AmountInput, Button, Checkbox, Input } from "@manovaspace/ui";
import {
  FormField,
  PickerTrigger,
  WheelDateTimePicker,
} from "@manovaspace/ui/experimental";
import {
  FormControlField,
  FormValidatedField,
} from "../../../components/forms";
import Icon from "../../../components/Icon";
import { OptionalWheelDatePicker } from "../../../components/OptionalWheelDatePicker";
import type { entryFieldVisibility } from "../../../lib/entry-rules";
import { useI18n } from "../../../lib/i18n";
import { closedPaymentMethodLabelKeys } from "../../../lib/payment-rules";
import type { TransactionCategory } from "../model/categories";
import {
  type TransactionWizardFieldErrors,
  WIZARD_PAYMENT_METHODS,
} from "../model/transaction-wizard-form";
import { EntryWizardCoreFields } from "./EntryWizardSections";
import { TransactionSiteField } from "./TransactionSiteField";
import {
  type TransactionWizardInstallmentsProps,
  TransactionWizardInstallmentsSection,
} from "./TransactionWizardInstallmentsSection";
import {
  TransactionWizardItemLinesSection,
  type TransactionWizardItemLinesSectionProps,
} from "./TransactionWizardItemLinesSection";
import type { TransactionWizardFields } from "./use-transaction-wizard-fields";
import type { TransactionWizardPickers } from "./use-transaction-wizard-pickers";

export type WizardPurchaseLinesConfig = Omit<
  TransactionWizardItemLinesSectionProps,
  "onApplyLinesTotal"
>;

/** The counterparty, paid, due, person, period and site fields of a non-transfer entry. */
export function TransactionWizardDetailFields({
  fields,
  pickers,
  markDirty,
  parsedPaid,
  paidDigits,
  showDueDate,
  vis,
  fieldErrors,
  selectedCategory,
  purchaseLines,
  installments,
}: {
  fields: TransactionWizardFields;
  pickers: TransactionWizardPickers;
  markDirty: () => void;
  parsedPaid: number;
  paidDigits: string;
  showDueDate: boolean;
  vis: ReturnType<typeof entryFieldVisibility>;
  fieldErrors: TransactionWizardFieldErrors;
  selectedCategory: TransactionCategory | undefined;
  purchaseLines?: WizardPurchaseLinesConfig | null;
  installments?: TransactionWizardInstallmentsProps | null;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const { form, values } = fields;
  const {
    amount,
    purchaseAt,
    paymentMethod,
    periodFrom,
    periodTo,
    siteId,
    paidAll,
  } = values;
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
          <FormValidatedField
            control={form.control}
            name="providerId"
            label={t("provider")}
            htmlFor="wizard-transaction-provider"
            required={vis.counterparty === "required"}
            error={fieldErrors.providerId}
          >
            {(field) => (
              <PickerTrigger
                ref={field.ref}
                id="wizard-transaction-provider"
                size="touch"
                icon={<Icon name="users" className="size-3" />}
                label={selectedProvider?.name}
                placeholder={t("selectProvider")}
                changeLabel={t("change")}
                onClick={() => {
                  setProviderQuery("");
                  setIsProviderPageOpen(true);
                }}
              />
            )}
          </FormValidatedField>
        )}

        <div className="flex flex-col gap-1.5">
          <FormValidatedField
            control={form.control}
            name="paidAmount"
            label={t("transactionPaid")}
            htmlFor="wizard-transaction-paid"
            error={fieldErrors.paidAmount}
          >
            {(field) => (
              <AmountInput
                ref={field.ref}
                id="wizard-transaction-paid"
                mode="digits"
                value={paidDigits}
                onValueChange={(digits) => {
                  markDirty();
                  form.setValue("paidAll", false);
                  field.onChange(digits);
                }}
                onBlur={field.onBlur}
                unit={t("toman")}
                locale={locale === "fa" ? "fa-IR" : "en-US"}
                words={false}
                size="touch"
                placeholder={localizeDigits("0")}
                disabled={paidAll}
              />
            )}
          </FormValidatedField>
          <div className="flex min-h-11 items-center gap-2">
            <FormField
              control={form.control}
              name="paidAll"
              render={({ field }) => (
                <Checkbox
                  id="wizard-transaction-paid-all"
                  checked={field.value === true}
                  onCheckedChange={(checked) => {
                    markDirty();
                    const next = checked === true;
                    // Unchecking keeps the figure on screen as the typed value.
                    form.setValue("paidAmount", next ? amount : paidDigits);
                    field.onChange(next);
                  }}
                />
              )}
            />
            <label
              htmlFor="wizard-transaction-paid-all"
              className="text-xs font-medium text-foreground cursor-pointer"
            >
              {t("paidInFull")}
            </label>
          </div>
        </div>
      </div>

      {/* Payment method and payment date only when paid > 0 */}
      {parsedPaid > 0 && (
        <>
          <fieldset className="flex flex-col gap-1.5 border-0 p-0 m-0">
            <legend className="mb-1.5 p-0 text-xs font-semibold text-foreground">
              {t("paymentMethod")}
            </legend>
            <div className="flex flex-wrap items-center gap-1.5">
              {WIZARD_PAYMENT_METHODS.map((option) => (
                <Button
                  key={option}
                  type="button"
                  variant={paymentMethod === option ? "default" : "secondary"}
                  size="touch"
                  aria-pressed={paymentMethod === option}
                  onClick={() => {
                    markDirty();
                    fields.selectPaymentMethod(option);
                  }}
                >
                  {t(closedPaymentMethodLabelKeys[option])}
                </Button>
              ))}
            </div>
          </fieldset>

          <FormControlField
            control={form.control}
            name="paidAt"
            label={t("paymentDate")}
          >
            {(field) => (
              <WheelDateTimePicker
                placeholder={t("paymentDate")}
                value={field.value || purchaseAt}
                onValueChange={(next) => {
                  if (next) {
                    markDirty();
                    fields.setPaidAt(next);
                  }
                }}
                locale={locale}
                timeZone="Asia/Tehran"
                size="touch"
                className="w-full"
              />
            )}
          </FormControlField>
        </>
      )}

      {/* Due date only while money is still owed */}
      {showDueDate && (
        <FormControlField
          control={form.control}
          name="dueOn"
          label={t("transactionDueDate")}
        >
          {(field) => (
            <OptionalWheelDatePicker
              placeholder={t("transactionDueDate")}
              value={field.value}
              onChange={(v) => {
                markDirty();
                field.onChange(v);
              }}
            />
          )}
        </FormControlField>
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
          form.setValue("periodFrom", day);
        }}
        onPeriodToChange={(day) => {
          markDirty();
          form.setValue("periodTo", day);
        }}
        periodError={
          fieldErrors.periodFrom ? t(fieldErrors.periodFrom) : undefined
        }
      />

      {/* Site (shown only for multi-site organizations) */}
      {vis.site !== "hidden" && (
        <TransactionSiteField
          id="wizard-transaction-site"
          value={siteId}
          showActiveMismatchWarning
          onChange={(next) => {
            markDirty();
            fields.selectSite(next);
          }}
        />
      )}

      {/* Reference number */}
      <FormControlField
        control={form.control}
        name="referenceNo"
        label={t("referenceNo")}
        htmlFor="wizard-transaction-reference-no"
      >
        {(field) => (
          <Input
            ref={field.ref}
            id="wizard-transaction-reference-no"
            size="touch"
            value={field.value}
            onChange={(e) => {
              markDirty();
              field.onChange(e);
            }}
            onBlur={field.onBlur}
            placeholder={t("referenceNoPlaceholder")}
            maxLength={100}
          />
        )}
      </FormControlField>

      {/* Optional installment schedule when paid < total */}
      {installments && (
        <TransactionWizardInstallmentsSection {...installments} />
      )}

      {/* Bill item lines & optional bill-first receive allocations */}
      {purchaseLines && (
        <TransactionWizardItemLinesSection
          {...purchaseLines}
          onApplyLinesTotal={(total) => {
            markDirty();
            form.setValue("amount", String(total));
          }}
        />
      )}
    </>
  );
}
