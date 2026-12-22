"use client";

import {
  Alert,
  AlertDescription,
  Button,
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  Field,
  Input,
} from "@manovaspace/ui";
import type { Dispatch, SetStateAction } from "react";
import { isValidVoidReason } from "../../../lib/entry-rules";
import { useI18n } from "../../../lib/i18n";

export type TransactionVoidDialogProps = {
  voidOpen: boolean;
  setVoidOpen: Dispatch<SetStateAction<boolean>>;
  voidReason: string;
  setVoidReason: Dispatch<SetStateAction<string>>;
  voidError: string | null;
  isPending: boolean;
  onConfirm: () => void;
};

/** Dialog that voids the whole entry after a reason is given. */
export function TransactionVoidDialog({
  voidOpen,
  setVoidOpen,
  voidReason,
  setVoidReason,
  voidError,
  isPending,
  onConfirm,
}: TransactionVoidDialogProps) {
  const { t } = useI18n();
  return (
    <Dialog open={voidOpen} onOpenChange={setVoidOpen}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{t("voidEntryTitle")}</DialogTitle>
          <DialogDescription>{t("voidEntrySubtitle")}</DialogDescription>
        </DialogHeader>
        <div className="space-y-3">
          {voidError && (
            <Alert variant="destructive" role="alert">
              <AlertDescription>{voidError}</AlertDescription>
            </Alert>
          )}
          <Field
            label={t("voidEntryReasonLabel")}
            htmlFor="void-entry-reason"
            required
          >
            <Input
              id="void-entry-reason"
              size="touch"
              value={voidReason}
              onChange={(e) => setVoidReason(e.target.value)}
            />
          </Field>
        </div>
        <DialogFooter>
          <Button
            type="button"
            variant="secondary"
            size="touch"
            disabled={isPending}
            onClick={() => setVoidOpen(false)}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            variant="destructive"
            size="touch"
            disabled={!isValidVoidReason(voidReason) || isPending}
            onClick={() => void onConfirm()}
          >
            {t("voidEntryConfirm")}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
