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
import { resolveStaffModuleRequest } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import {
  staffReasonError,
  staffRequestError,
  staffWriteErrorKey,
} from "../../lib/staff-errors";

interface ResolveRequestDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  request: {
    id: string;
    org_id: string;
    org_name: string;
    org_slug: string;
    module: string;
    note?: string;
  } | null;
  mode: "approved" | "declined";
}

export function ResolveRequestDialog({
  open,
  onOpenChange,
  request,
  mode,
}: ResolveRequestDialogProps) {
  const { t } = useI18n();
  const queryClient = useQueryClient();

  const [resolutionNote, setResolutionNote] = useState("");
  const [reason, setReason] = useState("");
  const [error, setError] = useState("");

  const isApprove = mode === "approved";

  const mutation = useMutation({
    mutationFn: async () => {
      if (!request) return;
      const trimmedReason = reason.trim();
      if (trimmedReason.length < 3) {
        throw staffReasonError();
      }

      const res = await resolveStaffModuleRequest({
        path: { id: request.id },
        body: {
          status: mode,
          resolution_note: resolutionNote.trim(),
          reason: trimmedReason,
        },
      });
      if (res.error) {
        throw staffRequestError(res);
      }
      return res.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["staff", "requests"] });
      queryClient.invalidateQueries({
        queryKey: ["staff", "requests", "open-count"],
      });
      if (request) {
        queryClient.invalidateQueries({
          queryKey: ["staff", "tenant", request.org_id],
        });
      }
      onOpenChange(false);
      setResolutionNote("");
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

  if (!request) return null;

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90dvh] overflow-y-auto p-5 sm:max-w-md">
        <DialogTitle className="text-lg font-bold text-foreground">
          {isApprove ? t("approve") : t("decline")}
        </DialogTitle>

        <div className="flex flex-col gap-1 p-3 rounded-lg border border-border bg-muted/40 mt-2">
          <span className="font-bold text-sm text-foreground">
            {request.org_name || request.org_slug}
          </span>
          <span className="text-xs text-muted-foreground">
            {t("request_module_label")}:{" "}
            <strong className="text-foreground">{request.module}</strong>
          </span>
          {request.note && (
            <p className="text-xs text-muted-foreground italic mt-1">
              "{request.note}"
            </p>
          )}
        </div>

        {isApprove && (
          <p className="text-xs text-muted-foreground mt-1">
            {t("approve_note")}
          </p>
        )}

        <form onSubmit={handleSubmit} className="flex flex-col gap-4 mt-3">
          {/* Resolution Note (shown to customer) */}
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="res-note" className="text-xs font-semibold">
              {t("resolution_note_label")}
            </Label>
            <textarea
              id="res-note"
              rows={2}
              value={resolutionNote}
              onChange={(e) => setResolutionNote(e.target.value)}
              placeholder={t("resolution_note_placeholder")}
              className="w-full rounded-md border border-input bg-background p-2.5 text-xs text-foreground focus:outline-none focus:ring-1 focus:ring-ring"
            />
          </div>

          {/* Mandatory Reason (recorded in audit log) */}
          <div className="flex flex-col gap-1.5">
            <Label htmlFor="audit-reason" className="text-xs font-semibold">
              {t("reason_label")} <span className="text-destructive">*</span>
            </Label>
            <textarea
              id="audit-reason"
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
              variant={isApprove ? "default" : "destructive"}
              size="sm"
              disabled={mutation.isPending || reason.trim().length < 3}
            >
              {mutation.isPending
                ? t("saving_ellipsis")
                : isApprove
                  ? t("approve")
                  : t("decline")}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}
