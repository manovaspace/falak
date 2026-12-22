import { Button } from "@manovaspace/ui";
import { EntityPickerSheet } from "../../../components/wizards/EntityPicker";
import type { CreateEntryKind } from "../../../lib/entry-rules";
import { useI18n } from "../../../lib/i18n";
import type { useTransactionCategories } from "../api/categories";
import type { TransactionCategory } from "../model/categories";
import { EntryWizardExtraPickers } from "./EntryWizardSections";
import {
  FinanceAccountForm,
  PartyFormFooter,
  ProviderForm,
} from "./TransactionPartyForms";
import { categoryIcons } from "./transaction-wizard-category-icons";
import type { TransactionWizardFields } from "./use-transaction-wizard-fields";
import type { TransactionWizardPickers } from "./use-transaction-wizard-pickers";

/** The bottom-sheet pickers over the wizard form: category, accounts, provider, person. */
export function TransactionWizardPickersSheets({
  categoriesQuery,
  entryType,
  parsedPaid,
  markDirty,
  fields,
  pickers,
}: {
  categoriesQuery: ReturnType<typeof useTransactionCategories>;
  entryType: CreateEntryKind;
  parsedPaid: number;
  markDirty: () => void;
  fields: TransactionWizardFields;
  pickers: TransactionWizardPickers;
}) {
  const { locale, t } = useI18n();
  const { categoryId, accountId, toMoneyAccountId, providerId, personPartyId } =
    fields.values;
  const {
    isCategoryPageOpen,
    categoryQuery,
    setCategoryQuery,
    showOppositeCategories,
    setShowOppositeCategories,
    isAccountPageOpen,
    accountQuery,
    setAccountQuery,
    isToAccountPageOpen,
    toAccountQuery,
    setToAccountQuery,
    isAddingAccount,
    setIsAddingAccount,
    accountCanSave,
    setAccountCanSave,
    isProviderPageOpen,
    providerQuery,
    setProviderQuery,
    isPersonPageOpen,
    personQuery,
    setPersonQuery,
    isAddingProvider,
    setIsAddingProvider,
    providerCanSave,
    setProviderCanSave,
    canReadParties,
    accountAll,
    partiesQuery,
    providerList,
    createMoneyAccount,
    createProvider,
    filteredCategories,
    accountOptions,
    toAccountOptions,
    providerOptions,
    personOptions,
    closePickers,
  } = pickers;
  const categoriesById = new Map(
    (categoriesQuery.data ?? []).map((cat) => [cat.id, cat]),
  );
  return (
    <>
      <EntityPickerSheet
        open={isCategoryPageOpen}
        onClose={closePickers}
        title={t("transactionCategory")}
        searchPlaceholder={t("searchCategories")}
        query={categoryQuery}
        onQueryChange={setCategoryQuery}
        options={filteredCategories.map((cat: TransactionCategory) => {
          const parent = cat.parent_id
            ? categoriesById.get(cat.parent_id)
            : undefined;
          const primaryName = locale === "fa" ? cat.name_fa : cat.name_en;
          const secondaryName = locale === "fa" ? cat.name_en : cat.name_fa;
          const parentName = parent
            ? locale === "fa"
              ? parent.name_fa
              : parent.name_en
            : undefined;
          return {
            id: cat.id,
            label: parent ? `↳ ${primaryName}` : primaryName,
            description: parentName
              ? `${parentName} · ${secondaryName}`
              : secondaryName,
            icon: categoryIcons[cat.slug] || "receipt",
          };
        })}
        selectedId={categoryId}
        onSelect={(id) => {
          if (id) {
            markDirty();
            fields.form.setValue("categoryId", id);
          }
          closePickers();
        }}
        isLoading={categoriesQuery.isLoading}
        isError={categoriesQuery.isError}
        onRetry={() => void categoriesQuery.refetch()}
        listFooter={
          entryType === "in" || entryType === "out" ? (
            <Button
              type="button"
              variant="ghost"
              size="touch"
              onClick={() => setShowOppositeCategories((prev) => !prev)}
              className="w-full"
            >
              {showOppositeCategories
                ? t("hideOppositeCategories")
                : t("showOppositeCategories")}
            </Button>
          ) : undefined
        }
      />
      <EntityPickerSheet
        open={isAccountPageOpen}
        onClose={closePickers}
        title={t("transactionAccount")}
        searchPlaceholder={t("searchFinanceAccounts")}
        query={accountQuery}
        onQueryChange={setAccountQuery}
        options={accountOptions}
        isLoading={accountAll.isPending}
        isError={accountAll.isError}
        onRetry={() => void accountAll.refetch()}
        selectedId={accountId || null}
        onSelect={(id) => {
          markDirty();
          const selected = (accountAll.data ?? []).find((a) => a.id === id);
          fields.selectAccount(id ?? "", selected?.kind);
          closePickers();
        }}
        noneOption={
          entryType === "transfer" || parsedPaid > 0
            ? undefined
            : { label: t("noAccount") }
        }
        addLabel={t("addFinanceAccount")}
        onAdd={() => setIsAddingAccount(true)}
        isAdding={isAddingAccount}
        addForm={
          <>
            <FinanceAccountForm
              formId="wizard-account-form"
              idPrefix="wizard-account"
              pending={createMoneyAccount.isPending}
              onCanSaveChange={setAccountCanSave}
              onSubmit={async (input) => {
                const created = await createMoneyAccount.mutateAsync({
                  kind: "bank_card",
                  label: input.holderName,
                  bankName: input.bankName || undefined,
                  cardNumber: input.accountRef || undefined,
                });
                markDirty();
                fields.selectAccount(created.id, created.kind);
                closePickers();
              }}
            />
            <div className="mt-3 flex items-center gap-2">
              <PartyFormFooter
                formId="wizard-account-form"
                submitLabel={t("save")}
                disabled={!accountCanSave || createMoneyAccount.isPending}
                onCancel={() => setIsAddingAccount(false)}
                buttonClassName="flex-1"
              />
            </div>
          </>
        }
      />
      <EntityPickerSheet
        open={isProviderPageOpen}
        onClose={closePickers}
        title={t("provider")}
        searchPlaceholder={t("searchProviders")}
        query={providerQuery}
        onQueryChange={setProviderQuery}
        options={providerOptions}
        isLoading={providerList.isPending}
        isError={providerList.isError}
        onRetry={() => void providerList.refetch()}
        selectedId={providerId || null}
        onSelect={(id) => {
          markDirty();
          fields.form.setValue("providerId", id ?? "");
          closePickers();
        }}
        noneOption={{ label: t("noProvider") }}
        addLabel={t("addProvider")}
        onAdd={() => setIsAddingProvider(true)}
        isAdding={isAddingProvider}
        addForm={
          <>
            <ProviderForm
              formId="wizard-provider-form"
              idPrefix="wizard-provider"
              pending={createProvider.isPending}
              onCanSaveChange={setProviderCanSave}
              onSubmit={async (input) => {
                const created = await createProvider.mutateAsync(input);
                markDirty();
                fields.form.setValue("providerId", created.id);
                closePickers();
              }}
            />
            <div className="mt-3 flex items-center gap-2">
              <PartyFormFooter
                formId="wizard-provider-form"
                submitLabel={t("save")}
                disabled={!providerCanSave || createProvider.isPending}
                onCancel={() => setIsAddingProvider(false)}
                buttonClassName="flex-1"
              />
            </div>
          </>
        }
      />
      <EntryWizardExtraPickers
        isToAccountOpen={isToAccountPageOpen}
        onCloseToAccount={closePickers}
        toAccountQuery={toAccountQuery}
        onToAccountQueryChange={setToAccountQuery}
        toAccountOptions={toAccountOptions}
        toAccountLoading={accountAll.isPending}
        toAccountError={accountAll.isError}
        onRetryToAccount={() => void accountAll.refetch()}
        toMoneyAccountId={toMoneyAccountId}
        onSelectToAccount={(id) => {
          markDirty();
          fields.form.setValue("toMoneyAccountId", id);
        }}
        isPersonOpen={isPersonPageOpen}
        onClosePerson={closePickers}
        personQuery={personQuery}
        onPersonQueryChange={setPersonQuery}
        personOptions={personOptions}
        personLoading={canReadParties ? partiesQuery.isPending : false}
        personError={canReadParties ? partiesQuery.isError : false}
        onRetryPerson={() => void partiesQuery.refetch()}
        personPartyId={personPartyId}
        onSelectPerson={(id) => {
          markDirty();
          fields.form.setValue("personPartyId", id);
        }}
      />
    </>
  );
}
