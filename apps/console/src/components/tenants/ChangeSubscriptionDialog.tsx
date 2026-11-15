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
import {
  type StaffUpdateSubscriptionRequest,
  updateStaffTenantSubscription,
} from "../../lib/api";
import { useI18n } from "../../lib/i18n";

interface ChangeSubscriptionDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  orgID: string;
  currentPlanKey: string;
  currentStatus: string;
  currentEndsAt?: string | null;
  availablePlans: Array<{ key: string; name_fa: string; name_en: string }>;
}

export function ChangeSubscriptionDialog({
  open,
  onOpenChange,
  orgID,
  currentPlanKey,
  currentStatus,
  currentEndsAt,
  availablePlans,
}: ChangeSubscriptionDialogProps) {
  const { t, locale } = useI18n();
  const queryClient = useQueryClient();

  const [planKey, setPlanKey] = useState(currentPlanKey);
  const [status, setStatus] = useState(currentStatus);
  const [endsAt, setEndsAt] = useState(
    currentEndsAt ? currentEndsAt.split("T")[0] : "",
  );
  const [reason, setReason] = useState("");
  const [error, setError] = useState("");

  const mutation = useMutation({
    mutationFn: async () => {
      const trimmedReason = reason.trim();
      if (trimmedReason.length < 3) {
        throw new Error(
          locale === "fa"
            ? "دلیل تغییر الزامی است و باید حداقل ۳ نویسه باشد"
            : "Reason is required and must be at least 3 characters",
        );
      }

      const res = await updateStaffTenantSubscription({
        path: { id: orgID },
        body: {
          plan_key: planKey,
          // The select offers only the three subscription statuses the spec lists.
          status: status as StaffUpdateSubscriptionRequest["status"],
          ends_at: endsAt ? new Date(endsAt).toISOString() : null,
          reason: trimmedReason,
        },
      });
      if (res.error) {
        throw new Error(
          (res.error as { message?: string })?.message ||
            "Failed to update subscription",
        );
      }
      return res.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["staff", "tenant", orgID] });
      queryClient.invalidateQueries({ queryKey: ["staff", "tenants"] });
      onOpenChange(false);
      setReason("");
      setError("");
    },
    onError: (err: Error) => {
      setError(err.message);
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    mutation.mutate();
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogTitle className="text-lg font-bold text-foreground">
          {t("change_subscription")}
        </DialogTitle>

        <form onSubmit={handleSubmit} className="flex flex-col gap-4 mt-2">
          {/* Plan Selector */}
          <div className="flex flex-col gap-1.5">
            <Label className="text-xs font-semibold">پلن اشتراک</Label>
            <select
              value={planKey}
              onChange={(e) => setPlanKey(e.target.value)}
              className="h-9 w-full rounded-md border border-input bg-background px-3 text-sm focus:outline-none focus:ring-1 focus:ring-ring"
            >
              {availablePlans.map((p) => (
                <option key={p.key} value={p.key}>
                  {locale === "fa" ? p.name_fa : p.name_en} ({p.key})
                </option>
              ))}
            </select>
          </div>

          {/* Status Selector */}
          <div className="flex flex-col gap-1.5">
            <Label className="text-xs font-semibold">وضعیت</Label>
            <select
              value={status}
              onChange={(e) => setStatus(e.target.value)}
              className="h-9 w-full rounded-md border border-input bg-background px-3 text-sm focus:outline-none focus:ring-1 focus:ring-ring"
            >
              <option value="active">{t("status_active")}</option>
              <option value="trial">{t("status_trial")}</option>
              <option value="suspended">{t("status_suspended")}</option>
            </select>
          </div>

          {/* Ends At (Expiration) */}
          <div className="flex flex-col gap-1.5">
            <Label className="text-xs font-semibold">
              تاریخ پایان (اختیاری)
            </Label>
            <Input
              type="date"
              value={endsAt}
              onChange={(e) => setEndsAt(e.target.value)}
              className="h-9 text-xs"
            />
          </div>

          {/* Mandatory Reason */}
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="sub-reason" className="text-xs font-semibold">
              {t("reason_label")} <span className="text-destructive">*</span>
            </Label>
            <textarea
              id="sub-reason"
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

          {/* Actions */}
          <div className="flex items-center justify-end gap-2 pt-2 border-t border-border">
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => onOpenChange(false)}
            >
              {t("cancel")}
            </Button>
            <Button
              type="submit"
              size="sm"
              disabled={mutation.isPending || reason.trim().length < 3}
            >
              {mutation.isPending ? "در حال ثبت..." : t("save_changes")}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}
