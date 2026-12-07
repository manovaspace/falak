"use client";

import {
  Badge,
  Button,
  Dialog,
  DialogContent,
  DialogTitle,
  Label,
} from "@manovaspace/ui";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import {
  type ToggleStaffTenantModuleData,
  toggleStaffTenantModule,
} from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import {
  staffReasonError,
  staffRequestError,
  staffWriteErrorKey,
} from "../../lib/staff-errors";

interface ToggleModuleDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  orgID: string;
  moduleKey: string;
  moduleName: string;
  currentState: string; // "enabled" | "available" | "not_in_plan"
}

export function ToggleModuleDialog({
  open,
  onOpenChange,
  orgID,
  moduleKey,
  moduleName,
  currentState,
}: ToggleModuleDialogProps) {
  const { t } = useI18n();
  const queryClient = useQueryClient();

  const isCurrentlyEnabled = currentState === "enabled";
  const isNotInPlan = currentState === "not_in_plan";
  const targetEnabled = !isCurrentlyEnabled;

  const [reason, setReason] = useState("");
  const [error, setError] = useState("");

  const mutation = useMutation({
    mutationFn: async () => {
      const trimmedReason = reason.trim();
      if (trimmedReason.length < 3) {
        throw staffReasonError();
      }

      const res = await toggleStaffTenantModule({
        path: {
          id: orgID,
          // The launcher passes a known module key; the spec narrows it to the three modules.
          key: moduleKey as ToggleStaffTenantModuleData["path"]["key"],
        },
        body: {
          enabled: targetEnabled,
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
      onOpenChange(false);
      setReason("");
      setError("");
    },
    onError: (err: unknown) => {
      setError(t(staffWriteErrorKey(err)));
    },
  });

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (isNotInPlan) return;
    setError("");
    mutation.mutate();
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90dvh] overflow-y-auto p-5 sm:max-w-md">
        <DialogTitle className="text-lg font-bold text-foreground">
          {t("toggle_module")}
        </DialogTitle>

        <div className="flex items-center justify-between p-3 rounded-lg border border-border bg-muted/40 mt-2">
          <div>
            <h3 className="text-sm font-bold text-foreground">{moduleName}</h3>
            <span className="font-mono text-xs text-muted-foreground">
              {moduleKey}
            </span>
          </div>
          <Badge
            variant={
              currentState === "enabled"
                ? "default"
                : currentState === "available"
                  ? "secondary"
                  : "outline"
            }
          >
            {currentState === "enabled"
              ? t("state_enabled")
              : currentState === "available"
                ? t("state_available")
                : t("state_not_in_plan")}
          </Badge>
        </div>

        {isNotInPlan ? (
          <div className="flex flex-col gap-3 mt-3 p-3 rounded-md bg-destructive/10 border border-destructive/20 text-destructive text-xs">
            <span className="font-bold">
              {t("module_not_directly_enableable")}
            </span>
            <p>{t("module_outside_plan_hint")}</p>
            <div className="flex justify-end pt-2">
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => onOpenChange(false)}
              >
                {t("cancel")}
              </Button>
            </div>
          </div>
        ) : (
          <form onSubmit={handleSubmit} className="flex flex-col gap-4 mt-3">
            <p className="text-xs text-muted-foreground">
              {t("toggle_confirm_before")}{" "}
              <strong className="text-foreground">
                {targetEnabled
                  ? t("toggle_word_enable")
                  : t("toggle_word_disable")}
              </strong>{" "}
              {t("toggle_confirm_after")}
            </p>

            {/* Mandatory Reason */}
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="mod-reason" className="text-xs font-semibold">
                {t("reason_label")} <span className="text-destructive">*</span>
              </Label>
              <textarea
                id="mod-reason"
                rows={3}
                value={reason}
                onChange={(e) => {
                  setReason(e.target.value);
                  setError("");
                }}
                placeholder={t("reason_placeholder")}
                className="w-full rounded-md border border-input bg-background p-2.5 text-xs text-foreground focus:outline-none focus:ring-1 focus:ring-ring"
              />
              {error && (
                <span className="text-xs text-destructive">{error}</span>
              )}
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
                variant={targetEnabled ? "default" : "destructive"}
                size="sm"
                disabled={mutation.isPending || reason.trim().length < 3}
              >
                {mutation.isPending
                  ? t("saving_ellipsis")
                  : targetEnabled
                    ? t("enable_module")
                    : t("disable_module")}
              </Button>
            </div>
          </form>
        )}
      </DialogContent>
    </Dialog>
  );
}
