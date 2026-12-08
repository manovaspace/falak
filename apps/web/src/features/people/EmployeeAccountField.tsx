"use client";

import { Combobox, type ComboboxOption, Label } from "@manovaspace/ui";
import { useMemo } from "react";
import { useI18n } from "../../lib/i18n";
import { memberDisplayName } from "../../lib/members";
import { useMemberPage } from "../org";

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
  const { locale, t } = useI18n();
  const accounts = useMemberPage({ page: 1, page_size: 100 });

  const options = useMemo<ComboboxOption[]>(() => {
    const rows: ComboboxOption[] = [
      { value: NO_ACCOUNT, label: t("peopleNoAccount") },
    ];
    const seen = new Set<string>();
    for (const account of accounts.data?.items ?? []) {
      seen.add(account.subject);
      rows.push({
        value: account.subject,
        label: memberDisplayName(account, locale),
      });
    }
    // A link to an account the list does not return (another page, removed)
    // stays visible and selectable.
    if (subject && !seen.has(subject)) {
      rows.push({
        value: subject,
        label: memberDisplayName({ display_name: "" }, locale),
      });
    }
    return rows;
  }, [accounts.data, subject, t, locale]);

  return (
    <div className="space-y-1.5">
      <Label>{t("peopleAccount")}</Label>
      <Combobox
        trigger="button"
        size="lg"
        aria-label={t("peopleAccount")}
        value={subject ?? NO_ACCOUNT}
        onChange={(next) => onChange(next === NO_ACCOUNT ? undefined : next)}
        options={options}
        placeholder={t("peopleNoAccount")}
        searchPlaceholder={t("search")}
        emptyText={t("peopleNoAccount")}
      />
      <p className="text-xs text-muted-foreground">{t("peopleAccountHint")}</p>
    </div>
  );
}

export default EmployeeAccountField;
