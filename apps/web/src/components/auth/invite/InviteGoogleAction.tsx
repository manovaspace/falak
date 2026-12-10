"use client";

import { Button, FieldMessage } from "@manovaspace/ui";
import { useEffect, useRef, useState } from "react";
import { startGoogleSignIn } from "../../../lib/google-sign-in";
import type { MessageKey } from "../../../lib/i18n";
import { useI18n } from "../../../lib/i18n";
import { LoadingSpinner } from "../../loading/LoadingSpinner";
import { GoogleMark } from "../GoogleMark";

/**
 * The Google action of an email invitation, with its divider. It starts the
 * sign-in on the invitation's own tenant host; the invitation token goes in the
 * request body only.
 */
export function InviteGoogleAction({
  slug,
  inviteToken,
}: {
  slug: string;
  inviteToken: string;
}) {
  const { t } = useI18n();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<MessageKey | null>(null);
  const errorRef = useRef<HTMLParagraphElement>(null);

  useEffect(() => {
    if (error) errorRef.current?.focus();
  }, [error]);

  const start = async () => {
    if (busy) return;
    setBusy(true);
    setError(null);
    const refusal = await startGoogleSignIn({ slug, inviteToken });
    if (refusal === null) return;
    setBusy(false);
    setError(refusal);
  };

  return (
    <div className="flex w-full flex-col gap-3">
      <Button
        type="button"
        variant="outline"
        size="touch"
        className="w-full gap-3"
        disabled={busy}
        aria-busy={busy || undefined}
        onClick={() => void start()}
      >
        {busy ? (
          <LoadingSpinner size="sm" className="size-5 shrink-0" />
        ) : (
          <GoogleMark className="size-5 shrink-0" />
        )}
        <span>{t("signInWithGoogle")}</span>
      </Button>
      <p className="m-0 text-sm text-muted-foreground">
        {t("inviteGoogleHint")}
      </p>
      {error && (
        <FieldMessage ref={errorRef} tabIndex={-1} variant="error" role="alert">
          {t(error)}
        </FieldMessage>
      )}
      <div className="flex items-center gap-3 text-sm text-muted-foreground">
        <span aria-hidden="true" className="h-px flex-1 bg-border" />
        <span>{t("orDivider")}</span>
        <span aria-hidden="true" className="h-px flex-1 bg-border" />
      </div>
    </div>
  );
}
