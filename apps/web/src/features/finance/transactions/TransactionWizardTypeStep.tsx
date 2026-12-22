import { SelectableOptionCard } from "@manovaspace/ui";
import Icon, { type IconName } from "../../../components/Icon";
import { StepSection } from "../../../components/wizards/StepContent";
import type { CreateEntryKind } from "../../../lib/entry-rules";
import { useI18n } from "../../../lib/i18n";

const ENTRY_TYPE_OPTIONS: ReadonlyArray<{
  kind: CreateEntryKind;
  icon: IconName;
  labelKey: "entryTypeOut" | "entryTypeIn" | "entryTypeTransfer";
  descKey: "entryTypeOutDesc" | "entryTypeInDesc" | "entryTypeTransferDesc";
}> = [
  {
    kind: "out",
    icon: "receipt",
    labelKey: "entryTypeOut",
    descKey: "entryTypeOutDesc",
  },
  {
    kind: "in",
    icon: "arrowIn",
    labelKey: "entryTypeIn",
    descKey: "entryTypeInDesc",
  },
  {
    kind: "transfer",
    icon: "transfer",
    labelKey: "entryTypeTransfer",
    descKey: "entryTypeTransferDesc",
  },
];

/**
 * Step 2 of the wizard: focused single-screen transaction direction picker.
 * All 3 options always render; disallowed types are shown muted/disabled.
 */
export function TransactionWizardTypeStep({
  entryType,
  allowedEntryTypes,
  onSelect,
}: {
  entryType: CreateEntryKind;
  allowedEntryTypes: readonly CreateEntryKind[];
  onSelect: (next: CreateEntryKind) => void;
}) {
  const { t } = useI18n();

  return (
    <StepSection
      title={t("stepEntryType")}
      subtitle={t("stepEntryTypeSubtitle")}
    >
      <div className="space-y-3">
        {ENTRY_TYPE_OPTIONS.map((option) => {
          const allowed = allowedEntryTypes.includes(option.kind);
          const selected = allowed && entryType === option.kind;
          return (
            <SelectableOptionCard
              key={option.kind}
              name="transaction-wizard-entry-type"
              value={option.kind}
              selected={selected}
              disabled={!allowed}
              onSelect={() => {
                if (allowed) onSelect(option.kind);
              }}
              icon={<Icon name={option.icon} className="size-5" />}
              label={t(option.labelKey)}
              description={
                allowed ? t(option.descKey) : t("entryTypeNoPermission")
              }
            />
          );
        })}
      </div>
    </StepSection>
  );
}
