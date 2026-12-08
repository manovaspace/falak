"use client";

import type { Cheque } from "@falak/core/api/generated";
import { Button } from "@manovaspace/ui";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@manovaspace/ui/experimental";
import Icon from "../../../components/Icon";
import { useI18n } from "../../../lib/i18n";
import {
  type ChequeActionButton,
  chequeActionButtons,
  splitActions,
} from "./model/actions";

/**
 * The sheet footer. Its buttons are exactly `allowed_actions` from the cheque;
 * the UI never computes them. `onAction` runs a transition; without it the
 * buttons stay visible but disabled, because transition flows are built by
 * the later cheque screens.
 */
export function ChequeActionButtons({
  cheque,
  onAction,
}: {
  cheque: Cheque;
  onAction?: (kind: string, cheque: Cheque) => void;
}) {
  const { t } = useI18n();
  const { primary, more } = splitActions(
    chequeActionButtons(cheque.allowed_actions, cheque.direction),
  );
  if (!primary) return null;
  const run = (button: ChequeActionButton) => onAction?.(button.kind, cheque);
  const title = onAction ? undefined : t("chequesActionComingSoon");
  return (
    <div className="flex w-full items-center justify-end gap-2">
      {more.length > 0 && (
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button
              type="button"
              variant="ghost"
              size="icon-touch"
              aria-label={t("chequesActionsMore")}
              title={t("chequesActionsMore")}
              disabled={!onAction}
            >
              <Icon name="more" className="size-5" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            {more.map((button) => (
              <DropdownMenuItem
                key={button.kind}
                disabled={!onAction}
                onSelect={() => run(button)}
              >
                {t(button.labelKey)}
              </DropdownMenuItem>
            ))}
          </DropdownMenuContent>
        </DropdownMenu>
      )}
      <Button
        type="button"
        size="touch"
        disabled={!onAction}
        title={title}
        onClick={() => run(primary)}
      >
        {t(primary.labelKey)}
      </Button>
    </div>
  );
}
