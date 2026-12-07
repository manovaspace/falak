"use client";

import {
  Button,
  Dialog,
  DialogContent,
  DialogTitle,
  Input,
  Label,
} from "@manovaspace/ui";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { updateStaffTenantSubscription } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import {
  staffReasonError,
  staffRequestError,
  staffWriteErrorKey,
} from "../../lib/staff-errors";

interface SuspendTenantDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  orgID: string;
  tenantName: string;
  currentPlanKey: string;
  isSuspended: boolean;
}

export function canSubmitTenantStateChange(
  confirmName: string,
  expectedName: string,
  reason: string,
): boolean {
  const expected = expectedName.trim();
  if (!expected) return false;
  return confirmName.trim() === expected && reason.trim().length >= 3;
}

export function SuspendTenantDialog({
  open,
  onOpenChange,
  orgID,
  tenantName,
  currentPlanKey,
  isSuspended,
}: SuspendTenantDialogProps) {
  const { t } = useI18n();
  const queryClient = useQueryClient();

  const [confirmName, setConfirmName] = useState("");
  const [reason, setReason] = useState("");
  const [error, setError] = useState("");

  const targetStatus = isSuspended ? "active" : "suspended";
  const nameMatches = confirmName.trim() === tenantName.trim();
  const canSubmit = canSubmitTenantStateChange(confirmName, tenantName, reason);

  const mutation = useMutation({
    mutationFn: async () => {
      const trimmedReason = reason.trim();
      if (trimmedReason.length < 3) {
        throw staffReasonError();
      }
      if (!nameMatches) {
        throw new Error("name_mismatch");
      }

      const res = await updateStaffTenantSubscription({
        path: { id: orgID },
        body: {
          plan_key: currentPlanKey,
          status: targetStatus,
          reason: trimmedReason,
        },
      });
      if (res.error) {
        throw staffRequestError(res);
      }
      return res.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["staff", "tenant", orgID] });
      queryClient.invalidateQueries({ queryKey: ["staff", "tenants"] });
      queryClient.invalidateQueries({ queryKey: ["staff", "audit"] });
      onOpenChange(false);
      setConfirmName("");
      setReason("");
      setError("");
    },
    onError: (err: unknown) => {
      if (err instanceof Error && err.message === "name_mismatch") {
        setError(t("confirm_tenant_name_mismatch"));
        return;
      }
      setError(t(staffWriteErrorKey(err)));
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    mutation.mutate();
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90dvh] overflow-y-auto p-5 sm:max-w-md">
        <DialogTitle className="text-lg font-bold text-foreground">
          {isSuspended
            ? t("reactivate_tenant_title")
            : t("suspend_tenant_title")}
        </DialogTitle>

        <p className="mt-1 text-xs text-muted-foreground">
          {isSuspended ? t("reactivate_tenant_desc") : t("suspend_tenant_desc")}
        </p>

        <form onSubmit={handleSubmit} className="mt-3 flex flex-col gap-4">
          <div className="rounded-md border border-border bg-muted/40 px-3 py-2 text-xs">
            <span className="text-muted-foreground">{t("col_tenant")}: </span>
            <span className="font-semibold text-foreground">{tenantName}</span>
          </div>

          <div className="flex flex-col gap-1.5">
            <Label
              htmlFor="suspend-confirm-name"
              className="text-xs font-semibold"
            >
              {t("confirm_tenant_name_label")}{" "}
              <span className="text-destructive">*</span>
            </Label>
            <Input
              id="suspend-confirm-name"
              value={confirmName}
              onChange={(e) => {
                setConfirmName(e.target.value);
                setError("");
              }}
              placeholder={t("confirm_tenant_name_hint")}
              className="min-h-11 text-sm"
            />
            {confirmName.length > 0 && !nameMatches && (
              <span className="text-xs text-destructive">
                {t("confirm_tenant_name_mismatch")}
              </span>
            )}
          </div>

          <div className="flex flex-col gap-1.5">
            <Label htmlFor="suspend-reason" className="text-xs font-semibold">
              {t("reason_label")} <span className="text-destructive">*</span>
            </Label>
            <textarea
              id="suspend-reason"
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

          <div className="flex items-center justify-end gap-2 border-t border-border pt-2">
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
              variant={isSuspended ? "default" : "destructive"}
              size="sm"
              disabled={mutation.isPending || !canSubmit}
              className="min-h-11"
            >
              {mutation.isPending
                ? t("saving_ellipsis")
                : isSuspended
                  ? t("reactivate_tenant")
                  : t("suspend_tenant")}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}
