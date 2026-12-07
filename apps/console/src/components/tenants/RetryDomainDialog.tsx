"use client";

import {
  Button,
  Dialog,
  DialogContent,
  DialogTitle,
  Label,
} from "@manovaspace/ui";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { staffRetryTenantDomain } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import {
  staffReasonError,
  staffRequestError,
  staffWriteErrorKey,
} from "../../lib/staff-errors";

interface RetryDomainDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  orgID: string;
}

/** Registers the tenant domain again. The dialog closes once the domain is registered. */
export function RetryDomainDialog({
  open,
  onOpenChange,
  orgID,
}: RetryDomainDialogProps) {
  const { t } = useI18n();
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90dvh] overflow-y-auto p-5 sm:max-w-md">
        <DialogTitle className="text-lg font-bold text-foreground">
          {t("domain_retry_title")}
        </DialogTitle>
        {open && <RetryDomainForm orgID={orgID} onOpenChange={onOpenChange} />}
      </DialogContent>
    </Dialog>
  );
}

function RetryDomainForm({
  orgID,
  onOpenChange,
}: {
  orgID: string;
  onOpenChange: (open: boolean) => void;
}) {
  const { t } = useI18n();
  const queryClient = useQueryClient();

  const [reason, setReason] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  const canSubmit = !submitting && reason.trim().length >= 3;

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
      const res = await staffRetryTenantDomain({
        path: { id: orgID },
        body: { reason: trimmedReason },
      });
      if (res.error || !res.data) {
        throw staffRequestError(res);
      }
      queryClient.invalidateQueries({ queryKey: ["staff", "tenant", orgID] });
      if (res.data.domain.status === "failed") {
        setError(t("domain_retry_still_failed"));
        return;
      }
      onOpenChange(false);
    } catch (err) {
      setError(t(staffWriteErrorKey(err)));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-4 mt-2">
      <p className="text-xs text-muted-foreground">{t("domain_retry_hint")}</p>

      <div className="flex flex-col gap-1.5">
        <Label htmlFor="retry-domain-reason" className="text-xs font-semibold">
          {t("reason_label")} <span className="text-destructive">*</span>
        </Label>
        <textarea
          id="retry-domain-reason"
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
          {submitting ? t("creating_ellipsis") : t("domain_retry_submit")}
        </Button>
      </div>
    </form>
  );
}
