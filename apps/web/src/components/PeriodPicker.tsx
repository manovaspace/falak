"use client";

import { useI18n } from "../lib/i18n";
import {
  formatPeriodTitle,
  formatStripLabel,
  type Period,
  type PeriodMode,
} from "../lib/period";
import Icon from "./Icon";

export type PeriodItem = { period: Period; count: number };

type PeriodPickerProps = {
  mode: PeriodMode;
  selected: Period;
  items: PeriodItem[];
  canGoNext: boolean;
  onPrevious: () => void;
  onNext: () => void;
  onSelect: (period: Period) => void;
};

export default function PeriodPicker({
  mode,
  selected,
  items,
  canGoNext,
  onPrevious,
  onNext,
  onSelect,
}: PeriodPickerProps) {
  const { locale, t } = useI18n();

  return (
    <div className="period-picker">
      <div className="period-picker__nav">
        <button
          type="button"
          className="period-picker__button"
          aria-label={t("previousPeriod")}
          title={t("previousPeriod")}
          onClick={onPrevious}
        >
          <Icon name="back" />
        </button>
        <strong className="period-picker__title">
          {formatPeriodTitle(selected, mode, locale)}
        </strong>
        <button
          type="button"
          className="period-picker__button"
          aria-label={t("nextPeriod")}
          title={t("nextPeriod")}
          disabled={!canGoNext}
          onClick={onNext}
        >
          <Icon name="chevron" />
        </button>
      </div>
      <div className="period-picker__strip">
        {items.map(({ period, count }) => {
          const isActive = period.start.getTime() === selected.start.getTime();
          const label = formatStripLabel(period, mode, locale);
          return (
            <button
              key={period.start.getTime()}
              type="button"
              className={
                isActive ? "period-picker__day is-active" : "period-picker__day"
              }
              aria-pressed={isActive}
              title={formatPeriodTitle(period, mode, locale)}
              onClick={() => onSelect(period)}
            >
              <span>{label.top}</span>
              <strong>{label.main}</strong>
              <span
                className={
                  count > 0
                    ? "period-picker__dot"
                    : "period-picker__dot is-empty"
                }
                aria-hidden="true"
              />
            </button>
          );
        })}
      </div>
    </div>
  );
}
