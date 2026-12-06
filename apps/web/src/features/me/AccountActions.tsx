"use client";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  Button,
  Checkbox,
  ConfirmDialog,
  FieldMessage,
  Label,
} from "@manovaspace/ui";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { useShellOrg } from "../../components/shell-org";
import { signOut } from "../../lib/auth-client";
import { useI18n } from "../../lib/i18n";
import { clearSessionCache } from "../../lib/session-cache";
import { leaveErrorKey } from "../../lib/sign-in-methods";
import { opsApi } from "../../shared/api";

type Status = { kind: "ok" | "error"; text: string } | null;

/** Sign out on other devices, and leaving the current workspace. */
export function AccountActions({ subject }: { subject: string | null }) {
  const { t } = useI18n();
  const router = useRouter();
  const { org, orgs, onSwitchOrg } = useShellOrg();
  const [revokeOpen, setRevokeOpen] = useState(false);
  const [keepThisDevice, setKeepThisDevice] = useState(true);
  const [leaveOpen, setLeaveOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const [status, setStatus] = useState<Status>(null);
  const statusRef = useRef<HTMLParagraphElement>(null);

  useEffect(() => {
    if (status) statusRef.current?.focus();
  }, [status]);

  const revoke = async () => {
    if (busy) return;
    setBusy(true);
    setStatus(null);
    try {
      await opsApi.revokeSessions(keepThisDevice);
      if (keepThisDevice) {
        setStatus({ kind: "ok", text: t("sessionsSignedOut") });
        setBusy(false);
        return;
      }
      await signOut();
      clearSessionCache();
      router.push("/login");
    } catch {
      setStatus({ kind: "error", text: t("sessionsRevokeFailed") });
      setBusy(false);
    }
  };

  const leave = async () => {
    if (busy || !org || !subject) return;
    setBusy(true);
    setStatus(null);
    try {
      await opsApi.removeMember(subject);
    } catch (error) {
      setStatus({
        kind: "error",
        text: t(leaveErrorKey(error)),
      });
      setBusy(false);
      return;
    }
    const next = orgs.find((candidate) => candidate.id !== org.id);
    if (next && onSwitchOrg) {
      const switched = await onSwitchOrg(next.id);
      if (switched) {
        setBusy(false);
        return;
      }
    }
    await signOut();
    clearSessionCache();
    router.push("/login");
  };

  return (
    <section aria-labelledby="me-account-heading" className="grid gap-2">
      <h2
        id="me-account-heading"
        className="m-0 text-sm font-semibold text-foreground"
      >
        {t("sessionsTitle")}
      </h2>
      <div className="grid gap-3 rounded-xl border border-border bg-card p-3">
        <Button
          type="button"
          variant="outline"
          className="min-h-11 w-full"
          disabled={busy}
          onClick={() => setRevokeOpen(true)}
        >
          {t("signOutEverywhere")}
        </Button>
        {org && subject && (
          <Button
            type="button"
            variant="outline"
            className="min-h-11 w-full text-destructive"
            disabled={busy}
            onClick={() => setLeaveOpen(true)}
          >
            {t("leaveWorkspace")}
          </Button>
        )}
        {status &&
          (status.kind === "error" ? (
            <FieldMessage
              ref={statusRef}
              tabIndex={-1}
              variant="error"
              role="alert"
            >
              {status.text}
            </FieldMessage>
          ) : (
            <p
              ref={statusRef}
              tabIndex={-1}
              role="status"
              className="m-0 text-sm font-medium text-status-success"
            >
              {status.text}
            </p>
          ))}
      </div>

      <AlertDialog open={revokeOpen} onOpenChange={setRevokeOpen}>
        <AlertDialogContent className="rounded-2xl border border-border bg-card p-6 shadow-xl max-w-md">
          <AlertDialogHeader className="space-y-3">
            <AlertDialogTitle>
              {t("signOutEverywhereQuestion")}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {t("signOutEverywhereBody")}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <div className="flex items-start gap-3 py-2">
            <Checkbox
              id="me-keep-this-device"
              checked={keepThisDevice}
              onCheckedChange={() => setKeepThisDevice((value) => !value)}
            />
            <Label htmlFor="me-keep-this-device">{t("keepThisDevice")}</Label>
          </div>
          <AlertDialogFooter className="mt-4 flex-row gap-2 sm:gap-2 justify-center">
            <AlertDialogCancel>{t("cancel")}</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-white hover:bg-destructive-hover font-semibold"
              onClick={(event) => {
                event.preventDefault();
                setRevokeOpen(false);
                void revoke();
              }}
            >
              {t("signOutEverywhere")}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      {org && (
        <ConfirmDialog
          open={leaveOpen}
          onOpenChange={setLeaveOpen}
          title={t("leaveQuestion").replace("{org}", org.name)}
          description={t("leaveBody")}
          confirmLabel={t("leaveConfirm")}
          cancelLabel={t("cancel")}
          variant="destructive"
          onConfirm={() => {
            setLeaveOpen(false);
            void leave();
          }}
        />
      )}
    </section>
  );
}

export default AccountActions;
