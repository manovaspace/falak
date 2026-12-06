"use client";

import {
  Label,
  Select,
  SelectableOptionCard,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useState } from "react";
import { useI18n } from "../../../lib/i18n";
import type { AssignmentScopeChoice, SiteOption } from "../model/iam";
import type { LocationOption } from "./location-options";

export function ScopePicker({
  value,
  onChange,
  sites,
  locations,
  locale,
}: {
  value: AssignmentScopeChoice;
  onChange: (next: AssignmentScopeChoice) => void;
  sites: readonly SiteOption[];
  locations: readonly LocationOption[];
  locale: "fa" | "en";
}) {
  const { t } = useI18n();
  const activeSites = sites.filter((site) => site.active);
  const showSiteScope = activeSites.length > 1;
  const siteId = value.kind === "site" ? value.siteId : "";
  const locationId = value.kind === "location" ? value.locationId : "";
  // Switching back to a site or location keeps the last pick instead of clearing it.
  const [lastSite, setLastSite] = useState(siteId);
  const [lastLocation, setLastLocation] = useState(locationId);
  return (
    <fieldset className="m-0 grid gap-2 border-0 p-0">
      <legend className="mb-1 p-0 text-xs font-semibold text-foreground">
        {t("iamAssignmentScope")}
      </legend>
      <div
        className={
          showSiteScope
            ? "grid gap-2 sm:grid-cols-3"
            : "grid gap-2 sm:grid-cols-2"
        }
      >
        <SelectableOptionCard
          name="iam-scope"
          value="organization"
          selected={value.kind === "organization"}
          onSelect={() => onChange({ kind: "organization" })}
          label={t("iamAssignmentScopeOrg")}
        />
        {showSiteScope && (
          <SelectableOptionCard
            name="iam-scope"
            value="site"
            selected={value.kind === "site"}
            onSelect={() => onChange({ kind: "site", siteId: lastSite })}
            label={t("iamAssignmentScopeSite")}
          />
        )}
        <SelectableOptionCard
          name="iam-scope"
          value="location"
          selected={value.kind === "location"}
          onSelect={() =>
            onChange({ kind: "location", locationId: lastLocation })
          }
          label={t("iamAssignmentScopeLocation")}
        />
      </div>
      {showSiteScope && value.kind === "site" && (
        <div className="grid gap-1.5">
          <Label htmlFor="iam-scope-site-select">
            {t("iamAssignmentSite")}
          </Label>
          <Select
            value={siteId || undefined}
            onValueChange={(next: string) => {
              setLastSite(next);
              onChange({ kind: "site", siteId: next });
            }}
          >
            <SelectTrigger
              id="iam-scope-site-select"
              size="touch"
              className="w-full"
            >
              <SelectValue placeholder={t("iamAssignmentSitePlaceholder")} />
            </SelectTrigger>
            <SelectContent>
              {activeSites.map((site) => (
                <SelectItem key={site.id} value={site.id}>
                  {site.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      )}
      {value.kind === "location" && (
        <div className="grid gap-1.5">
          <Label htmlFor="iam-scope-location-select">
            {t("iamAssignmentLocation")}
          </Label>
          <Select
            value={locationId || undefined}
            onValueChange={(next: string) => {
              setLastLocation(next);
              onChange({ kind: "location", locationId: next });
            }}
          >
            <SelectTrigger
              id="iam-scope-location-select"
              className="h-11 rounded-lg border-border bg-card text-sm text-foreground"
            >
              <SelectValue
                placeholder={t("iamAssignmentLocationPlaceholder")}
              />
            </SelectTrigger>
            <SelectContent className="max-h-60">
              {locations.map((location) => (
                <SelectItem key={location.id} value={location.id}>
                  {location.name[locale]}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      )}
    </fieldset>
  );
}
