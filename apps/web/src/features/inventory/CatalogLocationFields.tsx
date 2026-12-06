"use client";

import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useI18n } from "../../lib/i18n";

export function CatalogLocationFields({
  locationCondition,
  setLocationCondition,
}: {
  locationCondition: "ambient" | "fridge" | "freezer";
  setLocationCondition: (value: "ambient" | "fridge" | "freezer") => void;
}) {
  const { t } = useI18n();
  return (
    <div className="flex flex-col gap-1.5">
      <label
        htmlFor="catalog-location-condition"
        className="text-xs font-semibold text-foreground"
      >
        {t("storageCondition")}
      </label>
      <Select
        value={locationCondition}
        onValueChange={(val: string) =>
          setLocationCondition(val as "ambient" | "fridge" | "freezer")
        }
      >
        <SelectTrigger
          id="catalog-location-condition"
          className="h-10 text-sm rounded-lg border-border bg-card text-foreground"
        >
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="ambient">{t("ambient")}</SelectItem>
          <SelectItem value="fridge">{t("fridge")}</SelectItem>
          <SelectItem value="freezer">{t("freezer")}</SelectItem>
        </SelectContent>
      </Select>
    </div>
  );
}
