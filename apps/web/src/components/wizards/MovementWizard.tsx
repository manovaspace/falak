"use client";

import { ProgressiveDialog } from "@manovaspace/ui";
import { useMemo, useRef, useState } from "react";
import { useSourceBalances } from "../../lib/data/inventory";
import { useI18n } from "../../lib/i18n";
import {
  type ItemPickerState,
  initialItemPickerState,
} from "../../lib/item-picker";
import { transactionToBatch } from "../../lib/movements/batch";
import {
  allDetailsValid,
  canContinue,
  type FlowAction,
  type FlowContext,
  type FlowState,
  initialFlow,
  isPristine,
  type MovementStep,
  movementLines,
  reduceFlow,
  stepIndex,
  stepsFor,
} from "../../lib/movements/flow";
import {
  type MovementRequestKey,
  requestKeyFor,
  stableSignature,
} from "../../lib/movements/request-key";
import { movementRules } from "../../lib/movements/rules";
import { actionMeta } from "../../lib/operations";
import {
  type ActionType,
  itemBalance,
  type Store,
  type Transaction,
  type User,
} from "../../lib/store";
import { useDialog } from "../Dialog";
import { DetailsStep } from "./movement/DetailsStep";
import { ItemsStep } from "./movement/ItemsStep";
import { ReviewStep } from "./movement/ReviewStep";
import { SourceStep } from "./movement/SourceStep";
import { SuccessContent } from "./StepContent";
import { useSubmitState } from "./WizardComponents";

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
  const { t } = useI18n();
  const dialog = useDialog();
  const submitState = useSubmitState();
  const [complete, setComplete] = useState(false);
  // One idempotency key per draft, reused when the operator retries the same
  // submission.
  const requestKey = useRef<MovementRequestKey | null>(null);
  // Selection and search live here, so they survive back navigation.
  const [picker, setPicker] = useState<ItemPickerState>(initialItemPickerState);

  const steps = stepsFor(type);
  const stepTitles: Record<MovementStep, string> = {
    source: t("source"),
    items: t("items"),
    details: t(movementRules[type].needsReason ? "setUsage" : "setDetails"),
    review: t("review"),
  };
  // Roles that cannot read the whole balance table still read the balance of
  // the location the movement leaves from, so the flow sees exactly that.
  const [flow, setFlow] = useState<FlowState>(() => initialFlow(type));
  const dispatch = (action: FlowAction) =>
    setFlow((state) => reduceFlow(state, action, flowContext));
  const sourceBalances = useSourceBalances(flow.source, !store.balancesVisible);
  const balancesKnown =
    store.balancesVisible || sourceBalances.status === "ready";
  const flowStore = useMemo<Store>(
    () =>
      store.balancesVisible
        ? store
        : { ...store, balances: sourceBalances.balances },
    [store, sourceBalances.balances],
  );
  const flowContext: FlowContext = {
    kind: type,
    // Unlimited when the balance is unknown: the server still rejects a draw
    // larger than the stock it holds.
    balance: (itemId, locationId) =>
      balancesKnown
        ? itemBalance(flowStore, itemId, locationId)
        : Number.POSITIVE_INFINITY,
    reasonNeedsText: (reasonId) =>
      Boolean(store.reasons.find((entry) => entry.id === reasonId)?.isOther),
  };
  const index = stepIndex(flow, type);
  const current = flow.step;
  const proceed = canContinue(flow, flowContext);
  const nextItemPending =
    current === "details" && flow.detailPage < flow.selected.length - 1;
  const validToSubmit = allDetailsValid(flow, flowContext);
  const currentIndex = steps.indexOf(current);
  const dialogSteps = steps.map((id, order) => ({
    id,
    label: stepTitles[id],
    parts:
      id === "details" && flow.selected.length > 1
        ? {
            completed:
              order < currentIndex
                ? flow.selected.length
                : order === currentIndex
                  ? Math.min(flow.detailPage + 1, flow.selected.length)
                  : 0,
            total: flow.selected.length,
          }
        : undefined,
  }));
  const labels = {
    close: t("close"),
    // A storage mismatch is only fixed by another destination, so the footer's
    // secondary action says so while that error is showing.
    back: submitState.storageMismatch ? t("changeDestination") : t("back"),
    steps: t("wizardSteps"),
  };

  // Non-destructive back navigation: the reducer keeps every entered value.
  const goBack = () => dispatch({ type: "back" });

  const backFromError = () => {
    // Choosing another destination answers the storage error; the retry that
    // belongs to it must not stay on the details step.
    if (submitState.storageMismatch) submitState.reset();
    goBack();
  };

  const attemptClose = async () => {
    if (isPristine(flow, type)) return onClose();
    const accepted = await dialog.confirm({
      title: t("exitTitle"),
      body: t("exitBody"),
      confirmLabel: t("exit"),
      tone: "danger",
    });
    if (accepted) onClose();
  };

  const submit = async () => {
    const draft: Transaction = {
      id: "",
      type,
      userId: user.id,
      createdAt: new Date().toISOString(),
      lines: movementLines(flow, type),
    };
    // The signature covers the batch body; request_id keeps its fixed empty
    // placeholder, so only a change to the draft changes the signature.
    const key = requestKeyFor(
      requestKey.current,
      stableSignature(transactionToBatch(draft)),
    );
    requestKey.current = key;
    const done = await submitState.run(() =>
      onSubmit({ ...draft, id: key.id }),
    );
    if (done) setComplete(true);
  };

  if (complete) {
    return (
      <ProgressiveDialog
        open
        onClose={onClose}
        title={t(type)}
        steps={dialogSteps}
        stepIndex={steps.length - 1}
        primaryAction={{ label: t("returnHome"), onClick: onClose }}
        labels={labels}
      >
        <SuccessContent
          icon={actionMeta[type].icon}
          title={t(`${type}Success` as "receiveSuccess")}
          message={t("done")}
        />
      </ProgressiveDialog>
    );
  }

  return (
    <ProgressiveDialog
      open
      onClose={attemptClose}
      title={t(type)}
      steps={dialogSteps}
      stepIndex={index}
      progress="segments"
      focusKey={`${current}:${flow.detailPage}`}
      onBack={backFromError}
      primaryAction={{
        label:
          current === "review"
            ? t("submit")
            : nextItemPending
              ? t("nextItem")
              : t("continue"),
        onClick: () =>
          current === "review" ? submit() : dispatch({ type: "continue" }),
        disabled: current === "review" ? !validToSubmit : !proceed,
        pending: submitState.pending,
      }}
      error={submitState.error}
      errorAction={{
        label: t("retry"),
        onClick: submit,
        pending: submitState.pending,
      }}
      labels={labels}
    >
      {current === "source" && (
        <SourceStep
          store={store}
          type={type}
          value={flow.source}
          onChoose={(locationId) =>
            dispatch({ type: "chooseSource", locationId })
          }
        />
      )}
      {current === "items" && (
        <ItemsStep
          store={flowStore}
          type={type}
          source={flow.source}
          picker={picker}
          onPickerChange={setPicker}
          selected={flow.selected}
          balanceStatus={sourceBalances.status}
          onToggle={(itemId) => dispatch({ type: "toggleItem", itemId })}
          onClear={() => dispatch({ type: "clearSelection" })}
          onAnotherLocation={goBack}
        />
      )}
      {current === "details" && (
        <DetailsStep
          store={flowStore}
          type={type}
          flow={flow}
          balancesKnown={balancesKnown}
          dispatch={dispatch}
        />
      )}
      {current === "review" && (
        <ReviewStep store={flowStore} type={type} flow={flow} />
      )}
    </ProgressiveDialog>
  );
}

export default MovementWizard;
