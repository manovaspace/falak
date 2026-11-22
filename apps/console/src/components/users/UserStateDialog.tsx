"use client";

import {
  Button,
  Dialog,
  DialogContent,
  DialogTitle,
  Label,
} from "@manovaspace/ui";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { disableStaffUser, enableStaffUser } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import {
  staffReasonError,
  staffRequestError,
  staffWriteErrorKey,
} from "../../lib/staff-errors";

interface UserStateDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  userID: string;
  userName: string;
  action: "disable" | "enable";
}

/** The reason is mandatory and audited. Disabling is the destructive direction. */
export function UserStateDialog({
  open,
  onOpenChange,
  userID,
  userName,
  action,
}: UserStateDialogProps) {
  const { t } = useI18n();
  const queryClient = useQueryClient();
  const [reason, setReason] = useState("");
  const [error, setError] = useState("");
  const disabling = action === "disable";

  const mutation = useMutation({
    mutationFn: async () => {
      const trimmedReason = reason.trim();
      if (trimmedReason.length < 3) {
        throw staffReasonError();
      }
      const res = disabling
        ? await disableStaffUser({
            path: { id: userID },
            body: { reason: trimmedReason },
          })
        : await enableStaffUser({
            path: { id: userID },
            body: { reason: trimmedReason },
          });
      if (res.error) {
        throw staffRequestError(res);
      }
      return res.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["staff", "user", userID] });
      queryClient.invalidateQueries({ queryKey: ["staff", "users"] });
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
    setError("");
    mutation.mutate();
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90dvh] overflow-y-auto p-5 sm:max-w-md">
        <DialogTitle className="text-lg font-bold text-foreground">
          {disabling ? t("disable_user_title") : t("enable_user_title")}
        </DialogTitle>

        <div className="mt-2 rounded-lg border border-border bg-muted/40 p-3">
          <h3 className="text-sm font-bold text-foreground">{userName}</h3>
        </div>

        <form onSubmit={handleSubmit} className="flex flex-col gap-4 mt-3">
          <p className="text-xs text-muted-foreground">
            {disabling ? t("disable_user_desc") : t("enable_user_desc")}
          </p>

          <div className="flex flex-col gap-1.5">
            <Label
              htmlFor="user-state-reason"
              className="text-xs font-semibold"
            >
              {t("reason_label")} <span className="text-destructive">*</span>
            </Label>
            <textarea
              id="user-state-reason"
              rows={3}
              maxLength={500}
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
            >
              {t("cancel")}
            </Button>
            <Button
              type="submit"
              variant={disabling ? "destructive" : "default"}
              size="sm"
              disabled={mutation.isPending || reason.trim().length < 3}
            >
              {mutation.isPending
                ? t("saving_ellipsis")
                : disabling
                  ? t("disable_user_submit")
                  : t("enable_user_submit")}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}
