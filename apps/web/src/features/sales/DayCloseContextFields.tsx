"use client";

import type { DayClose } from "@falak/core/api/generated";
import {
  Field,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { WheelDatePicker } from "@manovaspace/ui/experimental";
import { useI18n } from "../../lib/i18n";
import { formatDateTime } from "../../shared/format-date";
import type { DayCloseDraft } from "./model/day-close-draft";

export type DayCloseContextFieldsProps = {
  draft: DayCloseDraft;
  record: DayClose | null;
  sites: { id: string; name: string; active: boolean }[];
  /** The site's own business-day cut-off, shown only when the site overrides the organization default. */
  cutoff: string | null;
  onChooseSite: (siteId: string) => void;
  onDateChange: (businessDate: string) => void;
};

/** Site and Jalali business date of the day close, with the cut-off hint when the site overrides it. */
export default function DayCloseContextFields({
  draft,
  record,
  sites,
  cutoff,
  onChooseSite,
  onDateChange,
}: DayCloseContextFieldsProps) {
  const { t, locale } = useI18n();
  const site = sites.find((s) => s.id === draft.siteId);
  const pickable = record === null && sites.length > 1;
  return (
    <section
      className="grid gap-3 md:grid-cols-2"
      aria-label={t("dayCloseSite")}
    >
      <Field label={t("dayCloseSite")} htmlFor="day-close-site">
        {pickable ? (
          <Select value={draft.siteId} onValueChange={onChooseSite}>
            <SelectTrigger id="day-close-site" size="touch" className="w-full">
              <SelectValue>{site?.name ?? t("dayCloseSelectSite")}</SelectValue>
            </SelectTrigger>
            <SelectContent>
              {sites
                .filter((s) => s.active || s.id === draft.siteId)
                .map((s) => (
                  <SelectItem key={s.id} value={s.id}>
                    {s.name}
                  </SelectItem>
                ))}
            </SelectContent>
          </Select>
        ) : (
          <span id="day-close-site" className="text-sm font-semibold">
            {site?.name ?? ""}
          </span>
        )}
      </Field>
      <Field label={t("dayCloseBusinessDate")} htmlFor="day-close-date">
        {record === null ? (
          <WheelDatePicker
            id="day-close-date"
            value={draft.businessDate || undefined}
            onValueChange={onDateChange}
            placeholder={t("dayCloseBusinessDate")}
            className="w-full"
          />
        ) : (
          <span className="text-sm font-semibold tabular-nums">
            {formatDateTime(record.business_date, locale, { time: false })}
          </span>
        )}
      </Field>
      {cutoff && (
        <p className="text-xs text-muted-foreground md:col-span-2">
          {t("dayCloseCutoffHint").replace("{time}", cutoff)}
        </p>
      )}
    </section>
  );
}
