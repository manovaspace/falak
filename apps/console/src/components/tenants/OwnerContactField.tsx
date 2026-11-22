"use client";

import { Input, Label, MsisdnInput, SegmentedControl } from "@manovaspace/ui";
import { useI18n } from "../../lib/i18n";
import type { OwnerChannel, OwnerContactCheck } from "../../lib/tenant-invites";

interface OwnerContactFieldProps {
  idPrefix: string;
  channel: OwnerChannel;
  onChannelChange: (channel: OwnerChannel) => void;
  value: string;
  onValueChange: (value: string) => void;
  check: OwnerContactCheck;
  /** Show the invalid-format message only after the user has typed something. */
  showError: boolean;
}

/** Owner contact: mobile or email, one field, the API accepts exactly one of them. */
export function OwnerContactField({
  idPrefix,
  channel,
  onChannelChange,
  value,
  onValueChange,
  check,
  showError,
}: OwnerContactFieldProps) {
  const { t, locale } = useI18n();
  const invalid = showError && !check.ok && check.reason === "invalid";
  const errorText =
    channel === "phone"
      ? t("contact_invalid_phone")
      : t("contact_invalid_email");

  return (
    <div className="flex flex-col gap-1.5">
      <Label className="text-xs font-semibold">
        {t("owner_channel_label")}
      </Label>
      <SegmentedControl
        aria-label={t("owner_channel_label")}
        value={channel}
        onChange={(next) => onChannelChange(next as OwnerChannel)}
        options={[
          { value: "phone", label: t("channel_phone") },
          { value: "email", label: t("channel_email") },
        ]}
        size="lg"
        className="w-full"
      />

      <Label
        htmlFor={`${idPrefix}-contact`}
        className="mt-2 text-xs font-semibold"
      >
        {channel === "phone" ? t("owner_phone_label") : t("owner_email_label")}{" "}
        <span className="text-destructive">*</span>
      </Label>
      {channel === "phone" ? (
        <MsisdnInput
          id={`${idPrefix}-contact`}
          locale={locale}
          value={value}
          onValueChange={onValueChange}
          aria-invalid={invalid || undefined}
          className="h-11 text-sm"
        />
      ) : (
        <Input
          id={`${idPrefix}-contact`}
          type="email"
          dir="ltr"
          autoComplete="off"
          value={value}
          onChange={(e) => onValueChange(e.target.value)}
          aria-invalid={invalid || undefined}
          className="h-11 text-sm"
        />
      )}
      {invalid ? (
        <span className="text-xs text-destructive">{errorText}</span>
      ) : (
        <span className="text-xs text-muted-foreground">
          {channel === "phone" ? t("owner_phone_hint") : t("owner_email_hint")}
        </span>
      )}
    </div>
  );
}
