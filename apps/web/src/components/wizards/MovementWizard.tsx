"use client";

import {
  Button,
  DecimalInput,
  Label,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useMemo, useState } from "react";
import { useI18n } from "../../lib/i18n";
import { actionMeta } from "../../lib/operations";
import {
  type ActionType,
  itemBalance,
  type MovementLine,
  type Store,
  type Transaction,
  type User,
} from "../../lib/store";
import { useAdaptiveList } from "../../lib/useAdaptiveList";
import { useDialog } from "../Dialog";
import Icon from "../Icon";
import { SearchableSelect } from "../SearchableSelect";
import { EmptyState, IconButton, SearchField, TextField } from "../ui";
import {
  createDraftLine,
  type DraftLine,
  formatNumber,
  ItemAvatar,
  ItemSelectCard,
  LocationSelector,
  localized,
  ReviewContext,
  SubmitError,
  SuccessPage,
  useSubmitState,
  WizardFooter,
  WizardSection,
  WizardShell,
} from "./WizardComponents";

export interface MovementWizardProps {
  type: Exclude<ActionType, "adjust">;
  store: Store;
  user: User;
  onSubmit: (transaction: Transaction) => Promise<void>;
  onClose: () => void;
}

export function MovementWizard({
  type,
  store,
  user,
  onSubmit,
  onClose,
}: MovementWizardProps) {
  const { locale, t, localizeDigits } = useI18n();
  const dialog = useDialog();
  const needsSource = type !== "receive";
  // The API takes a reason only on waste, and one item per transfer, waste or
  // consume. Receive may spread several items across locations.
  const needsReason = type === "waste";
  const singleItem = type !== "receive";
  const submitState = useSubmitState();
  type StepKey = "source" | "items" | "details" | "review";
  const steps: StepKey[] = needsSource
    ? ["source", "items", "details", "review"]
    : ["items", "details", "review"];
  const stepTitles: Record<StepKey, string> = {
    source: type === "transfer" ? t("routeCorridor") : t("source"),
    items: t("items"),
    details: t(needsReason ? "setUsage" : "setDetails"),
    review: t("review"),
  };
  const [step, setStep] = useState(0);
  const [source, setSource] = useState("");
  const [defaultDestination, setDefaultDestination] = useState<string>(() => {
    if (type === "receive") {
      return store.locations[0]?.id || "";
    }
    return "";
  });
  const [selected, setSelected] = useState<string[]>([]);
  const [drafts, setDrafts] = useState<Record<string, DraftLine[]>>({});
  const [complete, setComplete] = useState(false);

  const current = steps[step];
  const candidateItems = useMemo(
    () =>
      store.items.filter(
        (item) =>
          item.active !== false &&
          (!needsSource || itemBalance(store, item.id, source) > 0),
      ),
    [store, needsSource, source],
  );

  const {
    query,
    setQuery,
    shouldShowSearch,
    visibleItems: availableItems,
    hasMore,
    loadMore,
    remainingCount,
  } = useAdaptiveList(candidateItems, {
    filter: (item, q) =>
      localized(item, locale).toLowerCase().includes(q.toLowerCase()),
    threshold: 6,
    chunkSize: 12,
  });

  const toggleItem = (itemId: string) => {
    if (singleItem) {
      setSelected([itemId]);
      setDrafts({ [itemId]: [createDraftLine(defaultDestination)] });
      return;
    }
    if (selected.includes(itemId)) {
      setSelected(selected.filter((id) => id !== itemId));
      return;
    }
    setSelected([...selected, itemId]);
    if (!drafts[itemId]) {
      setDrafts((currentDrafts) => ({
        ...currentDrafts,
        [itemId]: [createDraftLine(defaultDestination)],
      }));
    }
  };

  const updateLine = (
    itemId: string,
    index: number,
    patch: Partial<DraftLine>,
  ) => {
    setDrafts((currentDrafts) => ({
      ...currentDrafts,
      [itemId]: (currentDrafts[itemId] ?? []).map((line, lineIndex) =>
        lineIndex === index ? { ...line, ...patch } : line,
      ),
    }));
  };

  const addAllocation = (itemId: string) => {
    setDrafts((currentDrafts) => ({
      ...currentDrafts,
      [itemId]: [
        ...(currentDrafts[itemId] ?? []),
        createDraftLine(defaultDestination),
      ],
    }));
  };

  const removeAllocation = (itemId: string, index: number) => {
    setDrafts((currentDrafts) => ({
      ...currentDrafts,
      [itemId]: (currentDrafts[itemId] ?? []).filter(
        (_, lineIndex) => lineIndex !== index,
      ),
    }));
  };

  const requested = (itemId: string) =>
    (drafts[itemId] ?? []).reduce(
      (sum, line) => sum + (Number(line.quantity) || 0),
      0,
    );
  const exceedsBalance = (itemId: string) =>
    needsSource && requested(itemId) > itemBalance(store, itemId, source);

  const detailsValid = selected.every((itemId) =>
    drafts[itemId]?.every((line) => {
      if (!(Number(line.quantity) > 0)) return false;
      if (exceedsBalance(itemId)) return false;
      if (type === "receive" || type === "transfer")
        return Boolean(line.destination) && line.destination !== source;
      if (needsReason) {
        const reason = store.reasons.find((entry) => entry.id === line.reason);
        return (
          Boolean(line.reason) &&
          (!reason?.isOther || Boolean(line.description.trim()))
        );
      }
      return true;
    }),
  );

  const canContinue =
    (current === "source" &&
      (type === "transfer"
        ? Boolean(source && defaultDestination && defaultDestination !== source)
        : Boolean(source))) ||
    (current === "items" && selected.length > 0) ||
    (current === "details" && detailsValid);

  // Non-destructive back navigation: preserves entered quantities and selections
  // so operators can review earlier steps without data loss.
  const goBack = () => {
    setStep((currentStep) => Math.max(0, currentStep - 1));
  };

  const attemptClose = async () => {
    if (step === 0 && !selected.length && !source) return onClose();
    const accepted = await dialog.confirm({
      title: t("exitTitle"),
      body: t("exitBody"),
      confirmLabel: t("exit"),
      tone: "danger",
    });
    if (accepted) onClose();
  };

  const submit = async () => {
    const lines: MovementLine[] = selected.flatMap((itemId) =>
      (drafts[itemId] ?? []).map((line) => ({
        itemId,
        quantity: Number(line.quantity),
        from: needsSource ? source : undefined,
        to:
          type === "receive" || type === "transfer"
            ? line.destination
            : undefined,
        reasonId: needsReason ? line.reason : undefined,
        description: line.description || undefined,
      })),
    );
    const done = await submitState.run(() =>
      onSubmit({
        id: crypto.randomUUID(),
        type,
        userId: user.id,
        createdAt: new Date().toISOString(),
        lines,
      }),
    );
    if (done) setComplete(true);
  };

  if (complete) {
    return (
      <SuccessPage
        title={t(`${type}Success` as "receiveSuccess")}
        icon={actionMeta[type].icon}
        onClose={onClose}
      />
    );
  }

  return (
    <WizardShell
      title={t(type)}
      step={step}
      total={steps.length}
      stepLabels={steps.map((key) => stepTitles[key])}
      onBack={step ? goBack : attemptClose}
      onClose={attemptClose}
    >
      {current === "source" && type === "transfer" && (
        <WizardSection title={t("routeCorridor")} subtitle={t("transferHint")}>
          <div className="space-y-4">
            <div className="space-y-2">
              <Label className="text-xs font-semibold text-foreground">
                1. {t("routeFrom")}
              </Label>
              <LocationSelector
                store={store}
                value={source}
                onChange={(locationId) => {
                  setSource(locationId);
                  if (defaultDestination === locationId) {
                    setDefaultDestination("");
                  }
                }}
              />
            </div>

            {source && (
              <div className="space-y-2 pt-3 border-t border-border">
                <Label className="text-xs font-semibold text-foreground">
                  2. {t("routeTo")}
                </Label>
                <div className="location-grid">
                  {store.locations
                    .filter((entry) => entry.id !== source)
                    .map((location) => (
                      <button
                        type="button"
                        key={location.id}
                        className={
                          defaultDestination === location.id
                            ? "location-card is-selected"
                            : "location-card"
                        }
                        onClick={() => {
                          setDefaultDestination(location.id);
                          setStep(1);
                        }}
                      >
                        <span>
                          <Icon name="location" />
                        </span>
                        <strong>{localized(location, locale)}</strong>
                        {defaultDestination === location.id && (
                          <Icon name="check" />
                        )}
                      </button>
                    ))}
                </div>
              </div>
            )}
          </div>
        </WizardSection>
      )}
      {current === "source" && type !== "transfer" && (
        <WizardSection
          title={t("chooseSource")}
          subtitle={type === "waste" ? t("wasteHint") : t("consumeHint")}
        >
          <LocationSelector
            store={store}
            value={source}
            onChange={(locationId) => {
              setSource(locationId);
              setStep((currentStep) => currentStep + 1);
            }}
          />
        </WizardSection>
      )}
      {current === "items" && (
        <WizardSection
          title={t("chooseItems")}
          subtitle={
            source
              ? localized(
                  store.locations.find((entry) => entry.id === source)!,
                  locale,
                )
              : t(`${type}Hint` as "receiveHint")
          }
        >
          {shouldShowSearch && (
            <SearchField
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder={t("searchItems")}
              autoFocus
            />
          )}
          <div className="entity-list selection-list">
            {availableItems.map((item) => (
              <ItemSelectCard
                key={item.id}
                item={item}
                store={store}
                source={source}
                selected={selected.includes(item.id)}
                onClick={() => toggleItem(item.id)}
              />
            ))}
            {!availableItems.length && <EmptyState title={t("noResults")} />}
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
        </WizardSection>
      )}
      {current === "details" && (
        <WizardSection
          title={needsReason ? t("setUsage") : t("setDetails")}
          subtitle={`${formatNumber(selected.length, locale)} ${t("selected")}`}
        >
          {type === "receive" && store.locations.length > 0 && (
            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2 p-3 rounded-xl border border-border bg-card/70 mb-3 shadow-2xs">
              <div className="flex items-center gap-2 min-w-0">
                <div className="size-6 rounded-md bg-primary/10 text-primary flex items-center justify-center shrink-0">
                  <Icon name="arrowIn" className="size-3.5" />
                </div>
                <span className="text-xs font-semibold text-foreground shrink-0">
                  {t("defaultDestination")}:
                </span>
              </div>
              <Select
                value={defaultDestination}
                onValueChange={(val: string) => {
                  setDefaultDestination(val);
                  setDrafts((currentDrafts) => {
                    const next = { ...currentDrafts };
                    for (const k of Object.keys(next)) {
                      next[k] = (next[k] ?? []).map((line) => ({
                        ...line,
                        destination: val,
                      }));
                    }
                    return next;
                  });
                }}
              >
                <SelectTrigger className="h-8 text-xs min-w-[150px] rounded-lg border-border bg-card text-foreground">
                  <SelectValue placeholder={t("destination")} />
                </SelectTrigger>
                <SelectContent className="rounded-xl border border-border bg-card shadow-lg z-50 max-h-60">
                  {store.locations.map((loc) => (
                    <SelectItem key={loc.id} value={loc.id} className="text-xs">
                      {localized(loc, locale)}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
          )}
          <div className="draft-list">
            {selected.map((itemId) => {
              const item = store.items.find((entry) => entry.id === itemId)!;
              return (
                <div className="draft-group" key={itemId}>
                  <article className="draft-card">
                    <div className="draft-card__header">
                      <strong className="draft-card__title">
                        {localized(item, locale)}
                      </strong>
                      {source && (
                        <span className="draft-card__balance">
                          <small>{t("balance")}</small>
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
                    {(drafts[itemId] ?? []).map((line, index) => {
                      const selectedReason = store.reasons.find(
                        (reason) => reason.id === line.reason,
                      );
                      return (
                        <div className="allocation-row" key={index}>
                          <div className="flex flex-col gap-1 w-full min-w-0">
                            <Label className="text-xs font-semibold text-foreground">
                              {t("quantity")}
                            </Label>
                            <DecimalInput
                              value={line.quantity}
                              onValueChange={(val: string) =>
                                updateLine(itemId, index, { quantity: val })
                              }
                              unitLabel={item ? t(item.unit) : undefined}
                              locale={locale === "fa" ? "fa-IR" : "en-US"}
                              placeholder={localizeDigits("0")}
                              className="h-10 text-sm rounded-lg border-border bg-card text-foreground"
                            />
                          </div>
                          {(type === "receive" || type === "transfer") && (
                            <div className="flex flex-col gap-1 w-full min-w-0">
                              <Label className="text-xs font-semibold text-foreground">
                                {t("destination")}
                              </Label>
                              <Select
                                value={line.destination || undefined}
                                onValueChange={(val: string) =>
                                  updateLine(itemId, index, {
                                    destination: val,
                                  })
                                }
                              >
                                <SelectTrigger className="w-full h-10 text-sm rounded-lg border-border bg-card text-foreground">
                                  <SelectValue placeholder={t("destination")} />
                                </SelectTrigger>
                                <SelectContent className="rounded-xl border border-border bg-card shadow-lg z-50 max-h-60">
                                  {store.locations
                                    .filter((entry) => entry.id !== source)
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
                          {needsReason && (
                            <div className="flex flex-col gap-1 w-full min-w-0">
                              <Label className="text-xs font-semibold text-foreground">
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
                              onClick={() => removeAllocation(itemId, index)}
                            />
                          )}
                        </div>
                      );
                    })}
                    {exceedsBalance(itemId) && (
                      <p
                        className="text-sm font-medium text-destructive"
                        role="alert"
                      >
                        {t("insufficientStock")}
                      </p>
                    )}
                    {!singleItem && (
                      <button
                        type="button"
                        className="text-action"
                        onClick={() => addAllocation(itemId)}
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
        </WizardSection>
      )}
      {current === "review" && (
        <WizardSection title={t("review")} subtitle={t("reviewHint")}>
          {source && (
            <ReviewContext
              icon="location"
              label={type === "transfer" ? t("routeFrom") : t("source")}
              value={localized(
                store.locations.find((entry) => entry.id === source)!,
                locale,
              )}
            />
          )}
          {type === "transfer" && defaultDestination && (
            <ReviewContext
              icon="arrowIn"
              label={t("routeTo")}
              value={localized(
                store.locations.find(
                  (entry) => entry.id === defaultDestination,
                )!,
                locale,
              )}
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
                        {formatNumber(Number(line.quantity), locale)}{" "}
                        {t(item.unit)}
                      </strong>
                      <span>
                        {type === "receive" || type === "transfer"
                          ? localized(
                              store.locations.find(
                                (entry) => entry.id === line.destination,
                              )!,
                              locale,
                            )
                          : needsReason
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
        </WizardSection>
      )}
      {current !== "source" && (
        <WizardFooter>
          <SubmitError message={submitState.error} />
          <Button
            className="button--wide"
            disabled={
              (current !== "review" && !canContinue) || submitState.pending
            }
            onClick={() =>
              current === "review" ? submit() : setStep(step + 1)
            }
          >
            {current === "review" ? t("submit") : t("continue")}
          </Button>
        </WizardFooter>
      )}
    </WizardShell>
  );
}

export default MovementWizard;
