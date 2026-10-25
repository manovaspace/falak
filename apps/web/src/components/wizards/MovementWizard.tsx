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
import { useState } from "react";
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
import { useDialog } from "../Dialog";
import Icon from "../Icon";
import { Button, EmptyState, IconButton, SearchField, TextField } from "../ui";
import {
  createDraftLine,
  type DraftLine,
  formatNumber,
  ItemAvatar,
  ItemSelectCard,
  LocationSelector,
  localized,
  ReviewContext,
  SuccessPage,
  WizardFooter,
  WizardSection,
  WizardShell,
} from "./WizardComponents";

export interface MovementWizardProps {
  type: Exclude<ActionType, "adjust">;
  store: Store;
  user: User;
  onSubmit: (transaction: Transaction) => void;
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
  const needsReason = type === "waste" || type === "consume";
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
  const [query, setQuery] = useState("");
  const [complete, setComplete] = useState(false);

  const current = steps[step];
  const availableItems = store.items.filter((item) => {
    const matches = localized(item, locale)
      .toLowerCase()
      .includes(query.toLowerCase());
    return (
      matches && (!needsSource || itemBalance(store, item.id, source) !== 0)
    );
  });

  const toggleItem = (itemId: string) => {
    if (selected.includes(itemId)) {
      setSelected(selected.filter((id) => id !== itemId));
      setDrafts((currentDrafts) => {
        const next = { ...currentDrafts };
        delete next[itemId];
        return next;
      });
      return;
    }
    setSelected([...selected, itemId]);
    setDrafts((currentDrafts) => ({
      ...currentDrafts,
      [itemId]: [createDraftLine()],
    }));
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
      [itemId]: [...(currentDrafts[itemId] ?? []), createDraftLine()],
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

  const detailsValid = selected.every((itemId) =>
    drafts[itemId]?.every((line) => {
      if (!(Number(line.quantity) > 0)) return false;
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
    (current === "items" && selected.length > 0) ||
    (current === "details" && detailsValid);

  // Going back discards what was entered on the step being left, so the
  // next visit starts clean instead of mixing old choices with new ones.
  const goBack = () => {
    if (current === "items") {
      setSource("");
      setSelected([]);
      setDrafts({});
      setQuery("");
    } else if (current === "details") {
      setDrafts(
        Object.fromEntries(
          selected.map((itemId) => [itemId, [createDraftLine()]]),
        ),
      );
    }
    setStep(step - 1);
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
    const insufficient =
      needsSource &&
      selected.some((itemId) => {
        const requested = lines
          .filter((line) => line.itemId === itemId)
          .reduce((sum, line) => sum + line.quantity, 0);
        return requested > itemBalance(store, itemId, source);
      });
    if (insufficient) {
      const proceed = await dialog.confirm({
        title: t("insufficientTitle"),
        body: t("insufficientBody"),
        confirmLabel: t("continueAnyway"),
        tone: "warning",
      });
      if (!proceed) return;
    }
    onSubmit({
      id: crypto.randomUUID(),
      type,
      userId: user.id,
      createdAt: new Date().toISOString(),
      lines,
      flagged: insufficient,
    });
    setComplete(true);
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
          <SearchField
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder={t("searchItems")}
            autoFocus
          />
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
                              <Select
                                value={line.reason || undefined}
                                onValueChange={(val: string) =>
                                  updateLine(itemId, index, { reason: val })
                                }
                              >
                                <SelectTrigger className="w-full h-10 text-sm rounded-lg border-border bg-card text-foreground">
                                  <SelectValue
                                    placeholder={t("chooseReason")}
                                  />
                                </SelectTrigger>
                                <SelectContent className="rounded-xl border border-border bg-card shadow-lg z-50 max-h-60">
                                  {store.reasons
                                    .filter((reason) => reason.type === type)
                                    .map((reason) => (
                                      <SelectItem
                                        key={reason.id}
                                        value={reason.id}
                                        className="text-sm"
                                      >
                                        {localized(reason, locale)}
                                      </SelectItem>
                                    ))}
                                </SelectContent>
                              </Select>
                            </div>
                          )}
                          {selectedReason?.isOther && (
                            <TextField
                              label={t("otherDescription")}
                              value={line.description}
                              onChange={(event) =>
                                updateLine(itemId, index, {
                                  description: event.target.value,
                                })
                              }
                            />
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
                    <button
                      type="button"
                      className="text-action"
                      onClick={() => addAllocation(itemId)}
                    >
                      <Icon name="plus" />
                      {type === "receive" || type === "transfer"
                        ? t("addAllocation")
                        : t("addReasonLine")}
                    </button>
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
              label={t("source")}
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
                          : localized(
                              store.reasons.find(
                                (entry) => entry.id === line.reason,
                              )!,
                              locale,
                            )}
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
          <Button
            className="button--wide"
            disabled={current !== "review" && !canContinue}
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
