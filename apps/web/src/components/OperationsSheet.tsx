"use client";

import { useI18n } from "../lib/i18n";
import { actionMeta, operationTitles } from "../lib/operations";
import type { ActionType } from "../lib/store";
import Icon from "./Icon";
import Sheet from "./Sheet";

type OperationsSheetProps = {
  actions: ActionType[];
  onSelect: (action: ActionType) => void;
  onClose: () => void;
};

export default function OperationsSheet({
  actions,
  onSelect,
  onClose,
}: OperationsSheetProps) {
  const { t } = useI18n();

  return (
    <Sheet
      title={t("quickOperations")}
      subtitle={t("chooseOperation")}
      onClose={onClose}
    >
      <div className="sheet-list">
        {actions.map((action) => {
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
        })}
      </div>
    </Sheet>
  );
}
