"use client";

import {
  Button,
  Dialog,
  DialogContent,
  DialogTitle,
  Input,
  Label,
} from "@manovaspace/ui";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import Link from "next/link";
import { useState } from "react";
import {
  listStaffPlans,
  type StaffPlan,
  staffCreateTenant,
} from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import {
  staffOwnerContactError,
  staffReasonError,
  staffRequestError,
  staffWriteErrorKey,
} from "../../lib/staff-errors";
import {
  contentSignature,
  type IdempotencyKey,
  type InviteLink,
  idempotencyKeyFor,
  inviteLinkFrom,
  type OwnerChannel,
  openIdempotencyKey,
  tenantHost,
  validateOwnerContact,
} from "../../lib/tenant-invites";
import { InviteLinkResult } from "./InviteLinkResult";
import { OwnerContactField } from "./OwnerContactField";

interface CreateTenantDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

/**
 * Creates a tenant and invites its first owner. The form state, the idempotency
 * key and the one-time invite link live in `CreateTenantForm`, which Radix
 * unmounts when the dialog closes, so nothing survives a close.
 */
export function CreateTenantDialog({
  open,
  onOpenChange,
}: CreateTenantDialogProps) {
  const { t } = useI18n();
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90dvh] overflow-y-auto p-5 sm:max-w-md">
        <DialogTitle className="text-lg font-bold text-foreground">
          {t("create_tenant_title")}
        </DialogTitle>
        {open && <CreateTenantForm onOpenChange={onOpenChange} />}
      </DialogContent>
    </Dialog>
  );
}

type CreatedResult = {
  tenantId: string;
  channel: OwnerChannel;
  link: InviteLink | null;
};

function CreateTenantForm({
  onOpenChange,
}: {
  onOpenChange: (open: boolean) => void;
}) {
  const { t, locale } = useI18n();
  const queryClient = useQueryClient();

  const { data: plansData } = useQuery({
    queryKey: ["staff", "plans"],
    queryFn: async () => {
      const res = await listStaffPlans();
      return res.data;
    },
  });
  const plans: StaffPlan[] = (plansData?.items ?? []).filter((p) => p.active);

  const [name, setName] = useState("");
  const [slug, setSlug] = useState("");
  const [channel, setChannel] = useState<OwnerChannel>("phone");
  const [contact, setContact] = useState("");
  // null until the staff user picks one: the first plan in the list is the default.
  const [pickedPlan, setPickedPlan] = useState<string | null>(null);
  const planKey = pickedPlan ?? plans[0]?.key ?? "";
  const [reason, setReason] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [idemKey, setIdemKey] = useState<IdempotencyKey>(() =>
    openIdempotencyKey(),
  );
  const [result, setResult] = useState<CreatedResult | null>(null);

  const check = validateOwnerContact(channel, contact);
  const trimmedSlug = slug.trim();
  const canSubmit =
    !submitting &&
    name.trim().length > 0 &&
    reason.trim().length >= 3 &&
    check.ok;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (submitting) return;
    setError("");
    setSubmitting(true);
    try {
      const trimmedReason = reason.trim();
      if (trimmedReason.length < 3) {
        throw staffReasonError();
      }
      if (!check.ok) {
        throw staffOwnerContactError();
      }
      const identity = {
        name: name.trim(),
        slug: trimmedSlug || undefined,
        ...check.contact,
      };
      // The same tenant retries with the same key, so the server replays it. The
      // plan and the reason are not part of it: editing them after a failed
      // submit must not create a second tenant.
      const key = idempotencyKeyFor(idemKey, contentSignature(identity));
      setIdemKey(key);

      const res = await staffCreateTenant({
        body: {
          ...identity,
          plan_key: planKey || undefined,
          reason: trimmedReason,
          idempotency_key: key.key,
        },
      });
      if (res.error || !res.data) {
        throw staffRequestError(res);
      }
      // The response carries the one-time invite secret. It goes to component state only.
      setResult({
        tenantId: res.data.tenant.org_id,
        channel,
        link: inviteLinkFrom(res.data),
      });
      setIdemKey(openIdempotencyKey());
      queryClient.invalidateQueries({ queryKey: ["staff", "tenants"] });
    } catch (err) {
      setError(t(staffWriteErrorKey(err)));
    } finally {
      setSubmitting(false);
    }
  };

  if (result) {
    return (
      <div className="flex flex-col gap-4 mt-2">
        <div className="flex flex-col gap-1">
          <p className="text-sm font-bold text-foreground">
            {t("tenant_created_title")}
          </p>
          <p className="text-xs text-muted-foreground">
            {t("tenant_created_desc")}
          </p>
        </div>
        <InviteLinkResult channel={result.channel} link={result.link} />
        <div className="flex items-center justify-end gap-2 pt-2 border-t border-border">
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => onOpenChange(false)}
            className="min-h-11"
          >
            {t("close")}
          </Button>
          <Link href={`/tenants/${result.tenantId}`}>
            <Button size="sm" className="min-h-11">
              {t("open_tenant")}
            </Button>
          </Link>
        </div>
      </div>
    );
  }

  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-4 mt-2">
      {/* Name */}
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="tenant-name" className="text-xs font-semibold">
          {t("tenant_name_label")} <span className="text-destructive">*</span>
        </Label>
        <Input
          id="tenant-name"
          value={name}
          onChange={(e) => setName(e.target.value)}
          maxLength={200}
          className="h-11 text-sm"
        />
      </div>

      {/* Slug (optional) */}
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="tenant-slug" className="text-xs font-semibold">
          {t("tenant_slug_label")}
        </Label>
        <Input
          id="tenant-slug"
          dir="ltr"
          autoComplete="off"
          value={slug}
          onChange={(e) => setSlug(e.target.value)}
          className="h-11 font-mono text-sm"
        />
        <span className="text-xs text-muted-foreground">
          {trimmedSlug ? (
            <>
              {t("login_address_label")}:{" "}
              <span dir="ltr" className="font-mono text-foreground">
                {tenantHost(trimmedSlug)}
              </span>
            </>
          ) : (
            t("tenant_slug_hint")
          )}
        </span>
      </div>

      {/* Owner contact */}
      <OwnerContactField
        idPrefix="tenant-owner"
        channel={channel}
        onChannelChange={(next) => {
          setChannel(next);
          setContact("");
          setError("");
        }}
        value={contact}
        onValueChange={(next) => {
          setContact(next);
          setError("");
        }}
        check={check}
        showError={contact.trim().length > 0}
      />

      {/* Plan */}
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="tenant-plan" className="text-xs font-semibold">
          {t("subscription_plan")}
        </Label>
        <select
          id="tenant-plan"
          value={planKey}
          onChange={(e) => setPickedPlan(e.target.value)}
          className="h-11 w-full rounded-md border border-input bg-background px-3 text-sm focus:outline-none focus:ring-1 focus:ring-ring"
        >
          {plans.length === 0 && (
            <option value="">{t("plan_default_option")}</option>
          )}
          {plans.map((p) => (
            <option key={p.key} value={p.key}>
              {locale === "fa" ? p.name_fa : p.name_en} ({p.key})
            </option>
          ))}
        </select>
      </div>

      {/* Reason */}
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="tenant-reason" className="text-xs font-semibold">
          {t("reason_label")} <span className="text-destructive">*</span>
        </Label>
        <textarea
          id="tenant-reason"
          rows={3}
          value={reason}
          onChange={(e) => {
            setReason(e.target.value);
            setError("");
          }}
          placeholder={t("reason_placeholder")}
          className="w-full rounded-md border border-input bg-background p-2.5 text-xs text-foreground focus:outline-none focus:ring-1 focus:ring-ring"
        />
        {error && <span className="text-xs text-destructive">{error}</span>}
      </div>

      <div className="flex items-center justify-end gap-2 pt-2 border-t border-border">
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={() => onOpenChange(false)}
          className="min-h-11"
        >
          {t("cancel")}
        </Button>
        <Button
          type="submit"
          size="sm"
          disabled={!canSubmit}
          className="min-h-11"
        >
          {submitting ? t("creating_ellipsis") : t("create_tenant_submit")}
        </Button>
      </div>
    </form>
  );
}
