"use client";

import {
  DecimalInput,
  Label,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import type { Dispatch } from "react";
import { formatNumber } from "../../../lib/format";
import { useI18n } from "../../../lib/i18n";
import {
  detailsItemId,
  type FlowAction,
  type FlowState,
  openLocationId,
  takenDestinations,
} from "../../../lib/movements/flow";
import {
  exceedsBalance,
  type MovementKind,
  movementRules,
} from "../../../lib/movements/rules";
import { itemBalance, type Store } from "../../../lib/store";
import Icon from "../../Icon";
import { SearchableSelect } from "../../SearchableSelect";
import { IconButton, TextField } from "../../ui";
import { StepSection } from "../StepContent";
import { ItemAvatar, localized } from "../WizardComponents";

export function DetailsStep({
  store,
  type,
  flow,
  balancesKnown,
  dispatch,
}: {
  store: Store;
  type: MovementKind;
  flow: FlowState;
  /** False when the source location's stock is unknown to this role. */
  balancesKnown: boolean;
  dispatch: Dispatch<FlowAction>;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const rules = movementRules[type];
  const { source, selected, drafts } = flow;
  const locationIds = store.locations.map((entry) => entry.id);

  // One page per selected item, so the operator fills a single item at a time.
  const currentItem = store.items.find(
    (entry) => entry.id === detailsItemId(flow),
  );
  const pageItems = currentItem ? [currentItem.id] : [];
  const pageLabel = `${localizeDigits(String(flow.detailPage + 1))} / ${localizeDigits(
    String(selected.length),
  )}`;

  const updateLine = (
    itemId: string,
    index: number,
    patch: Partial<FlowState["drafts"][string][number]>,
  ) => dispatch({ type: "updateRow", itemId, index, patch });

  const exceedsStock = (itemId: string) =>
    balancesKnown &&
    exceedsBalance(
      type,
      drafts[itemId] ?? [],
      itemBalance(store, itemId, source),
    );

  const openDestination = (itemId: string) => {
    const locationId = openLocationId(locationIds, flow, itemId);
    return store.locations.find((entry) => entry.id === locationId);
  };

  return (
    <StepSection
      title={rules.needsReason ? t("setUsage") : t("setDetails")}
      subtitle={`${pageLabel} · ${currentItem ? localized(currentItem, locale) : t("item")}`}
    >
      <div className="draft-list">
        {pageItems.map((itemId) => {
          const item = store.items.find((entry) => entry.id === itemId)!;
          return (
            <div className="draft-group" key={itemId}>
              <article className="draft-card">
                <div className="draft-card__header">
                  <strong className="draft-card__title">
                    {localized(item, locale)}
                  </strong>
                  {source && balancesKnown && (
                    <span className="draft-card__balance">
                      <small>{t("stockBalance")}</small>
                      <strong>
                        {formatNumber(
                          itemBalance(store, item.id, source),
                          locale,
                        )}{" "}
                        {t(item.unit)}
                      </strong>
                    </span>
                  )}
                  <ItemAvatar item={item} />
                </div>
              </article>
              <section className="split-card">
                <div
                  className="allocation-row allocation-head"
                  aria-hidden="true"
                >
                  <span>{t("quantity")}</span>
                  {rules.needsDestination && <span>{t("destination")}</span>}
                  {rules.needsReason && <span>{t("reason")}</span>}
                  <span />
                </div>
                {(drafts[itemId] ?? []).map((line, index) => {
                  const selectedReason = store.reasons.find(
                    (reason) => reason.id === line.reason,
                  );
                  return (
                    <div className="allocation-row" key={index}>
                      <div className="flex flex-col gap-1 w-full min-w-0">
                        <Label className="allocation-label">
                          {t("quantity")}
                        </Label>
                        <DecimalInput
                          value={line.quantity}
                          onValueChange={(val: string) =>
                            updateLine(itemId, index, { quantity: val })
                          }
                          unitLabel={t(item.unit)}
                          locale={locale === "fa" ? "fa-IR" : "en-US"}
                          placeholder={localizeDigits("0")}
                          className="h-10 text-sm rounded-lg border-border bg-card text-foreground"
                        />
                      </div>
                      {rules.needsDestination && (
                        <div className="flex flex-col gap-1 w-full min-w-0">
                          <Label className="allocation-label">
                            {t("destination")}
                          </Label>
                          <Select
                            value={line.destination || undefined}
                            onValueChange={(val: string) =>
                              updateLine(itemId, index, { destination: val })
                            }
                          >
                            <SelectTrigger className="w-full h-10 text-sm rounded-lg border-border bg-card text-foreground">
                              <SelectValue placeholder={t("destination")} />
                            </SelectTrigger>
                            <SelectContent className="rounded-xl border border-border bg-card shadow-lg z-50 max-h-60">
                              {store.locations
                                .filter(
                                  (entry) =>
                                    entry.id !== source &&
                                    (entry.id === line.destination ||
                                      !takenDestinations(flow, itemId).has(
                                        entry.id,
                                      )),
                                )
                                .map((location) => (
                                  <SelectItem
                                    key={location.id}
                                    value={location.id}
                                    className="text-sm"
                                  >
                                    {localized(location, locale)}
                                  </SelectItem>
                                ))}
                            </SelectContent>
                          </Select>
                        </div>
                      )}
                      {rules.needsReason && (
                        <div className="flex flex-col gap-1 w-full min-w-0">
                          <Label className="allocation-label">
                            {t("reason")}
                          </Label>
                          <SearchableSelect
                            value={line.reason}
                            onValueChange={(val: string) =>
                              updateLine(itemId, index, { reason: val })
                            }
                            options={store.reasons
                              .filter((reason) => reason.type === type)
                              .map((reason) => ({
                                id: reason.id,
                                label: localized(reason, locale),
                              }))}
                            placeholder={t("chooseReason")}
                            searchPlaceholder={t("searchReasons")}
                            className="w-full h-10 text-sm rounded-lg border-border bg-card text-foreground"
                          />
                        </div>
                      )}
                      {selectedReason?.isOther && (
                        <div className="w-full col-span-full mt-1.5">
                          <TextField
                            label={t("otherDescription")}
                            value={line.description}
                            onChange={(event) =>
                              updateLine(itemId, index, {
                                description: event.target.value,
                              })
                            }
                          />
                        </div>
                      )}
                      {(drafts[itemId]?.length ?? 0) > 1 && (
                        <IconButton
                          icon="close"
                          label={t("remove")}
                          onClick={() =>
                            dispatch({ type: "removeRow", itemId, index })
                          }
                        />
                      )}
                    </div>
                  );
                })}
                {exceedsStock(itemId) && (
                  <p
                    className="text-sm font-medium text-destructive"
                    role="alert"
                  >
                    {t("insufficientStock")}
                  </p>
                )}
                {rules.splitsItem && openDestination(itemId) && (
                  <button
                    type="button"
                    className="text-action"
                    onClick={() => {
                      const open = openDestination(itemId);
                      if (open)
                        dispatch({
                          type: "addRow",
                          itemId,
                          destination: open.id,
                        });
                    }}
                  >
                    <Icon name="plus" />
                    {t("addAllocation")}
                  </button>
                )}
              </section>
            </div>
          );
        })}
      </div>
    </StepSection>
  );
}
