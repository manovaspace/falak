"use client";

import { formatNumber } from "../../../lib/format";
import { useI18n } from "../../../lib/i18n";
import type { FlowState } from "../../../lib/movements/flow";
import { type MovementKind, movementRules } from "../../../lib/movements/rules";
import type { Store } from "../../../lib/store";
import { StepSection } from "../StepContent";
import { ItemAvatar, localized, ReviewContext } from "../WizardComponents";

export function ReviewStep({
  store,
  type,
  flow,
}: {
  store: Store;
  type: MovementKind;
  flow: FlowState;
}) {
  const { locale, t } = useI18n();
  const rules = movementRules[type];
  const { source, selected, drafts } = flow;
  const sourceLocation = store.locations.find((entry) => entry.id === source);

  return (
    <StepSection title={t("review")} subtitle={t("reviewHint")}>
      {sourceLocation && (
        <ReviewContext
          icon="location"
          label={type === "transfer" ? t("routeFrom") : t("source")}
          value={localized(sourceLocation, locale)}
        />
      )}
      <div className="review-list">
        {selected.map((itemId) => {
          const item = store.items.find((entry) => entry.id === itemId)!;
          return (
            <article className="review-card" key={itemId}>
              <div>
                <ItemAvatar item={item} />
                <strong>{localized(item, locale)}</strong>
              </div>
              {(drafts[itemId] ?? []).map((line, index) => (
                <div className="review-line" key={index}>
                  <strong>
                    {formatNumber(Number(line.quantity), locale)} {t(item.unit)}
                  </strong>
                  <span>
                    {rules.needsDestination
                      ? localized(
                          store.locations.find(
                            (entry) => entry.id === line.destination,
                          )!,
                          locale,
                        )
                      : rules.needsReason
                        ? localized(
                            store.reasons.find(
                              (entry) => entry.id === line.reason,
                            )!,
                            locale,
                          )
                        : null}
                  </span>
                </div>
              ))}
            </article>
          );
        })}
      </div>
    </StepSection>
  );
}
