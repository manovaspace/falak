"use client";

import { InlineLoadError } from "../../../../components/InlineLoadError";
import { StepSection } from "../../../../components/wizards/StepContent";
import {
  ItemAvatar,
  localized,
  ReviewContext,
} from "../../../../components/wizards/WizardComponents";
import { useNames } from "../../../../lib/data/inventory-lookups";
import type { SelectedItems } from "../../../../lib/data/wizard-queries";
import { useI18n } from "../../../../lib/i18n";
import type { FlowState } from "../../../../lib/movements/flow";
import {
  type MovementKind,
  movementRules,
} from "../../../../lib/movements/rules";
import type { Store } from "../../../../lib/store";
import { formatNumber } from "../../../../shared/format";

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
      <div className="review-list">
        {selected.map((itemId) => {
          const item = picked.item(itemId);
          if (!item) return null;
          return (
            <article className="review-card" key={itemId}>
              <div>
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
                  <div className="review-line" key={index}>
                    <strong>
                      {formatNumber(Number(line.quantity), locale)}{" "}
                      {t(item.unit)}
                    </strong>
                    <span>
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
