"use client";

import {
  Alert,
  AlertDescription,
  Button,
  SelectableOptionCard,
} from "@manovaspace/ui";
import { ResponsiveSheet } from "@manovaspace/ui/experimental";
import { type ReactNode, type RefObject, useEffect, useState } from "react";
import Icon from "../../components/Icon";
import { ToneBadge } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import {
  type ApiErrorMessageKey,
  apiErrorMessageKey,
} from "../../shared/errors";
import { PartyFact } from "./PartyFact";

type EntityStatusErrorKey = ApiErrorMessageKey | "partySaveFailed";

function statusErrorCopyKey(error: unknown): EntityStatusErrorKey {
  const key = apiErrorMessageKey(error);
  return key === "actionFailedFallback" ? "partySaveFailed" : key;
}

/**
 * Status fact inside a detail grid. Renders a static fact when read-only and
 * a full-width touch button with chevron when editable.
 */
export function EntityStatusField({
  isActive,
  editable,
  triggerRef,
  onOpen,
  className,
}: {
  isActive: boolean;
  editable: boolean;
  triggerRef?: RefObject<HTMLButtonElement | null>;
  onOpen?: () => void;
  className?: string;
}) {
  const { t } = useI18n();
  if (!editable || !onOpen) {
    return (
      <PartyFact label={t("status")} className={className}>
        {isActive ? t("active") : t("inactive")}
      </PartyFact>
    );
  }
  return (
    <div
      className={[
        "rounded-lg bg-muted/40 [&>button]:h-auto [&>button]:min-h-11 [&>button]:whitespace-normal [&>button]:p-2.5",
        className,
      ]
        .filter(Boolean)
        .join(" ")}
    >
      <Button
        ref={triggerRef}
        type="button"
        variant="ghost"
        size="touch"
        onClick={onOpen}
        className="w-full justify-between gap-2"
      >
        <span className="min-w-0 text-start">
          <span className="block text-xs font-normal text-muted-foreground">
            {t("status")}
          </span>
          <span className="mt-1 inline-flex">
            <ToneBadge tone={isActive ? "success" : "neutral"}>
              {isActive ? t("active") : t("inactive")}
            </ToneBadge>
          </span>
        </span>
        <Icon
          name="chevron"
          className="size-4 shrink-0 text-muted-foreground rtl:-scale-x-100"
        />
      </Button>
    </div>
  );
}

/**
 * Shared bottom sheet to activate or deactivate a finance entity (provider,
 * account, party, category). Explains picker effects, keeps commit disabled
 * until selection changes, and maps API errors inline while staying open.
 */
export function EntityStatusSheet({
  open,
  radioName,
  title,
  entityName,
  isActive,
  pending,
  activeDescription,
  inactiveDescription,
  deactivateBody,
  deactivateExtraWarning,
  reactivateHint,
  activateLabel,
  deactivateLabel,
  returnFocus,
  onClose,
  onSubmit,
}: {
  open: boolean;
  radioName: string;
  title: string;
  entityName: string;
  isActive: boolean;
  pending: boolean;
  activeDescription: string;
  inactiveDescription: string;
  deactivateBody: string;
  deactivateExtraWarning?: ReactNode;
  reactivateHint: string;
  activateLabel: string;
  deactivateLabel: string;
  returnFocus?: RefObject<HTMLElement | null>;
  onClose: () => void;
  onSubmit: (isActive: boolean) => Promise<void>;
}) {
  const { t } = useI18n();
  const [draftActive, setDraftActive] = useState(isActive);
  const [errorKey, setErrorKey] = useState<EntityStatusErrorKey | null>(null);

  useEffect(() => {
    if (open) {
      setDraftActive(isActive);
      setErrorKey(null);
    }
  }, [open, isActive]);

  const changed = draftActive !== isActive;
  const deactivating = changed && !draftActive;
  const activating = changed && draftActive;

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
      title={title}
      description={entityName}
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
            {draftActive ? activateLabel : deactivateLabel}
          </Button>
        </div>
      }
    >
      <div className="space-y-4">
        <div role="radiogroup" aria-label={title} className="space-y-2">
          <SelectableOptionCard
            name={radioName}
            value="active"
            selected={draftActive}
            disabled={pending}
            onSelect={() => {
              setDraftActive(true);
              setErrorKey(null);
            }}
            label={t("active")}
            description={activeDescription}
          />
          <SelectableOptionCard
            name={radioName}
            value="inactive"
            selected={!draftActive}
            disabled={pending}
            onSelect={() => {
              setDraftActive(false);
              setErrorKey(null);
            }}
            label={t("inactive")}
            description={inactiveDescription}
          />
        </div>

        {deactivating && (
          <Alert variant="warning">
            <AlertDescription className="space-y-1.5">
              <p className="m-0">{deactivateBody}</p>
              {deactivateExtraWarning}
            </AlertDescription>
          </Alert>
        )}

        {activating && (
          <Alert variant="default">
            <AlertDescription>{reactivateHint}</AlertDescription>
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
