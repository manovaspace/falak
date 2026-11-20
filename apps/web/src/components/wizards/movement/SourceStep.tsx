"use client";

import { useI18n } from "../../../lib/i18n";
import { StepSection } from "../StepContent";
import { LocationSelector } from "../WizardComponents";

export function SourceStep({
  value,
  onChoose,
}: {
  value: string;
  onChoose: (locationId: string) => void;
}) {
  const { t } = useI18n();
  return (
    <StepSection title={t("chooseSource")}>
      <LocationSelector value={value} onChange={onChoose} />
    </StepSection>
  );
}
