"use client";

import {
  Button,
  DecimalInput,
  EntityPagination,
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
import { LoadingSpinner } from "../loading/LoadingSpinner";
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
    source: t("source"),
    items: t("items"),
    details: t(needsReason ? "setUsage" : "setDetails"),
    review: t("review"),
  };
  const [step, setStep] = useState(0);
  const [source, setSource] = useState("");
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
    paginatedItems: availableItems,
    page: safePage,
    setPage,
    totalPages,
  } = useAdaptiveList(candidateItems, {
    filter: (item, q) =>
      localized(item, locale).toLowerCase().includes(q.toLowerCase()),
    threshold: 10,
    pageSize: 10,
  });

  const toggleItem = (itemId: string) => {
    if (singleItem) {
      // One item per movement: the selection is the whole step, so advance.
      setSelected([itemId]);
      setDrafts({ [itemId]: [createDraftLine()] });
      setStep((currentStep) => currentStep + 1);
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
        [itemId]: [createDraftLine()],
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

  // A location appears once per item: each allocation is a distinct destination.
  const takenDestinations = (itemId: string) =>
    new Set((drafts[itemId] ?? []).map((line) => line.destination));
  const openDestination = (itemId: string) =>
    store.locations.find(
      (entry) =>
        entry.id !== source && !takenDestinations(itemId).has(entry.id),
    );

  const addAllocation = (itemId: string) => {
    const open = openDestination(itemId);
    if (!open) return;
    setDrafts((currentDrafts) => ({
      ...currentDrafts,
      [itemId]: [...(currentDrafts[itemId] ?? []), createDraftLine(open.id)],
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

  const detailsValid = selected.every((itemId) => {
    const destinations = (drafts[itemId] ?? []).map((line) => line.destination);
    if (
      (type === "receive" || type === "transfer") &&
      new Set(destinations).size !== destinations.length
    )
      return false;
    return drafts[itemId]?.every((line) => {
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
    });
  });

  const canContinue =
    (current === "source" && Boolean(source)) ||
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
      {current === "source" && (
        <WizardSection
          title={t("chooseSource")}
          subtitle={
            type === "transfer"
              ? t("transferHint")
              : type === "waste"
                ? t("wasteHint")
                : t("consumeHint")
          }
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
            {!availableItems.length &&
              (query ? (
                <EmptyState
                  title={t("noItemsFound")}
                  description={t("noItemsFoundHint")}
                />
              ) : needsSource ? (
                <EmptyState
                  title={t("noStockInLocation")}
                  description={t("noStockForOperation")}
                  action={
                    <Button variant="outline" size="sm" onClick={goBack}>
                      {t("chooseAnotherLocation")}
                    </Button>
                  }
                />
              ) : (
                <EmptyState
                  title={t("noItemsYet")}
                  description={t("noItemsYetHint")}
                />
              ))}
          </div>
          {totalPages > 1 && (
            <EntityPagination
              page={safePage}
              totalPages={totalPages}
              prevLabel={locale === "fa" ? "قبلی" : "Previous"}
              nextLabel={locale === "fa" ? "بعدی" : "Next"}
              pageOf={({ page: p, total: tot }) =>
                locale === "fa" ? `صفحه ${p} از ${tot}` : `Page ${p} of ${tot}`
              }
              onPageChange={setPage}
              locale={locale === "fa" ? "fa-IR" : "en-US"}
            />
          )}
        </WizardSection>
      )}
      {current === "details" && (
        <WizardSection
          title={needsReason ? t("setUsage") : t("setDetails")}
          subtitle={`${formatNumber(selected.length, locale)} ${t("selected")}`}
        >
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
                    <div
                      className="allocation-row allocation-head"
                      aria-hidden="true"
                    >
                      <span>{t("quantity")}</span>
                      {(type === "receive" || type === "transfer") && (
                        <span>{t("destination")}</span>
                      )}
                      {needsReason && <span>{t("reason")}</span>}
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
                              unitLabel={item ? t(item.unit) : undefined}
                              locale={locale === "fa" ? "fa-IR" : "en-US"}
                              placeholder={localizeDigits("0")}
                              className="h-10 text-sm rounded-lg border-border bg-card text-foreground"
                            />
                          </div>
                          {(type === "receive" || type === "transfer") && (
                            <div className="flex flex-col gap-1 w-full min-w-0">
                              <Label className="allocation-label">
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
                                    .filter(
                                      (entry) =>
                                        entry.id !== source &&
                                        (entry.id === line.destination ||
                                          !takenDestinations(itemId).has(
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
                          {needsReason && (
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
                    {!singleItem && openDestination(itemId) && (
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
      {current !== "source" && !(current === "items" && singleItem) && (
        <WizardFooter>
          <SubmitError message={submitState.error} />
          <Button
            className="button--wide"
            disabled={current !== "review" && !canContinue}
            aria-busy={submitState.pending || undefined}
            onClick={() =>
              current === "review" ? submit() : setStep(step + 1)
            }
          >
            {submitState.pending && <LoadingSpinner size="sm" tone="inverse" />}
            {current === "review" ? t("submit") : t("continue")}
          </Button>
        </WizardFooter>
      )}
    </WizardShell>
  );
}

export default MovementWizard;
