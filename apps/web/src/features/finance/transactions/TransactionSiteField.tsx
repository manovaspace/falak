"use client";

import { Field } from "@manovaspace/ui";
import { PickerTrigger } from "@manovaspace/ui/experimental";
import { useState } from "react";
import Icon from "../../../components/Icon";
import { EntityPickerSheet } from "../../../components/wizards/EntityPicker";
import { useActiveSite } from "../../../lib/active-site";
import { useI18n } from "../../../lib/i18n";
import { normalizeSearchText } from "../../../lib/search-text";
import { useCan } from "../../../shared/capabilities";
import { type SiteOption, useSiteOptions } from "../../org";

/**
 * Returns the site options to display in an transaction form when the tenant has
 * more than one active site. Single-site tenants get an empty list and render
 * no site field at all.
 */
export function visibleTransactionSites(
  sites: readonly SiteOption[],
  currentSiteId = "",
): SiteOption[] {
  const activeSites = sites.filter((site) => site.active);
  if (activeSites.length <= 1) return [];
  if (currentSiteId && !activeSites.some((site) => site.id === currentSiteId)) {
    const current = sites.find((site) => site.id === currentSiteId);
    if (current) return [current, ...activeSites];
  }
  return activeSites;
}

export type TransactionSiteFieldProps = {
  id: string;
  value: string;
  onChange: (siteId: string) => void;
  showActiveMismatchWarning?: boolean;
};

/**
 * Optional site selector for transaction create and edit forms. Renders nothing
 * unless the organization has more than one active site.
 */
export function TransactionSiteField({
  id,
  value,
  onChange,
  showActiveMismatchWarning = false,
}: TransactionSiteFieldProps) {
  const { t } = useI18n();
  const can = useCan();
  const canReadSites = can("structure.sites.read");
  const { sites } = useSiteOptions(canReadSites);
  const { activeSite } = useActiveSite();
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const options = visibleTransactionSites(sites, value);
  if (options.length === 0) return null;

  const mismatch =
    showActiveMismatchWarning && activeSite !== null && value !== activeSite.id;
  const chosenLabel =
    value === ""
      ? t("transactionSiteWholeOrg")
      : (options.find((site) => site.id === value)?.name ??
        t("transactionSiteWholeOrg"));

  const normalizedQuery = normalizeSearchText(query);
  const filteredSites = normalizedQuery
    ? options.filter((site) =>
        normalizeSearchText(site.name).includes(normalizedQuery),
      )
    : options;

  return (
    <Field label={t("transactionSite")} htmlFor={id}>
      <div>
        <PickerTrigger
          id={id}
          size="touch"
          icon={<Icon name="location" className="size-3" />}
          label={chosenLabel}
          placeholder={t("transactionSiteWholeOrg")}
          changeLabel={t("change")}
          onClick={() => {
            setQuery("");
            setOpen(true);
          }}
        />
        <EntityPickerSheet
          open={open}
          onClose={() => setOpen(false)}
          title={t("transactionSite")}
          searchPlaceholder={t("searchSites")}
          query={query}
          onQueryChange={setQuery}
          options={filteredSites.map((site) => ({
            id: site.id,
            label: site.name,
            icon: "location",
          }))}
          selectedId={value || null}
          noneOption={{ label: t("transactionSiteWholeOrg") }}
          onSelect={(next) => {
            onChange(next ?? "");
            setOpen(false);
          }}
        />
        {mismatch && (
          <p
            role="status"
            aria-live="polite"
            className="mt-1.5 flex items-center gap-1.5 text-xs font-medium text-status-warning"
          >
            <Icon name="warning" className="size-3.5 shrink-0" />
            <span>
              {t("activeSiteMismatchWarning")
                .replace("{chosen}", chosenLabel)
                .replace("{active}", activeSite.name)}
            </span>
          </p>
        )}
      </div>
    </Field>
  );
}
