"use client";

import { Button, ConfirmDialog } from "@manovaspace/ui";
import { useState } from "react";
import { useI18n } from "../../lib/i18n";

/**
 * The activate or deactivate action of a party. Deactivating asks first with
 * a confirmation that names what changes and what stays; activating does not.
 */
export function PartyStatusToggle({
  isActive,
  pending,
  deactivateLabel,
  activateLabel,
  deactivateBody,
  onChange,
}: {
  isActive: boolean;
  pending: boolean;
  deactivateLabel: string;
  activateLabel: string;
  /** The consequence line of the confirmation. */
  deactivateBody: string;
  onChange: (isActive: boolean) => void;
}) {
  const { t } = useI18n();
  const [confirming, setConfirming] = useState(false);

  return (
    <>
      <Button
        type="button"
        variant="secondary"
        size="touch"
        className="w-full"
        disabled={pending}
        onClick={() => (isActive ? setConfirming(true) : onChange(true))}
      >
        {isActive ? deactivateLabel : activateLabel}
      </Button>
      {isActive && (
        <ConfirmDialog
          open={confirming}
          onOpenChange={setConfirming}
          title={t("deactivateQuestion")}
          description={deactivateBody}
          confirmLabel={t("deactivateConfirm")}
          cancelLabel={t("cancel")}
          variant="destructive"
          onConfirm={() => {
            setConfirming(false);
            onChange(false);
          }}
        />
      )}
    </>
  );
}
