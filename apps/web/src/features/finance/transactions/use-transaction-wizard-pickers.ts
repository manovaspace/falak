import { useState } from "react";
import type { EntityPickerOption } from "../../../components/wizards/EntityPicker";
import type { CreateEntryKind } from "../../../lib/entry-rules";
import { useI18n } from "../../../lib/i18n";
import { useDebouncedValue } from "../../../lib/use-debounced-value";
import { useCan } from "../../../shared/capabilities";
import { useSiteOptions } from "../../org";
import { useCreateMoneyAccount, useMoneyAccounts } from "../api/money-accounts";
import { usePartyLookup } from "../api/parties";
import { useCreateProvider, useProviders } from "../api/providers";
import {
  categoryMatchesDirection,
  orderCategoriesTree,
  type TransactionCategory,
} from "../model/categories";
import type { Provider } from "../model/providers";
import { visibleTransactionSites } from "./TransactionSiteField";
import type { TransactionWizardFields } from "./use-transaction-wizard-fields";

/** Pause before a typed picker search is sent to the server. */
const PICKER_SEARCH_DELAY_MS = 250;

/** The bottom-sheet pickers: their open state, searches, options and selections. */
export function useTransactionWizardPickers({
  categories,
  fields,
  entryType,
}: {
  categories: TransactionCategory[];
  fields: TransactionWizardFields;
  entryType: CreateEntryKind;
}) {
  const { locale, localizeDigits } = useI18n();
  const can = useCan();
  const {
    categoryId,
    accountId,
    toMoneyAccountId,
    providerId,
    personPartyId,
    siteId,
  } = fields.values;

  const [isCategoryPageOpen, setIsCategoryPageOpen] = useState(false);
  const [categoryQuery, setCategoryQuery] = useState("");
  const [showOppositeCategories, setShowOppositeCategories] = useState(false);
  const [isAccountPageOpen, setIsAccountPageOpen] = useState(false);
  const [accountQuery, setAccountQuery] = useState("");
  const [isToAccountPageOpen, setIsToAccountPageOpen] = useState(false);
  const [toAccountQuery, setToAccountQuery] = useState("");
  const [isAddingAccount, setIsAddingAccount] = useState(false);
  const [accountCanSave, setAccountCanSave] = useState(false);
  const [isProviderPageOpen, setIsProviderPageOpen] = useState(false);
  const [providerQuery, setProviderQuery] = useState("");
  const [isPersonPageOpen, setIsPersonPageOpen] = useState(false);
  const [personQuery, setPersonQuery] = useState("");
  const [isAddingProvider, setIsAddingProvider] = useState(false);
  const [providerCanSave, setProviderCanSave] = useState(false);

  // Active M1 money accounts, counterparties (providers + parties), and people.
  const canReadParties = can("parties.names.read") || can("parties.read");
  const accountAll = useMoneyAccounts({ includeInactive: false });
  const providerAll = useProviders();
  const partiesQuery = usePartyLookup({
    enabled: canReadParties,
  });
  const sitesQuery = useSiteOptions();
  const providerSearch = useDebouncedValue(
    providerQuery,
    PICKER_SEARCH_DELAY_MS,
  ).trim();
  const providerSearched = useProviders({
    q: providerSearch,
    enabled: providerSearch !== "",
  });
  const providerList = providerSearch ? providerSearched : providerAll;
  const createMoneyAccount = useCreateMoneyAccount();
  const createProvider = useCreateProvider();

  const selectedAccount = (accountAll.data ?? []).find(
    (account) => account.id === accountId,
  );
  const selectedToAccount = (accountAll.data ?? []).find(
    (account) => account.id === toMoneyAccountId,
  );
  const selectedProvider =
    providerAll.data?.find((provider) => provider.id === providerId) ??
    (() => {
      const party = partiesQuery.parties.find((p) => p.id === providerId);
      return party ? { id: party.id, name: party.displayName } : undefined;
    })();
  const selectedPerson = partiesQuery.parties.find(
    (party) => party.id === personPartyId,
  );

  const multiSite =
    visibleTransactionSites(sitesQuery.sites, siteId).length > 1;

  const normalizedCategoryQuery = categoryQuery.trim().toLowerCase();
  const matchingCategories = categories.filter((cat) => {
    if (!cat.is_active && cat.id !== categoryId) return false;
    if (
      !showOppositeCategories &&
      (entryType === "in" || entryType === "out") &&
      cat.id !== categoryId &&
      !categoryMatchesDirection(cat, entryType)
    ) {
      return false;
    }
    if (!normalizedCategoryQuery) return true;
    const name = locale === "fa" ? cat.name_fa : cat.name_en;
    const otherName = locale === "fa" ? cat.name_en : cat.name_fa;
    return (
      name.toLowerCase().includes(normalizedCategoryQuery) ||
      otherName.toLowerCase().includes(normalizedCategoryQuery)
    );
  });
  const filteredCategories = orderCategoriesTree(matchingCategories).map(
    (node) => node.category,
  );

  const normalizedAccountQuery = accountQuery.trim().toLowerCase();
  const normalizedToAccountQuery = toAccountQuery.trim().toLowerCase();
  const allAccountOptions: EntityPickerOption[] = (accountAll.data ?? []).map(
    (account) => ({
      id: account.id,
      label: account.label,
      description: [account.bankName, account.currency]
        .filter(Boolean)
        .join(" · "),
      icon: "user",
    }),
  );
  const accountOptions = normalizedAccountQuery
    ? allAccountOptions.filter((opt) =>
        `${opt.label} ${opt.description ?? ""}`
          .toLowerCase()
          .includes(normalizedAccountQuery),
      )
    : allAccountOptions;
  const toAccountOptions = normalizedToAccountQuery
    ? allAccountOptions.filter((opt) =>
        `${opt.label} ${opt.description ?? ""}`
          .toLowerCase()
          .includes(normalizedToAccountQuery),
      )
    : allAccountOptions;

  const providerOptions: EntityPickerOption[] = (() => {
    const rows: EntityPickerOption[] = (providerList.data ?? []).map(
      (provider: Provider) => ({
        id: provider.id,
        label: provider.name,
        description: [
          provider.description,
          provider.phone ? localizeDigits(provider.phone) : "",
        ]
          .filter(Boolean)
          .join(" · "),
        icon: "users",
      }),
    );
    const q = providerSearch.toLowerCase();
    for (const party of partiesQuery.parties) {
      if (rows.some((r) => r.id === party.id)) continue;
      if (q && !party.displayName.toLowerCase().includes(q)) continue;
      rows.push({ id: party.id, label: party.displayName, icon: "users" });
    }
    return rows;
  })();

  const normalizedPersonQuery = personQuery.trim().toLowerCase();
  const personOptions: EntityPickerOption[] = partiesQuery.parties
    .filter((party) =>
      normalizedPersonQuery
        ? party.displayName.toLowerCase().includes(normalizedPersonQuery)
        : true,
    )
    .map((party) => ({
      id: party.id,
      label: party.displayName,
      icon: "user",
    }));

  // Each picker is a bottom sheet over the form; closing one resets its add form.
  function closePickers() {
    setIsCategoryPageOpen(false);
    setShowOppositeCategories(false);
    setIsAccountPageOpen(false);
    setIsToAccountPageOpen(false);
    setIsAddingAccount(false);
    setIsProviderPageOpen(false);
    setIsPersonPageOpen(false);
    setIsAddingProvider(false);
  }

  return {
    isCategoryPageOpen,
    setIsCategoryPageOpen,
    categoryQuery,
    setCategoryQuery,
    showOppositeCategories,
    setShowOppositeCategories,
    isAccountPageOpen,
    setIsAccountPageOpen,
    accountQuery,
    setAccountQuery,
    isToAccountPageOpen,
    setIsToAccountPageOpen,
    toAccountQuery,
    setToAccountQuery,
    isAddingAccount,
    setIsAddingAccount,
    accountCanSave,
    setAccountCanSave,
    isProviderPageOpen,
    setIsProviderPageOpen,
    providerQuery,
    setProviderQuery,
    isPersonPageOpen,
    setIsPersonPageOpen,
    personQuery,
    setPersonQuery,
    isAddingProvider,
    setIsAddingProvider,
    providerCanSave,
    setProviderCanSave,
    canReadParties,
    accountAll,
    providerAll,
    partiesQuery,
    sitesQuery,
    providerList,
    createMoneyAccount,
    createProvider,
    selectedAccount,
    selectedToAccount,
    selectedProvider,
    selectedPerson,
    multiSite,
    filteredCategories,
    accountOptions,
    toAccountOptions,
    providerOptions,
    personOptions,
    closePickers,
  };
}

export type TransactionWizardPickers = ReturnType<
  typeof useTransactionWizardPickers
>;
