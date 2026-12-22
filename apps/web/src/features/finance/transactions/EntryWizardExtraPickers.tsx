"use client";

import {
  type EntityPickerOption,
  EntityPickerSheet,
} from "../../../components/wizards/EntityPicker";
import { useI18n } from "../../../lib/i18n";

export function EntryWizardExtraPickers({
  isToAccountOpen,
  onCloseToAccount,
  toAccountQuery,
  onToAccountQueryChange,
  toAccountOptions,
  toAccountLoading,
  toAccountError,
  onRetryToAccount,
  toMoneyAccountId,
  onSelectToAccount,
  isPersonOpen,
  onClosePerson,
  personQuery,
  onPersonQueryChange,
  personOptions,
  personLoading,
  personError,
  onRetryPerson,
  personPartyId,
  onSelectPerson,
}: {
  isToAccountOpen: boolean;
  onCloseToAccount: () => void;
  toAccountQuery: string;
  onToAccountQueryChange: (q: string) => void;
  toAccountOptions: EntityPickerOption[];
  toAccountLoading: boolean;
  toAccountError: boolean;
  onRetryToAccount: () => void;
  toMoneyAccountId: string;
  onSelectToAccount: (id: string) => void;
  isPersonOpen: boolean;
  onClosePerson: () => void;
  personQuery: string;
  onPersonQueryChange: (q: string) => void;
  personOptions: EntityPickerOption[];
  personLoading: boolean;
  personError: boolean;
  onRetryPerson: () => void;
  personPartyId: string;
  onSelectPerson: (id: string) => void;
}) {
  const { t } = useI18n();
  return (
    <>
      <EntityPickerSheet
        open={isToAccountOpen}
        onClose={onCloseToAccount}
        title={t("entryToAccount")}
        searchPlaceholder={t("searchFinanceAccounts")}
        query={toAccountQuery}
        onQueryChange={onToAccountQueryChange}
        options={toAccountOptions}
        isLoading={toAccountLoading}
        isError={toAccountError}
        onRetry={onRetryToAccount}
        selectedId={toMoneyAccountId || null}
        onSelect={(id) => {
          onSelectToAccount(id ?? "");
          onCloseToAccount();
        }}
      />
      <EntityPickerSheet
        open={isPersonOpen}
        onClose={onClosePerson}
        title={t("entryPersonLabel")}
        searchPlaceholder={t("searchPeople")}
        query={personQuery}
        onQueryChange={onPersonQueryChange}
        options={personOptions}
        isLoading={personLoading}
        isError={personError}
        onRetry={onRetryPerson}
        selectedId={personPartyId || null}
        onSelect={(id) => {
          onSelectPerson(id ?? "");
          onClosePerson();
        }}
        noneOption={{ label: t("noPerson") }}
      />
    </>
  );
}
