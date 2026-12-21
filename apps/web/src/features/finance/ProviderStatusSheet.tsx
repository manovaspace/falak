"use client";

import {
  Alert,
  AlertDescription,
  Button,
  SelectableOptionCard,
} from "@manovaspace/ui";
import { ResponsiveSheet } from "@manovaspace/ui/experimental";
import { type RefObject, useEffect, useState } from "react";
import { useI18n } from "../../lib/i18n";
import {
  type ApiErrorMessageKey,
  apiErrorMessageKey,
} from "../../shared/errors";
import { formatNumber } from "../../shared/format";
import type { Provider } from "./model/providers";

const PROVIDER_STATUS_RADIO_NAME = "provider-status";

type ProviderStatusErrorKey = ApiErrorMessageKey | "partySaveFailed";

function statusErrorCopyKey(error: unknown): ProviderStatusErrorKey {
  const key = apiErrorMessageKey(error);
  return key === "actionFailedFallback" ? "partySaveFailed" : key;
}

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
  const [draftActive, setDraftActive] = useState(provider.isActive);
  const [errorKey, setErrorKey] = useState<ProviderStatusErrorKey | null>(null);

  useEffect(() => {
    if (open) {
      setDraftActive(provider.isActive);
      setErrorKey(null);
    }
  }, [open, provider.isActive]);

  const changed = draftActive !== provider.isActive;
  const deactivating = changed && !draftActive;
  const activating = changed && draftActive;
  const hasOpenBalance = unpaidCount > 0 || remainingToman > 0;

  const handleOpenChange = (nextOpen: boolean) => {
    if (!nextOpen && !pending) {
      onClose();
    }
  };

  const handleCommit = async () => {
    if (!changed || pending) return;
    setErrorKey(null);
    try {
      await onSubmit(draftActive);
    } catch (err) {
      setErrorKey(statusErrorCopyKey(err));
    }
  };

  return (
    <ResponsiveSheet
      open={open}
      onOpenChange={handleOpenChange}
      presentation="bottom"
      title={t("providerStatusTitle")}
      description={provider.name}
      closeLabel={t("close")}
      preventClose={pending}
      returnFocus={returnFocus}
      footer={
        <div className="flex w-full flex-row gap-2">
          <Button
            type="button"
            variant="secondary"
            size="touch"
            className="flex-1"
            disabled={pending}
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            variant={deactivating ? "destructive" : "default"}
            size="touch"
            className="flex-2"
            disabled={!changed || pending}
            onClick={() => void handleCommit()}
          >
            {draftActive ? t("activateProvider") : t("deactivateProvider")}
          </Button>
        </div>
      }
    >
      <div className="space-y-4">
        <div
          role="radiogroup"
          aria-label={t("providerStatusTitle")}
          className="space-y-2"
        >
          <SelectableOptionCard
            name={PROVIDER_STATUS_RADIO_NAME}
            value="active"
            selected={draftActive}
            disabled={pending}
            onSelect={() => {
              setDraftActive(true);
              setErrorKey(null);
            }}
            label={t("active")}
            description={t("providerStatusActiveDesc")}
          />
          <SelectableOptionCard
            name={PROVIDER_STATUS_RADIO_NAME}
            value="inactive"
            selected={!draftActive}
            disabled={pending}
            onSelect={() => {
              setDraftActive(false);
              setErrorKey(null);
            }}
            label={t("inactive")}
            description={t("providerStatusInactiveDesc")}
          />
        </div>

        {deactivating && (
          <Alert variant="warning">
            <AlertDescription className="space-y-1.5">
              <p className="m-0">{t("deactivateProviderBody")}</p>
              {hasOpenBalance && (
                <p className="m-0">
                  {unpaidCount > 0
                    ? t("providerStatusOpenBalanceHint")
                        .replace("{n}", localizeDigits(String(unpaidCount)))
                        .replace(
                          "{amount}",
                          formatNumber(remainingToman, locale),
                        )
                    : t("providerStatusOpenBalanceAmountHint").replace(
                        "{amount}",
                        formatNumber(remainingToman, locale),
                      )}
                </p>
              )}
            </AlertDescription>
          </Alert>
        )}

        {activating && (
          <Alert variant="default">
            <AlertDescription>
              {t("providerStatusReactivateHint")}
            </AlertDescription>
          </Alert>
        )}

        {errorKey && (
          <Alert variant="destructive" role="alert">
            <AlertDescription>{t(errorKey)}</AlertDescription>
          </Alert>
        )}
      </div>
    </ResponsiveSheet>
  );
}
