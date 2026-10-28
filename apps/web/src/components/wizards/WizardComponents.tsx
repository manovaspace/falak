"use client";

import { Button, Progress } from "@manovaspace/ui";
import { type ReactNode, useCallback, useState } from "react";
import { describeError } from "../../lib/errors";
import { type Locale, useI18n } from "../../lib/i18n";
import { type Item, itemBalance, type Store } from "../../lib/store";
import { useAdaptiveList } from "../../lib/useAdaptiveList";
import Icon, { type IconName } from "../Icon";
import { IconButton, SearchField } from "../ui";

export function ItemAvatar({ item }: { item: Item }) {
  return (
    <span className={`item-avatar item-avatar--${item.color}`}>
      {item.glyph}
    </span>
  );
}

export type DraftLine = {
  quantity: string;
  destination: string;
  reason: string;
  description: string;
};

export function createDraftLine(destination = ""): DraftLine {
  return { quantity: "", destination, reason: "", description: "" };
}

export function localized(
  entity: { name: Record<Locale, string> },
  locale: Locale,
) {
  return entity.name[locale];
}

export function categoryOptions(store: Store, locale: Locale) {
  return store.categories.map((category) => ({
    value: category.id,
    label: localized(category, locale),
  }));
}

export function formatNumber(value: number, locale: Locale) {
  return new Intl.NumberFormat(locale === "fa" ? "fa-IR" : "en-US", {
    maximumFractionDigits: 2,
  }).format(value);
}

export function WizardShell({
  title,
  step,
  total,
  stepLabels,
  onBack,
  onClose,
  children,
}: {
  title: string;
  step: number;
  total: number;
  stepLabels?: string[];
  onBack: () => void;
  onClose: () => void;
  children: ReactNode;
}) {
  const { t } = useI18n();
  return (
    <div className="wizard-shell">
      <header className="wizard-header">
        <IconButton
          icon="back"
          label={t("back")}
          onClick={onBack}
          className="page-back"
        />
        <strong>{title}</strong>
        <IconButton icon="close" label={t("close")} onClick={onClose} />
      </header>
      {stepLabels ? (
        <StepProgress labels={stepLabels} step={step} />
      ) : (
        <Progress
          value={((step + 1) / total) * 100}
          aria-label={title}
          className="h-1"
        />
      )}
      <main className="wizard-content">{children}</main>
    </div>
  );
}

export function StepProgress({
  labels,
  step,
}: {
  labels: string[];
  step: number;
}) {
  return (
    <ol className="step-progress">
      {labels.map((label, index) => (
        <li
          key={label}
          className={
            index < step ? "is-done" : index === step ? "is-current" : undefined
          }
          aria-current={index === step ? "step" : undefined}
        >
          <span className="step-progress__bar" />
          <span className="step-progress__label">{label}</span>
        </li>
      ))}
    </ol>
  );
}

export function WizardSection({
  title,
  subtitle,
  children,
}: {
  title: string;
  subtitle?: string;
  children: ReactNode;
}) {
  return (
    <section className="wizard-section">
      <header>
        <h1>{title}</h1>
        {subtitle && <p>{subtitle}</p>}
      </header>
      {children}
    </section>
  );
}

export function WizardFooter({ children }: { children: ReactNode }) {
  return (
    <footer className="wizard-footer">
      <div>{children}</div>
    </footer>
  );
}

export function LocationSelector({
  store,
  value,
  onChange,
}: {
  store: Store;
  value: string;
  onChange: (id: string) => void;
}) {
  const { locale, t } = useI18n();
  const { query, setQuery, visibleItems, hasMore, loadMore, remainingCount } =
    useAdaptiveList(store.locations, {
      filter: (entry, q) =>
        localized(entry, locale).toLowerCase().includes(q.toLowerCase()),
      chunkSize: 12,
    });

  return (
    <>
      <SearchField
        value={query}
        onChange={(event) => setQuery(event.target.value)}
        placeholder={t("searchLocations")}
      />
      <div className="location-grid">
        {visibleItems.map((location) => (
          <button
            type="button"
            key={location.id}
            className={
              value === location.id
                ? "location-card is-selected"
                : "location-card"
            }
            onClick={() => onChange(location.id)}
          >
            <span>
              <Icon name="location" />
            </span>
            <strong>{localized(location, locale)}</strong>
            {value === location.id && <Icon name="check" />}
          </button>
        ))}
      </div>
      {hasMore && (
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={loadMore}
          className="w-full mt-2 text-xs"
        >
          {t("showMore")} (+{remainingCount})
        </Button>
      )}
    </>
  );
}

export function ItemSelectCard({
  item,
  store,
  source,
  selected,
  counted = false,
  onClick,
}: {
  item: Item;
  store: Store;
  source?: string;
  selected: boolean;
  counted?: boolean;
  onClick: () => void;
}) {
  const { locale, t } = useI18n();
  const category = store.categories.find(
    (entry) => entry.id === item.categoryId,
  )!;
  return (
    <button
      type="button"
      className={
        selected
          ? "entity-card selectable is-selected"
          : "entity-card selectable"
      }
      aria-pressed={selected}
      onClick={onClick}
    >
      <ItemAvatar item={item} />
      <span className="entity-card__copy">
        <strong>{localized(item, locale)}</strong>
        <small>{localized(category, locale)}</small>
        {counted && (
          <small className="font-semibold text-emerald-600 dark:text-emerald-400">
            {t("counted")}
          </small>
        )}
      </span>
      {source && (
        <span className="balance-value">
          <strong>
            {formatNumber(itemBalance(store, item.id, source), locale)}
          </strong>
          <small>{t(item.unit)}</small>
        </span>
      )}
      <span className="selection-check">
        <Icon name="check" />
      </span>
    </button>
  );
}

export function ReviewContext({
  icon,
  label,
  value,
}: {
  icon: IconName;
  label: string;
  value: string;
}) {
  return (
    <div className="review-context">
      <Icon name={icon} />
      <span>
        <small>{label}</small>
        <strong>{value}</strong>
      </span>
    </div>
  );
}

export function SuccessPage({
  title,
  icon,
  onClose,
  extraAction,
}: {
  title: string;
  icon: IconName;
  onClose: () => void;
  extraAction?: ReactNode;
}) {
  const { t } = useI18n();
  return (
    <main className="success-page">
      <div className="success-mark">
        <Icon name={icon} />
        <span>
          <Icon name="check" />
        </span>
      </div>
      <h1>{title}</h1>
      <p>{t("done")}</p>
      <div className="flex flex-col sm:flex-row items-center justify-center gap-2 w-full max-w-sm mt-2">
        {extraAction}
        <Button onClick={onClose} className="w-full sm:w-auto">
          {t("returnHome")}
        </Button>
      </div>
    </main>
  );
}

/** Tracks an async submit so wizards can block double sends and show failures. */
export function useSubmitState() {
  const { t } = useI18n();
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");
  const run = useCallback(
    async (action: () => Promise<void>) => {
      if (pending) return false;
      setPending(true);
      setError("");
      try {
        await action();
        return true;
      } catch (failure) {
        setError(describeError(failure, t("actionFailedFallback")));
        return false;
      } finally {
        setPending(false);
      }
    },
    [pending, t],
  );
  return { pending, error, run };
}

export function SubmitError({ message }: { message: string }) {
  if (!message) return null;
  return (
    <p className="mb-2 text-sm font-medium text-destructive" role="alert">
      {message}
    </p>
  );
}
