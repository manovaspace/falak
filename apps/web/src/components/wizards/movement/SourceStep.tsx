"use client";

import { useI18n } from "../../../lib/i18n";
import type { MovementKind } from "../../../lib/movements/rules";
import type { Store } from "../../../lib/store";
import { StepSection } from "../StepContent";
import { LocationSelector } from "../WizardComponents";

export function SourceStep({
  store,
  type,
  value,
  onChoose,
}: {
  store: Store;
  type: MovementKind;
  value: string;
  onChoose: (locationId: string) => void;
}) {
  const { t } = useI18n();
  const hint =
    type === "transfer"
      ? t("transferHint")
      : type === "waste"
        ? t("wasteHint")
        : t("consumeHint");
  return (
    <StepSection title={t("chooseSource")} subtitle={hint}>
      <LocationSelector store={store} value={value} onChange={onChoose} />
    </StepSection>
  );
}
