"use client";

import { EntityPickerSheet } from "../../../components/wizards/EntityPicker";
import type { ExpenseEditForm } from "../../../lib/expense-edit";
import { useI18n } from "../../../lib/i18n";
import type { EditPicker } from "./ExpenseEditFields";
import type { ExpenseEditOptions } from "./use-expense-edit-options";

export function EntryEditExtraPickers({
  picker,
  form,
  options,
  onPickerChange,
  onFieldChange,
}: {
  picker: EditPicker | null;
  form: ExpenseEditForm;
  options: ExpenseEditOptions;
  onPickerChange: (picker: EditPicker | null) => void;
  onFieldChange: <K extends keyof ExpenseEditForm>(
    key: K,
    value: ExpenseEditForm[K],
  ) => void;
}) {
  const { t } = useI18n();
  return (
    <>
      <EntityPickerSheet
        open={picker === "toAccount"}
        onClose={() => onPickerChange(null)}
        title={t("entryToAccount")}
        searchPlaceholder={t("searchFinanceAccounts")}
        query={options.toAccount.query}
        onQueryChange={options.toAccount.setQuery}
        options={options.toAccount.options}
        isLoading={options.toAccount.isLoading}
        isError={options.toAccount.isError}
        onRetry={options.toAccount.retry}
        selectedId={form.toMoneyAccountId || null}
        onSelect={(id) => {
          onFieldChange("toMoneyAccountId", id ?? "");
          onPickerChange(null);
        }}
      />
      <EntityPickerSheet
        open={picker === "person"}
        onClose={() => onPickerChange(null)}
        title={t("entryPersonLabel")}
        searchPlaceholder={t("searchPeople")}
        query={options.person.query}
        onQueryChange={options.person.setQuery}
        options={options.person.options}
        isLoading={options.person.isLoading}
        isError={options.person.isError}
        onRetry={options.person.retry}
        selectedId={form.personPartyId || null}
        onSelect={(id) => {
          onFieldChange("personPartyId", id ?? "");
          onPickerChange(null);
        }}
        noneOption={{ label: t("noPerson") }}
      />
    </>
  );
}
