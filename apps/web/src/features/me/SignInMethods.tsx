"use client";

import { Button, ConfirmDialog, FieldMessage, Skeleton } from "@manovaspace/ui";
import { type ReactNode, useEffect, useRef, useState } from "react";
import { InlineLoadError } from "../../components/InlineLoadError";
import { LoadingSpinner } from "../../components/loading/LoadingSpinner";
import { ToneBadge } from "../../components/ui";
import { useAuthOptions } from "../../lib/auth-options";
import {
  startGoogleLink,
  takeGoogleLinkReturn,
} from "../../lib/google-sign-in";
import { type MessageKey, useI18n } from "../../lib/i18n";
import { contactForDisplay } from "../../lib/members";
import {
  canDisconnectGoogle,
  disconnectErrorKey,
  linkErrorKey,
} from "../../lib/sign-in-methods";
import { opsApi } from "../../shared/api";
import { formatPhone } from "../../shared/format";
import { useSignInMethods } from "./api/sign-in-methods";
import { PasswordSheet } from "./PasswordSheet";

type Feedback = { kind: "ok" | "error"; key: MessageKey };

/** The sign-in methods section of the account page. */
export function SignInMethods({ slug }: { slug: string | null }) {
  const { t, locale } = useI18n();
  const options = useAuthOptions();
  const { query, refresh } = useSignInMethods();
  const methods = query.data;
  const [busy, setBusy] = useState(false);
  const [passwordOpen, setPasswordOpen] = useState(false);
  const [disconnectOpen, setDisconnectOpen] = useState(false);
  const [feedback, setFeedback] = useState<Feedback | null>(null);
  const feedbackRef = useRef<HTMLParagraphElement>(null);

  useEffect(() => {
    if (feedback) feedbackRef.current?.focus();
  }, [feedback]);

  // Google returns here with the code and state in the fragment, or with a
  // cancellation in the query. The address is cleaned before the request; the
  // code and state are used once and never kept.
  useEffect(() => {
    const ret = takeGoogleLinkReturn();
    if (!ret) return;
    if (ret.kind === "cancelled") {
      setFeedback({ kind: "error", key: "googleCancelled" });
      return;
    }
    if (ret.kind === "failed") {
      setFeedback({ kind: "error", key: "googleFailed" });
      return;
    }
    setBusy(true);
    setFeedback(null);
    void opsApi
      .completeGoogleLink({ code: ret.code, state: ret.state })
      .then(() => {
        setFeedback({ kind: "ok", key: "googleConnected" });
        return refresh();
      })
      .catch((error: unknown) => {
        setFeedback({ kind: "error", key: linkErrorKey(error) });
      })
      .finally(() => setBusy(false));
  }, [refresh]);

  const connect = async () => {
    if (!slug || busy) return;
    setBusy(true);
    setFeedback(null);
    const refusal = await startGoogleLink(slug);
    if (refusal === null) return;
    setBusy(false);
    setFeedback({ kind: "error", key: refusal });
  };

  const disconnect = async () => {
    if (busy) return;
    setBusy(true);
    setFeedback(null);
    try {
      await opsApi.unlinkGoogle();
      await refresh();
      setFeedback({ kind: "ok", key: "googleDisconnected" });
    } catch (error) {
      setFeedback({ kind: "error", key: disconnectErrorKey(error) });
    } finally {
      setBusy(false);
    }
  };

  const googleMethod = methods?.google[0] ?? null;
  const canDisconnect = methods ? canDisconnectGoogle(methods) : false;
  const verifiedBadge = (verified: boolean) => (
    <ToneBadge tone={verified ? "success" : "neutral"}>
      {verified ? t("verifiedMark") : t("unverifiedMark")}
    </ToneBadge>
  );

  return (
    <section aria-labelledby="me-sign-in-heading" className="grid gap-2">
      <h2
        id="me-sign-in-heading"
        className="m-0 text-sm font-semibold text-foreground"
      >
        {t("signInMethods")}
      </h2>
      <div className="rounded-xl border border-border bg-card p-3">
        {query.isPending && (
          <div className="grid gap-3" aria-hidden="true">
            <Skeleton className="h-11 w-full" />
            <Skeleton className="h-11 w-full" />
          </div>
        )}
        {query.isError && (
          <InlineLoadError
            message={t("signInMethodsLoadFailed")}
            onRetry={() => void query.refetch()}
          />
        )}
        {methods && (
          <ul className="m-0 grid list-none gap-3 p-0">
            <MethodRow
              title={t("password")}
              detail={
                methods.has_password ? t("passwordIsSet") : t("passwordNotSet")
              }
              action={
                <Button
                  type="button"
                  variant="outline"
                  className="min-h-11"
                  onClick={() => setPasswordOpen(true)}
                >
                  {methods.has_password
                    ? t("passwordChangeAction")
                    : t("passwordSetAction")}
                </Button>
              }
            />
            {(googleMethod || options.google) && (
              <MethodRow
                title={t("googleAccount")}
                detail={
                  googleMethod ? (
                    <span dir="ltr" className="font-data">
                      {googleMethod.email}
                    </span>
                  ) : null
                }
                note={
                  googleMethod && !canDisconnect ? t("googleLastMethod") : null
                }
                action={
                  googleMethod ? (
                    <Button
                      type="button"
                      variant="outline"
                      className="min-h-11"
                      disabled={busy || !canDisconnect}
                      aria-busy={busy || undefined}
                      onClick={() => setDisconnectOpen(true)}
                    >
                      {t("googleDisconnect")}
                    </Button>
                  ) : (
                    <Button
                      type="button"
                      variant="outline"
                      className="min-h-11"
                      disabled={busy || !slug}
                      aria-busy={busy || undefined}
                      onClick={() => void connect()}
                    >
                      {busy && <LoadingSpinner size="sm" className="me-2" />}
                      {t("googleConnect")}
                    </Button>
                  )
                }
              />
            )}
            {methods.username && (
              <MethodRow
                title={t("identifierUsername")}
                detail={
                  <span dir="ltr" className="font-data">
                    {methods.username}
                  </span>
                }
              />
            )}
            {methods.email && (
              <MethodRow
                title={t("identifierEmail")}
                detail={
                  <span className="inline-flex flex-wrap items-center gap-2">
                    <span dir="ltr" className="font-data break-all">
                      {methods.email}
                    </span>
                    {verifiedBadge(methods.email_verified)}
                  </span>
                }
              />
            )}
            {methods.mobile && (
              <MethodRow
                title={t("phone")}
                detail={
                  <span className="inline-flex flex-wrap items-center gap-2">
                    <span dir="ltr" className="font-data tabular-nums">
                      {formatPhone(contactForDisplay(methods.mobile), locale)}
                    </span>
                    {verifiedBadge(methods.mobile_verified)}
                  </span>
                }
              />
            )}
          </ul>
        )}
        {feedback &&
          (feedback.kind === "error" ? (
            <FieldMessage
              ref={feedbackRef}
              tabIndex={-1}
              variant="error"
              role="alert"
              className="mt-3"
            >
              {t(feedback.key)}
            </FieldMessage>
          ) : (
            <p
              ref={feedbackRef}
              tabIndex={-1}
              role="status"
              className="m-0 mt-3 text-sm font-medium text-status-success"
            >
              {t(feedback.key)}
            </p>
          ))}
      </div>

      {passwordOpen && methods && (
        <PasswordSheet
          hasPassword={methods.has_password}
          onClose={() => setPasswordOpen(false)}
          onSaved={() => {
            setPasswordOpen(false);
            setFeedback({ kind: "ok", key: "passwordSaved" });
            void refresh();
          }}
        />
      )}

      <ConfirmDialog
        open={disconnectOpen}
        onOpenChange={setDisconnectOpen}
        title={t("googleDisconnectQuestion")}
        description={t("googleDisconnectBody")}
        confirmLabel={t("googleDisconnect")}
        cancelLabel={t("cancel")}
        variant="destructive"
        onConfirm={() => {
          setDisconnectOpen(false);
          void disconnect();
        }}
      />
    </section>
  );
}

function MethodRow({
  title,
  detail,
  note,
  action,
}: {
  title: string;
  detail?: ReactNode;
  note?: string | null;
  action?: ReactNode;
}) {
  return (
    <li className="flex flex-wrap items-center justify-between gap-3 border-t border-border pt-3 first:border-t-0 first:pt-0">
      <div className="grid min-w-0 flex-1 gap-0.5">
        <p className="m-0 text-sm font-semibold text-foreground">{title}</p>
        {detail && (
          <div className="text-sm text-muted-foreground">{detail}</div>
        )}
        {note && <p className="m-0 text-sm text-muted-foreground">{note}</p>}
      </div>
      {action && <div className="shrink-0">{action}</div>}
    </li>
  );
}

export default SignInMethods;
