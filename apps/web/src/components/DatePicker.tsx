"use client";

import {
  Button,
  CalendarIcon,
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@manovaspace/ui";
import { useId, useState } from "react";
import gregorian from "react-date-object/calendars/gregorian";
import persian from "react-date-object/calendars/persian";
import gregorianEn from "react-date-object/locales/gregorian_en";
import persianFa from "react-date-object/locales/persian_fa";
import DatePickerPrimitive, { DateObject } from "react-multi-date-picker";
import { useI18n } from "../lib/i18n";
import { toPersianNumerals } from "../lib/numerals";
import Icon from "./Icon";

export type DatePickerProps = {
  /** Date formatted as YYYY-MM-DD */
  value?: string;
  onValueChange: (value: string) => void;
  label?: string;
  placeholder?: string;
  locale?: "fa" | "en";
  disabled?: boolean;
  clearable?: boolean;
  onClear?: () => void;
  minDate?: string;
  className?: string;
  size?: "default" | "sm";
};

function formatDisplayDate(
  dateStr: string | undefined,
  locale: "fa" | "en",
): string {
  if (!dateStr) return "";
  const [year, month, day] = dateStr.split("-").map(Number);
  if (!year || !month || !day) return dateStr;

  try {
    const gDate = new DateObject({
      year,
      month,
      day,
      calendar: gregorian,
    });
    if (locale === "fa") {
      const pDate = gDate.convert(persian);
      return toPersianNumerals(pDate.format("YYYY/MM/DD"));
    }
    return gDate.format("YYYY/MM/DD");
  } catch {
    return dateStr;
  }
}

export default function DatePicker({
  value,
  onValueChange,
  label,
  placeholder,
  locale: localeProp,
  disabled,
  clearable,
  onClear,
  minDate,
  className = "",
  size = "default",
}: DatePickerProps) {
  const { locale: appLocale, t } = useI18n();
  const locale = localeProp ?? appLocale;
  const [open, setOpen] = useState(false);
  const controlId = useId();

  const calendar = locale === "fa" ? persian : gregorian;
  const dateLocale = locale === "fa" ? persianFa : gregorianEn;

  // Selected date parsed for DatePickerPrimitive
  let selectedDateObject: DateObject | undefined;
  if (value) {
    const [y, m, d] = value.split("-").map(Number);
    if (y && m && d) {
      selectedDateObject = new DateObject({
        year: y,
        month: m,
        day: d,
        calendar: gregorian,
      }).convert(calendar);
    }
  }

  // Min date constraint parsed
  let minDateObject: DateObject | undefined;
  if (minDate) {
    const [my, mm, md] = minDate.split("-").map(Number);
    if (my && mm && md) {
      minDateObject = new DateObject({
        year: my,
        month: mm,
        day: md,
        calendar: gregorian,
      }).convert(calendar);
    }
  }

  const handleDateSelect = (next: DateObject | null) => {
    if (!next) return;
    const gDate = next.convert(gregorian);
    const year = gDate.year;
    const month = String(gDate.month.number).padStart(2, "0");
    const day = String(gDate.day).padStart(2, "0");
    onValueChange(`${year}-${month}-${day}`);
    setOpen(false);
  };

  const displayText = value ? formatDisplayDate(value, locale) : "";

  return (
    <div className={`relative inline-flex items-center gap-1.5 ${className}`}>
      {label && (
        <span className="text-xs font-medium text-muted-foreground whitespace-nowrap">
          {label}:
        </span>
      )}
      <Popover open={open} onOpenChange={setOpen}>
        <PopoverTrigger asChild>
          <Button
            type="button"
            variant="outline"
            disabled={disabled}
            className={`${
              // touch-target applies min-height: 2.75rem (44px) on mobile viewports (<64rem)
              // to satisfy the mobile touch target requirement, while preserving the compact
              // 30px (h-7.5) height on desktop viewports.
              size === "sm"
                ? "min-w-[6.5rem] h-7.5 px-2.5 text-xs rounded-md gap-1.5"
                : "min-w-[8.5rem] h-9 px-3 rounded-lg gap-2"
            } touch-target justify-start text-start font-normal border-border bg-card text-foreground hover:bg-surface-sunken focus-visible:ring-1 focus-visible:ring-ring ${
              !value ? "text-muted-foreground" : ""
            }`}
            aria-label={label || placeholder || t("date")}
          >
            <CalendarIcon
              className={`${size === "sm" ? "size-3.5" : "size-4"} shrink-0 text-muted-foreground`}
              aria-hidden="true"
            />
            <span className="truncate">
              {displayText || placeholder || t("selectDate")}
            </span>
          </Button>
        </PopoverTrigger>
        <PopoverContent
          align="start"
          className="w-auto p-2 border border-border bg-card rounded-xl shadow-lg z-50"
        >
          <div className="flex flex-col items-center">
            <DatePickerPrimitive
              id={controlId}
              value={selectedDateObject}
              onChange={handleDateSelect}
              calendar={calendar}
              locale={dateLocale}
              minDate={minDateObject}
              format={locale === "fa" ? "YYYY/MM/DD" : "YYYY/MM/DD"}
              calendarPosition="bottom-center"
              containerClassName="w-full flex justify-center"
            />
          </div>
        </PopoverContent>
      </Popover>

      {clearable && value && onClear && (
        <button
          type="button"
          onClick={onClear}
          className={`inline-flex ${
            size === "sm" ? "size-5" : "size-6"
          } touch-target items-center justify-center rounded-full text-muted-foreground hover:text-foreground hover:bg-surface-sunken transition-colors`}
          title={t("clearDate")}
          aria-label={t("clearDate")}
        >
          <Icon name="close" />
        </button>
      )}
    </div>
  );
}
