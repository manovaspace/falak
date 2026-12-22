"use client";

import { ProgressiveDialog } from "@manovaspace/ui";
import { useCallback, useMemo, useRef, useState } from "react";
import { useWatch } from "react-hook-form";
import { useDialog } from "../../../components/Dialog";
import { SuccessContent } from "../../../components/wizards/StepContent";
import { useSubmitState } from "../../../components/wizards/WizardComponents";
import { useI18n } from "../../../lib/i18n";
import {
  type ItemPickerState,
  initialItemPickerState,
} from "../../../lib/item-picker";
import { transactionToBatch } from "../../../lib/movements/batch";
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
} from "../../../lib/movements/flow";
import {
  type MovementRequestKey,
  requestKeyFor,
  stableSignature,
} from "../../../lib/movements/request-key";
import { movementRules } from "../../../lib/movements/rules";
import { actionMeta, operationTitles } from "../../../lib/operations";
import type {
  ActionType,
  InventoryTransaction,
  Store,
  User,
} from "../../../lib/store";
import { applyServerErrors, useZodForm } from "../../../shared/forms";
import { useSelectedItemsAt } from "../api/wizard-queries";
import {
  MOVEMENT_WIZARD_SERVER_ERRORS,
  type MovementWizardValidationContext,
  movementWizardFormDefaults,
  movementWizardFormSchema,
} from "../model/movement-wizard-form";
import { DetailsStep } from "./movement/DetailsStep";
import { ItemsStep } from "./movement/ItemsStep";
import { ReviewStep } from "./movement/ReviewStep";
import { SourceStep } from "./movement/SourceStep";

export interface MovementWizardProps {
  type: Exclude<ActionType, "adjust">;
  store: Store;
  user: User;
  onSubmit: (transaction: InventoryTransaction) => Promise<void>;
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
    details: t("stepDetails"),
    review: t("review"),
  };
  const [nav, setNav] = useState<{ step: MovementStep; detailPage: number }>(
    () => {
      const initial = initialFlow(type);
      return { step: initial.step, detailPage: initial.detailPage };
    },
  );
  const navRef = useRef(nav);
  navRef.current = nav;

  const validationCtxRef = useRef<MovementWizardValidationContext>({
    kind: type,
    balance: () => Number.POSITIVE_INFINITY,
    reasonNeedsText: () => false,
  });
  const getValidationContext = useCallback(() => validationCtxRef.current, []);
  const schema = useMemo(
    () => movementWizardFormSchema(getValidationContext),
    [getValidationContext],
  );
  const { form, submit: handleZodSubmit } = useZodForm(schema, {
    defaultValues: movementWizardFormDefaults(),
    reValidateMode: "onSubmit",
  });
  const watched = useWatch({ control: form.control });
  const flow: FlowState = {
    step: nav.step,
    source: watched.source ?? "",
    selected: watched.selected ?? [],
    drafts: (watched.drafts as FlowState["drafts"] | undefined) ?? {},
    detailPage: nav.detailPage,
  };

  // Names and the stock at the source for the items already chosen. Stock is
  // read at the source the operator chose, so a change of source is re-read.
  const picked = useSelectedItemsAt(flow.selected, flow.source);
  const sourceKnown =
    movementRules[type].needsSource && picked.status === "ready";
  // Undefined when the source stock is unknown (not read yet, failed, or not
  // returned to this role). Unknown never limits a draw: the server still
  // rejects a draw larger than the stock it holds.
  const stockAt = (itemId: string): number | undefined =>
    sourceKnown ? picked.stock(itemId) : undefined;
  const flowContext: FlowContext = {
    kind: type,
    balance: (itemId) => stockAt(itemId) ?? Number.POSITIVE_INFINITY,
    reasonNeedsText: (reasonId) =>
      Boolean(store.reasons.find((entry) => entry.id === reasonId)?.isOther),
  };
  validationCtxRef.current = flowContext;

  const dispatch = (action: FlowAction) => {
    const currentNav = navRef.current;
    const currentValues = form.getValues();
    const currentFlow: FlowState = {
      step: currentNav.step,
      source: currentValues.source,
      selected: currentValues.selected,
      drafts: currentValues.drafts,
      detailPage: currentNav.detailPage,
    };
    const next = reduceFlow(currentFlow, action, flowContext);
    if (next.source !== currentFlow.source) {
      form.setValue("source", next.source, { shouldDirty: true });
    }
    if (next.selected !== currentFlow.selected) {
      form.setValue("selected", next.selected, { shouldDirty: true });
    }
    if (next.drafts !== currentFlow.drafts) {
      form.setValue("drafts", next.drafts, { shouldDirty: true });
    }
    if (
      next.step !== currentNav.step ||
      next.detailPage !== currentNav.detailPage
    ) {
      const nextNav = { step: next.step, detailPage: next.detailPage };
      navRef.current = nextNav;
      setNav(nextNav);
    }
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
    if (submitState.storageMismatch) {
      submitState.reset();
      form.clearErrors("root");
    }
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

  const submit = handleZodSubmit(
    async (formValues) => {
      const submittedFlow: FlowState = {
        ...flow,
        source: formValues.source,
        selected: formValues.selected,
        drafts: formValues.drafts,
      };
      const draft: InventoryTransaction = {
        id: "",
        type,
        userId: user.id,
        createdAt: new Date().toISOString(),
        lines: movementLines(submittedFlow, type),
      };
      // The signature covers the batch body; request_id keeps its fixed empty
      // placeholder, so only a change to the draft changes the signature.
      const key = requestKeyFor(
        requestKey.current,
        stableSignature(transactionToBatch(draft)),
      );
      requestKey.current = key;
      form.clearErrors("root");
      const done = await submitState.run(async () => {
        try {
          await onSubmit({ ...draft, id: key.id });
        } catch (failure) {
          applyServerErrors(form, failure, MOVEMENT_WIZARD_SERVER_ERRORS);
          throw failure;
        }
      });
      if (done) setComplete(true);
    },
    (errors) => {
      const message =
        errors.source?.message ?? errors.selected?.message ?? "actionInvalid";
      form.setError("root", { type: "validation", message });
    },
  );

  if (complete) {
    return (
      <ProgressiveDialog
        open
        onClose={onClose}
        title={t(operationTitles[type])}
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
      title={t(operationTitles[type])}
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
          value={flow.source}
          onChoose={(locationId) =>
            dispatch({ type: "chooseSource", locationId })
          }
        />
      )}
      {current === "items" && (
        <ItemsStep
          balancesVisible={store.balancesVisible}
          canManageCatalog={store.canManageCatalog}
          type={type}
          source={flow.source}
          picker={picker}
          onPickerChange={setPicker}
          selected={flow.selected}
          onToggle={(itemId) => dispatch({ type: "toggleItem", itemId })}
          onClear={() => dispatch({ type: "clearSelection" })}
          onAnotherLocation={goBack}
        />
      )}
      {current === "details" && (
        <DetailsStep
          store={store}
          type={type}
          flow={flow}
          picked={picked}
          stockAt={stockAt}
          dispatch={dispatch}
        />
      )}
      {current === "review" && (
        <ReviewStep store={store} type={type} flow={flow} picked={picked} />
      )}
    </ProgressiveDialog>
  );
}

export default MovementWizard;
