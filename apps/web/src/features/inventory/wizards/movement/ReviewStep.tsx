"use client";

import { InlineLoadError } from "../../../../components/InlineLoadError";
import { StepSection } from "../../../../components/wizards/StepContent";
import {
  ItemAvatar,
  localized,
  ReviewContext,
} from "../../../../components/wizards/WizardComponents";
import { useI18n } from "../../../../lib/i18n";
import type { FlowState } from "../../../../lib/movements/flow";
import {
  type MovementKind,
  movementRules,
} from "../../../../lib/movements/rules";
import type { Store } from "../../../../lib/store";
import { formatNumber } from "../../../../shared/format";
import { useNames } from "../../api/lookups";
import type { SelectedItems } from "../../api/wizard-queries";

export function ReviewStep({
  store,
  type,
  flow,
  picked,
}: {
  /** Reasons are read from here; items and locations come from `picked` and names. */
  store: Store;
  type: MovementKind;
  flow: FlowState;
  picked: SelectedItems;
}) {
  const { locale, t } = useI18n();
  const rules = movementRules[type];
  const { source, selected, drafts } = flow;
  const destinations = selected.flatMap((itemId) =>
    (drafts[itemId] ?? []).map((row) => row.destination),
  );
  const names = useNames({
    itemIds: [],
    locationIds: [source, ...destinations],
  });
  const sourceName = names.location(source);

  return (
    <StepSection title={t("review")}>
      {sourceName && (
        <ReviewContext
          icon="location"
          label={type === "transfer" ? t("routeFrom") : t("source")}
          value={localized(sourceName, locale)}
        />
      )}
      {picked.status === "error" && (
        <InlineLoadError message={t("listLoadFailed")} onRetry={picked.retry} />
      )}
      <div className="grid gap-3">
        {selected.map((itemId) => {
          const item = picked.item(itemId);
          if (!item) return null;
          return (
            <article
              className="p-4 border border-border rounded-md bg-card shadow-sm"
              key={itemId}
            >
              <div className="flex items-center gap-3 mb-3">
                <ItemAvatar item={item} />
                <strong>{localized(item, locale)}</strong>
              </div>
              {(drafts[itemId] ?? []).map((line, index) => {
                const destination = rules.needsDestination
                  ? names.location(line.destination)
                  : undefined;
                const reason = rules.needsReason
                  ? store.reasons.find((entry) => entry.id === line.reason)
                  : undefined;
                return (
                  <div
                    className="flex items-center justify-between gap-4 py-3 border-t border-border"
                    key={index}
                  >
                    <strong>
                      {formatNumber(Number(line.quantity), locale)}{" "}
                      {t(item.unit)}
                    </strong>
                    <span className="text-muted-foreground text-sm rtl:text-right">
                      {destination
                        ? localized(destination, locale)
                        : reason
                          ? localized(reason, locale)
                          : null}
                    </span>
                  </div>
                );
              })}
            </article>
          );
        })}
      </div>
    </StepSection>
  );
}
