"use client";

import { Button, copyTextToClipboard, Input, Label } from "@manovaspace/ui";
import { useState } from "react";
import { useI18n } from "../../lib/i18n";
import type { InviteLink, OwnerChannel } from "../../lib/tenant-invites";

interface InviteLinkResultProps {
  channel: OwnerChannel;
  /** Set only for a phone owner. Email invitations never expose the link. */
  link: InviteLink | null;
}

/**
 * Success step after an owner invitation. The link or token is a single-use
 * secret: it stays in this component's state (the parent unmounts it on close),
 * and it is never logged, stored or written to the URL.
 */
export function InviteLinkResult({ channel, link }: InviteLinkResultProps) {
  const { t } = useI18n();
  const [copied, setCopied] = useState(false);

  if (channel === "email") {
    return <p className="text-sm text-foreground">{t("invite_email_sent")}</p>;
  }

  if (!link) {
    return null;
  }

  const handleCopy = async () => {
    const ok = await copyTextToClipboard(link.value);
    setCopied(ok);
  };

  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="invite-link-result" className="text-xs font-semibold">
          {link.kind === "url"
            ? t("invite_link_label")
            : t("invite_token_label")}
        </Label>
        <div className="flex items-center gap-2">
          <Input
            id="invite-link-result"
            readOnly
            dir="ltr"
            value={link.value}
            onFocus={(e) => e.currentTarget.select()}
            className="h-11 min-w-0 flex-1 font-mono text-xs"
          />
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={handleCopy}
            className="min-h-11 px-3 text-xs"
          >
            {copied ? t("copied") : t("copy_link")}
          </Button>
        </div>
      </div>
      <p className="text-xs text-destructive">
        {t("invite_link_once_warning")}
      </p>
    </div>
  );
}
