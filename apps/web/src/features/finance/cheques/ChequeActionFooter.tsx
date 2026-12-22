"use client";

import type { Cheque } from "@falak/core/api/generated";
import { Button } from "@manovaspace/ui";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@manovaspace/ui/experimental";
import Link from "next/link";
import Icon from "../../../components/Icon";
import { useI18n } from "../../../lib/i18n";
import { useCan } from "../../../shared/capabilities";
import {
  type ChequeActionButton,
  chequeActionButtons,
  splitActions,
} from "./model/actions";

/**
 * The sheet footer. Its transition buttons are exactly `allowed_actions` from
 * the cheque; the UI never computes them. Contextual follow-up / replacement /
 * supplier-payment shortcuts are appended when permitted.
 */
export function ChequeActionButtons({
  cheque,
  onAction,
}: {
  cheque: Cheque;
  onAction?: (kind: string, cheque: Cheque) => void;
}) {
  const { t } = useI18n();
  const can = useCan();
  const baseButtons = chequeActionButtons(
    cheque.allowed_actions,
    cheque.direction,
  );
  const extraButtons: ChequeActionButton[] = [];
  if (
    cheque.status === "bounced" &&
    (can("finance.cheques.write") || can("finance.cheques.settle"))
  ) {
    extraButtons.push({ kind: "follow_up", labelKey: "chequesActionFollowUp" });
  }
  if (
    cheque.allowed_actions.includes("return") &&
    can("finance.cheques.settle")
  ) {
    extraButtons.push({ kind: "replace", labelKey: "chequesActionReplace" });
  }

  const { primary, more } = splitActions([...baseButtons, ...extraButtons]);
  const showPaySupplier =
    cheque.direction === "received" &&
    cheque.status === "transferred" &&
    can("finance.payments.record");

  if (!primary && !showPaySupplier) return null;
  const run = (button: ChequeActionButton) => onAction?.(button.kind, cheque);
  const title = onAction ? undefined : t("chequesActionComingSoon");
  return (
    <div className="flex w-full items-center justify-end gap-2">
      {showPaySupplier && (
        <Button asChild variant="outline" size="touch">
          <Link href="/finance/transactions">
            {t("chequesActionPaySupplier")}
          </Link>
        </Button>
      )}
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
      {primary && (
        <Button
          type="button"
          size="touch"
          disabled={!onAction}
          title={title}
          onClick={() => run(primary)}
        >
          {t(primary.labelKey)}
        </Button>
      )}
    </div>
  );
}
