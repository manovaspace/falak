"use client";

import {
  Field,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { usePermissions } from "../../../lib/auth";
import { type SiteOption, useSiteOptions } from "../../../lib/data/iam";
import { useI18n } from "../../../lib/i18n";

const WHOLE_ORG_SITE_VALUE = "__whole_org__";

/**
 * Returns the site options to display in an expense form when the tenant has
 * more than one active site. Single-site tenants get an empty list and render
 * no site field at all.
 */
export function visibleExpenseSites(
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

export type ExpenseSiteFieldProps = {
  id: string;
  value: string;
  onChange: (siteId: string) => void;
};

/**
 * Optional site selector for expense create and edit forms. Renders nothing
 * unless the organization has more than one active site.
 */
export function ExpenseSiteField({
  id,
  value,
  onChange,
}: ExpenseSiteFieldProps) {
  const { t } = useI18n();
  const permissions = usePermissions();
  const canReadSites = permissions.has("structure.sites.read");
  const { sites } = useSiteOptions(canReadSites);
  const options = visibleExpenseSites(sites, value);
  if (options.length === 0) return null;

  return (
    <Field label={t("expenseSite")} htmlFor={id}>
      <Select
        value={value || WHOLE_ORG_SITE_VALUE}
        onValueChange={(next: string) =>
          onChange(next === WHOLE_ORG_SITE_VALUE ? "" : next)
        }
      >
        <SelectTrigger id={id} size="touch" className="w-full">
          <SelectValue placeholder={t("expenseSiteWholeOrg")} />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={WHOLE_ORG_SITE_VALUE}>
            {t("expenseSiteWholeOrg")}
          </SelectItem>
          {options.map((site) => (
            <SelectItem key={site.id} value={site.id}>
              {site.name}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </Field>
  );
}
