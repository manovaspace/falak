"use client";

import { Button } from "@manovaspace/ui";
import { WheelDatePicker } from "@manovaspace/ui/experimental";
import { useI18n } from "../lib/i18n";
import Icon from "./Icon";

/**
 * WheelDatePicker for an optional date. The kit wheel has no clear control, so
 * a clear button sits beside it while a value is set.
 */
export function OptionalWheelDatePicker({
  id,
  value,
  onChange,
  placeholder,
  className = "",
}: {
  id?: string;
  /** "YYYY-MM-DD" Gregorian, or "" when unset. */
  value: string;
  onChange: (next: string) => void;
  placeholder: string;
  className?: string;
}) {
  const { t } = useI18n();
  return (
    <div className={`flex min-w-0 items-center gap-2 ${className}`.trim()}>
      <div id={id} className="min-w-0 flex-1">
        <WheelDatePicker
          placeholder={placeholder}
          value={value || undefined}
          onValueChange={onChange}
          className="w-full"
        />
      </div>
      {value ? (
        <Button
          type="button"
          variant="ghost"
          size="icon"
          className="touch-target shrink-0"
          aria-label={t("clearDate")}
          title={t("clearDate")}
          onClick={() => onChange("")}
        >
          <Icon name="close" className="size-5" />
        </Button>
      ) : null}
    </div>
  );
}
