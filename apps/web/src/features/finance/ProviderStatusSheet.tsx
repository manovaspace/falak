"use client";

import type { RefObject } from "react";
import { useI18n } from "../../lib/i18n";
import { formatNumber } from "../../shared/format";
import { EntityStatusSheet } from "./EntityStatusSheet";
import type { Provider } from "./model/providers";

const PROVIDER_STATUS_RADIO_NAME = "provider-status";

/**
 * Dedicated sheet to activate or deactivate a provider. Explains what changes
 * in pickers, reassures about open unpaid balances, and maps API conflicts
 * (such as `409 provider_name_taken`) inline while keeping the sheet open.
 */
export function ProviderStatusSheet({
  open,
  provider,
  pending,
  unpaidCount = 0,
  remainingToman = 0,
  returnFocus,
  onClose,
  onSubmit,
}: {
  open: boolean;
  provider: Provider;
  pending: boolean;
  unpaidCount?: number;
  remainingToman?: number;
  returnFocus?: RefObject<HTMLElement | null>;
  onClose: () => void;
  onSubmit: (isActive: boolean) => Promise<void>;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const hasOpenBalance = unpaidCount > 0 || remainingToman > 0;

  return (
    <EntityStatusSheet
      open={open}
      radioName={PROVIDER_STATUS_RADIO_NAME}
      title={t("providerStatusTitle")}
      entityName={provider.name}
      isActive={provider.isActive}
      pending={pending}
      activeDescription={t("providerStatusActiveDesc")}
      inactiveDescription={t("providerStatusInactiveDesc")}
      deactivateBody={t("deactivateProviderBody")}
      deactivateExtraWarning={
        hasOpenBalance ? (
          <p className="m-0">
            {unpaidCount > 0
              ? t("providerStatusOpenBalanceHint")
                  .replace("{n}", localizeDigits(String(unpaidCount)))
                  .replace("{amount}", formatNumber(remainingToman, locale))
              : t("providerStatusOpenBalanceAmountHint").replace(
                  "{amount}",
                  formatNumber(remainingToman, locale),
                )}
          </p>
        ) : undefined
      }
      reactivateHint={t("providerStatusReactivateHint")}
      activateLabel={t("activateProvider")}
      deactivateLabel={t("deactivateProvider")}
      returnFocus={returnFocus}
      onClose={onClose}
      onSubmit={onSubmit}
    />
  );
}
