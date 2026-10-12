"use client";

import {
  Button,
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@manovaspace/ui";
import { useAuth } from "@/components/auth/auth-provider";
import { useT } from "@/components/i18n/locale-provider";

export function StaffPickerModal({
  isOpen,
  onClose,
  activeOperatorName,
}: {
  isOpen: boolean;
  onClose: () => void;
  activeOperatorName?: string;
}) {
  const { lock, session } = useAuth();
  const t = useT();
  return (
    <Dialog
      open={isOpen}
      onOpenChange={(open) => {
        if (!open) onClose();
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{t("login.accountTitle")}</DialogTitle>
          <DialogDescription>
            {activeOperatorName || session?.label}
          </DialogDescription>
        </DialogHeader>
        <div className="flex justify-end">
          <Button variant="destructive" onClick={lock}>
            {t("login.signOut")}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}
