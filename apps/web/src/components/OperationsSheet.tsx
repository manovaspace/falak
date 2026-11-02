"use client";

import { useI18n } from "../lib/i18n";
import { actionMeta, operationTitles } from "../lib/operations";
import type { OperationAction } from "../lib/store";
import Icon from "./Icon";
import ResponsiveSheet from "./Sheet";

type OperationsSheetProps = {
  actions: OperationAction[];
  onSelect: (action: OperationAction) => void;
  onClose: () => void;
};

export default function OperationsSheet({
  actions,
  onSelect,
  onClose,
}: OperationsSheetProps) {
  const { t } = useI18n();

  const standardMovementActions: OperationAction[] = [
    "receive",
    "transfer",
    "consume",
    "waste",
  ];
  const primaryActions = standardMovementActions.filter((a) =>
    actions.includes(a),
  );
  const hasAdjust = actions.includes("adjust");
  const hasReceipt = actions.includes("receipt");

  const renderOption = (action: OperationAction) => {
    const meta = actionMeta[action];
    return (
      <button
        key={action}
        type="button"
        className="sheet-option"
        onClick={() => onSelect(action)}
      >
        <span className={`sheet-option__icon action-card--${meta.tone}`}>
          <Icon name={meta.icon} />
        </span>
        <span className="sheet-option__copy">
          <strong>{t(operationTitles[action])}</strong>
          <small>{t(`${action}Hint` as "receiveHint")}</small>
        </span>
      </button>
    );
  };

  return (
    <ResponsiveSheet
      title={t("quickOperations")}
      subtitle={t("chooseOperation")}
      onClose={onClose}
    >
      <div className="sheet-list">
        {primaryActions.map(renderOption)}

        {hasAdjust && (
          <>
            <hr className="sheet-separator" />
            {renderOption("adjust")}
          </>
        )}

        {hasReceipt && (
          <>
            <hr className="sheet-separator" />
            {renderOption("receipt")}
          </>
        )}
      </div>
    </ResponsiveSheet>
  );
}
