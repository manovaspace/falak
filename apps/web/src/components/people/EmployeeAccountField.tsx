"use client";

import { Label } from "@manovaspace/ui";
import { useMemo } from "react";
import { useAccounts } from "../../lib/data/accounts";
import { useI18n } from "../../lib/i18n";
import SearchableSelect, {
  type SearchableSelectOption,
} from "../SearchableSelect";

/** Value of the "no account" choice; account subjects are never empty. */
const NO_ACCOUNT = "__none__";

/**
 * Links an employee to the Orbit account of the same person, so payroll and
 * access facts join on one member. An employee without an account (a worker
 * who never signs in) stays unlinked. If the account list cannot be read, the
 * current link is shown read-only instead of hiding it.
 */
export function EmployeeAccountField({
  subject,
  onChange,
}: {
  subject: string | undefined;
  onChange: (subject: string | undefined) => void;
}) {
  const { t } = useI18n();
  const accounts = useAccounts(true);

  const options = useMemo<SearchableSelectOption[]>(() => {
    const rows: SearchableSelectOption[] = [
      { value: NO_ACCOUNT, label: t("peopleNoAccount") },
    ];
    const seen = new Set<string>();
    for (const account of accounts.data?.items ?? []) {
      seen.add(account.subject);
      rows.push({
        value: account.subject,
        label: account.display_name || account.subject,
        sublabel: account.display_name ? account.subject : undefined,
      });
    }
    // A link to an account the list does not return (another page, removed)
    // stays visible and selectable.
    if (subject && !seen.has(subject)) {
      rows.push({ value: subject, label: subject });
    }
    return rows;
  }, [accounts.data, subject, t]);

  return (
    <div className="space-y-1.5">
      <Label>{t("peopleAccount")}</Label>
      <SearchableSelect
        value={subject ?? NO_ACCOUNT}
        onValueChange={(next) =>
          onChange(next === NO_ACCOUNT ? undefined : next)
        }
        options={options}
        placeholder={t("peopleNoAccount")}
        searchPlaceholder={t("search")}
        emptyMessage={t("peopleNoAccount")}
      />
      <p className="text-xs text-muted-foreground">{t("peopleAccountHint")}</p>
    </div>
  );
}

export default EmployeeAccountField;
