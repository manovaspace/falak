"use client";

import {
  Checkbox,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useI18n } from "../../lib/i18n";
import { reasonTypes } from "./model/catalog-entry";

export function CatalogReasonFields({
  reasonType,
  setReasonType,
  requiresDescription,
  setRequiresDescription,
}: {
  reasonType: (typeof reasonTypes)[number];
  setReasonType: (value: (typeof reasonTypes)[number]) => void;
  requiresDescription: boolean;
  setRequiresDescription: (value: boolean) => void;
}) {
  const { t } = useI18n();
  return (
    <>
      <div className="flex flex-col gap-1.5">
        <label
          htmlFor="catalog-reason-type"
          className="text-xs font-semibold text-foreground"
        >
          {t("reasonType")}
        </label>
        <Select
          value={reasonType}
          onValueChange={(val: string) =>
            setReasonType(val as (typeof reasonTypes)[number])
          }
        >
          <SelectTrigger
            id="catalog-reason-type"
            className="h-10 text-sm rounded-lg border-border bg-card text-foreground"
          >
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {reasonTypes.map((entry) => (
              <SelectItem value={entry} key={entry}>
                {t(entry)}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>
      <label
        htmlFor="catalog-requires-description"
        className="flex items-center gap-2.5 text-sm font-semibold cursor-pointer"
      >
        <Checkbox
          id="catalog-requires-description"
          checked={requiresDescription}
          onCheckedChange={(checked) =>
            setRequiresDescription(checked === true)
          }
        />
        <span>{t("requiresDescription")}</span>
      </label>
    </>
  );
}
