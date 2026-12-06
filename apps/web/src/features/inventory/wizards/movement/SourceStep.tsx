"use client";

import { StepSection } from "../../../../components/wizards/StepContent";
import { LocationSelector } from "../../../../components/wizards/WizardComponents";
import { useI18n } from "../../../../lib/i18n";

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
