import { Button } from "@manovaspace/ui";
import type { CreateEntryKind } from "../../../lib/entry-rules";
import { useI18n } from "../../../lib/i18n";
import { EntryTypeMarker } from "./EntryTypeMarker";

const ENTRY_TYPE_LABEL_KEYS: Record<
  CreateEntryKind,
  "entryTypeOut" | "entryTypeIn" | "entryTypeTransfer"
> = {
  out: "entryTypeOut",
  in: "entryTypeIn",
  transfer: "entryTypeTransfer",
};

/** Compact summary banner on Step 3 showing the selected transaction type from Step 2. */
export function TransactionWizardTypeBanner({
  entryType,
  onBackToType,
}: {
  entryType: CreateEntryKind;
  onBackToType?: () => void;
}) {
  const { t } = useI18n();
  return (
    <div
      data-testid="wizard-entry-type-summary"
      className="px-3 py-2 rounded-xl border border-border bg-card/80 flex items-center justify-between gap-3 mb-4 shadow-2xs"
    >
      <div className="flex items-center gap-2.5 min-w-0">
        <EntryTypeMarker type={entryType} />
        <div className="flex flex-col min-w-0 text-start">
          <span className="text-xs text-muted-foreground">
            {t("stepEntryType")}
          </span>
          <span className="text-sm font-semibold text-foreground truncate">
            {t(ENTRY_TYPE_LABEL_KEYS[entryType])}
          </span>
        </div>
      </div>
      {onBackToType && (
        <Button
          type="button"
          variant="link"
          size="touch"
          onClick={onBackToType}
          className="shrink-0"
        >
          {t("change")}
        </Button>
      )}
    </div>
  );
}
