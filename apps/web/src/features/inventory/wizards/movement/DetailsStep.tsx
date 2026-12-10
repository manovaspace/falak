"use client";

import {
  Button,
  Combobox,
  cn,
  DecimalInput,
  EmptyState,
  Label,
} from "@manovaspace/ui";
import type { Dispatch } from "react";
import Icon from "../../../../components/Icon";
import { InlineLoadError } from "../../../../components/InlineLoadError";
import { IconButton, TextField } from "../../../../components/ui";
import { StepSection } from "../../../../components/wizards/StepContent";
import {
  ItemAvatar,
  LocationSearchSelect,
  localized,
} from "../../../../components/wizards/WizardComponents";
import { useI18n } from "../../../../lib/i18n";
import { defaultInventoryListState } from "../../../../lib/inventory-list";
import {
  detailsItemId,
  type FlowAction,
  type FlowState,
  openLocationId,
  takenDestinations,
} from "../../../../lib/movements/flow";
import {
  exceedsBalance,
  type MovementKind,
  movementRules,
} from "../../../../lib/movements/rules";
import type { Store } from "../../../../lib/store";
import { formatNumber } from "../../../../shared/format";
import { useInventoryLocationsPage } from "../../api/inventory";
import { useNames } from "../../api/lookups";
import type { SelectedItems } from "../../api/wizard-queries";

/** How many locations are offered as the next open destination for receive. */
const OPEN_DESTINATION_PAGE_SIZE = 20;

export function DetailsStep({
  store,
  type,
  flow,
  picked,
  stockAt,
  dispatch,
}: {
  /** Reasons are read from here; locations and items come from `picked` and names. */
  store: Store;
  type: MovementKind;
  flow: FlowState;
  /** The selected items, by id, with names. */
  picked: SelectedItems;
  /** Stock of an item at the source; undefined when unknown. */
  stockAt: (itemId: string) => number | undefined;
  dispatch: Dispatch<FlowAction>;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const rules = movementRules[type];
  const { source, selected, drafts } = flow;
  const destinations = selected.flatMap((itemId) =>
    (drafts[itemId] ?? []).map((row) => row.destination),
  );
  const names = useNames({
    itemIds: [],
    locationIds: [source, ...destinations],
  });
  // Receive may add an allocation to any open location. The next open one is
  // taken from the first page of locations (name order), not the whole list.
  const openPage = useInventoryLocationsPage(
    {
      ...defaultInventoryListState,
      page: 1,
      size: OPEN_DESTINATION_PAGE_SIZE,
    },
    rules.splitsItem,
    true,
  );
  const openIds = openPage.items.map((location) => location.id);
  const labelOf = (locationId: string) => {
    const location = names.location(locationId);
    return location ? localized(location, locale) : "";
  };

  // One page per selected item, so the operator fills a single item at a time.
  const currentItemId = detailsItemId(flow);
  const item = currentItemId ? picked.item(currentItemId) : undefined;
  const currentStock = currentItemId ? stockAt(currentItemId) : undefined;
  const overStock =
    currentItemId !== undefined &&
    currentStock !== undefined &&
    exceedsBalance(type, drafts[currentItemId] ?? [], currentStock);
  const pageLabel = `${localizeDigits(String(flow.detailPage + 1))} / ${localizeDigits(
    String(selected.length),
  )}`;

  const updateLine = (
    itemId: string,
    index: number,
    patch: Partial<FlowState["drafts"][string][number]>,
  ) => dispatch({ type: "updateRow", itemId, index, patch });

  return (
    <StepSection
      title={
        rules.needsReason
          ? t("setUsage")
          : rules.needsDestination
            ? t("setDetails")
            : t("setConsumeDetails")
      }
      subtitle={`${pageLabel} · ${item ? localized(item, locale) : t("item")}`}
    >
      {!item &&
        currentItemId &&
        (picked.status === "error" ? (
          <InlineLoadError
            message={t("listLoadFailed")}
            onRetry={picked.retry}
          />
        ) : (
          <EmptyState title={t("loading")} />
        ))}
      {item && currentItemId && (
        <div className="grid gap-3">
          <div className="grid gap-2">
            <article className="rounded-md border border-border bg-card p-4 shadow-sm">
              <div className="flex items-center gap-3">
                <strong className="min-w-0 flex-1">
                  {localized(item, locale)}
                </strong>
                {source && currentStock !== undefined && (
                  <span className="grid flex-1 gap-0.5 text-center">
                    <small className="text-xs text-muted-foreground">
                      {t("stockBalance")}
                    </small>
                    <strong>
                      {formatNumber(currentStock, locale)} {t(item.unit)}
                    </strong>
                  </span>
                )}
                <ItemAvatar item={item} />
              </div>
            </article>
            <section className="rounded-md border border-border bg-card p-4 shadow-sm">
              <div
                className="grid grid-cols-12 items-end gap-2.5 max-[35rem]:grid-cols-2 max-[30rem]:hidden"
                aria-hidden="true"
              >
                <span className="col-span-4 text-xs font-semibold text-muted-foreground max-[35rem]:col-span-1">
                  {t("quantity")}
                </span>
                {rules.needsDestination && (
                  <span className="col-span-8 text-xs font-semibold text-muted-foreground max-[35rem]:col-span-1">
                    {t("destination")}
                  </span>
                )}
                {rules.needsReason && (
                  <span className="col-span-8 text-xs font-semibold text-muted-foreground max-[35rem]:col-span-1">
                    {t("reason")}
                  </span>
                )}
              </div>
              {(drafts[item.id] ?? []).map((line, index) => {
                const selectedReason = store.reasons.find(
                  (reason) => reason.id === line.reason,
                );
                const itemId = item.id;
                const hasRemove = (drafts[itemId]?.length ?? 0) > 1;
                return (
                  <div
                    className={cn(
                      "grid grid-cols-12 items-end gap-2.5 max-[35rem]:grid-cols-2 max-[30rem]:grid-cols-1 max-[30rem]:gap-3",
                      index > 0 && "mt-3 border-t border-border pt-3",
                    )}
                    key={index}
                  >
                    <div className="col-span-4 flex w-full min-w-28 flex-col gap-1 max-[35rem]:col-span-1 max-[35rem]:min-w-0">
                      <div className="sr-only max-[30rem]:not-sr-only">
                        <Label>{t("quantity")}</Label>
                      </div>
                      <DecimalInput
                        value={line.quantity}
                        onValueChange={(val: string) =>
                          updateLine(itemId, index, { quantity: val })
                        }
                        unitLabel={t(item.unit)}
                        locale={locale === "fa" ? "fa-IR" : "en-US"}
                        placeholder={localizeDigits("0")}
                      />
                    </div>
                    {rules.needsDestination && (
                      <div className="col-span-8 flex items-end gap-2.5 max-[35rem]:col-span-1">
                        <div className="flex min-w-0 flex-1 flex-col gap-1">
                          <div className="sr-only max-[30rem]:not-sr-only">
                            <Label>{t("destination")}</Label>
                          </div>
                          <LocationSearchSelect
                            value={line.destination}
                            valueLabel={labelOf(line.destination)}
                            placeholder={t("destination")}
                            exclude={[
                              source,
                              ...[...takenDestinations(flow, itemId)].filter(
                                (id) => id !== line.destination,
                              ),
                            ]}
                            onChange={(destination) =>
                              updateLine(itemId, index, { destination })
                            }
                            className="w-full h-10 text-sm rounded-lg border-border bg-card text-foreground"
                          />
                        </div>
                        {hasRemove && (
                          <IconButton
                            icon="close"
                            label={t("remove")}
                            onClick={() =>
                              dispatch({ type: "removeRow", itemId, index })
                            }
                          />
                        )}
                      </div>
                    )}
                    {rules.needsReason && (
                      <div className="col-span-8 flex w-full min-w-0 flex-col gap-1 max-[35rem]:col-span-1">
                        <div className="sr-only max-[30rem]:not-sr-only">
                          <Label>{t("reason")}</Label>
                        </div>
                        <Combobox
                          trigger="button"
                          size="lg"
                          value={line.reason}
                          onChange={(val) =>
                            updateLine(itemId, index, { reason: val })
                          }
                          options={store.reasons
                            .filter((reason) => reason.type === type)
                            .map((reason) => ({
                              value: reason.id,
                              label: localized(reason, locale),
                            }))}
                          placeholder={t("chooseReason")}
                          searchPlaceholder={t("searchReasons")}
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
                    {!rules.needsDestination && hasRemove && (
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
              {overStock && (
                <p
                  className="text-sm font-medium text-destructive"
                  role="alert"
                >
                  {t("insufficientStock")}
                </p>
              )}
              {rules.splitsItem && openLocationId(openIds, flow, item.id) && (
                <div className="mt-4">
                  <Button
                    type="button"
                    variant="link"
                    size="xs"
                    onClick={() => {
                      const open = openLocationId(openIds, flow, item.id);
                      if (open)
                        dispatch({
                          type: "addRow",
                          itemId: item.id,
                          destination: open,
                        });
                    }}
                  >
                    <Icon name="plus" />
                    {t("addAllocation")}
                  </Button>
                </div>
              )}
            </section>
          </div>
        </div>
      )}
    </StepSection>
  );
}
