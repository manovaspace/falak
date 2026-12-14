"use client";

import {
  Alert,
  AlertDescription,
  Button,
  ConfirmDialog,
  FieldMessage,
  Skeleton,
} from "@manovaspace/ui";
import { useState } from "react";
import { InlineLoadError } from "../../components/InlineLoadError";
import { McpEndpointCard } from "../../components/McpEndpointCard";
import { ToneBadge } from "../../components/ui";
import { usePermissions } from "../../lib/auth";
import { useI18n } from "../../lib/i18n";
import type { OAuthConnection } from "../../lib/oauth-authorize";
import { formatDateTime } from "../../shared/format-date";
import {
  useMyMcpConnections,
  useRequestMcpAccess,
  useRevokeMyMcpConnection,
} from "./api/mcp-connections";

/** Self-service list and immediate revocation of delegated AI assistant connections on `/me`. */
export function ConnectedAssistants() {
  const { locale, t, localizeDigits } = useI18n();
  const permissions = usePermissions();
  const canUseMcp = permissions.has("settings.mcp.use");
  const query = useMyMcpConnections(true);
  const revokeMutation = useRevokeMyMcpConnection();
  const requestMutation = useRequestMcpAccess();
  const [confirmTarget, setConfirmTarget] = useState<OAuthConnection | null>(
    null,
  );
  const [notice, setNotice] = useState<{
    tone: "ok" | "error";
    text: string;
  } | null>(null);

  const items = (query.data ?? []).filter((c) => !c.revoked_at);

  const handleRevoke = async () => {
    if (!confirmTarget) return;
    setNotice(null);
    try {
      await revokeMutation.mutateAsync(confirmTarget.id);
      setNotice({ tone: "ok", text: t("mcpAssistantsRevoked") });
    } catch {
      setNotice({ tone: "error", text: t("mcpAssistantsRevokeFailed") });
    } finally {
      setConfirmTarget(null);
    }
  };

  return (
    <section
      aria-labelledby="me-connected-assistants-heading"
      className="grid gap-2"
    >
      <div className="grid gap-1">
        <h2
          id="me-connected-assistants-heading"
          className="m-0 text-sm font-semibold text-foreground"
        >
          {t("mcpAssistantsTitle")}
        </h2>
        <p className="m-0 text-xs text-muted-foreground">
          {t("mcpAssistantsSubtitle")}
        </p>
      </div>

      <div className="grid gap-3 rounded-xl border border-border bg-card p-4">
        {canUseMcp && <McpEndpointCard />}
        {!canUseMcp && (
          <Alert>
            <AlertDescription>
              <div className="flex flex-wrap items-center justify-between gap-3">
                <span className="text-xs">
                  {t("mcpAssistantsNoAccessNotice")}
                </span>
                {requestMutation.isSuccess ? (
                  <ToneBadge tone="success">
                    {t("mcpRequestAccessSent")}
                  </ToneBadge>
                ) : (
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    disabled={requestMutation.isPending}
                    onClick={() => {
                      setNotice(null);
                      void requestMutation
                        .mutateAsync("Requested from /me profile")
                        .catch(() =>
                          setNotice({
                            tone: "error",
                            text: t("mcpRequestAccessFailed"),
                          }),
                        );
                    }}
                  >
                    {t("mcpRequestAccess")}
                  </Button>
                )}
              </div>
            </AlertDescription>
          </Alert>
        )}

        {notice && (
          <FieldMessage variant={notice.tone === "ok" ? "success" : "error"}>
            {notice.text}
          </FieldMessage>
        )}

        {query.isPending ? (
          <div className="grid gap-2">
            <div className="h-12 w-full">
              <Skeleton />
            </div>
            <div className="h-12 w-full">
              <Skeleton />
            </div>
          </div>
        ) : query.isError ? (
          <InlineLoadError
            message={t("mcpAssistantsLoadFailed")}
            onRetry={() => void query.refetch()}
          />
        ) : items.length === 0 ? (
          <p className="m-0 text-xs text-muted-foreground">
            {t("mcpAssistantsEmpty")}
          </p>
        ) : (
          <ul className="m-0 grid list-none gap-2 p-0">
            {items.map((conn) => {
              const createdLabel = t("mcpAssistantsConnectedAt").replace(
                "{date}",
                localizeDigits(
                  formatDateTime(conn.created_at, locale, { short: true }),
                ),
              );
              const lastUsedLabel = conn.last_used_at
                ? t("mcpAssistantsLastUsed").replace(
                    "{date}",
                    localizeDigits(
                      formatDateTime(conn.last_used_at, locale, {
                        short: true,
                      }),
                    ),
                  )
                : null;
              return (
                <li
                  key={conn.id}
                  className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-border/70 px-3 py-2.5"
                >
                  <div className="min-w-0 grid gap-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="text-sm font-medium text-foreground">
                        {conn.client_name || conn.client_id}
                      </span>
                      <ToneBadge tone="neutral">
                        {conn.scopes.join(", ") || "mcp:read"}
                      </ToneBadge>
                    </div>
                    <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground tabular-nums">
                      <span>{createdLabel}</span>
                      {lastUsedLabel && (
                        <>
                          <span aria-hidden="true">·</span>
                          <span>{lastUsedLabel}</span>
                        </>
                      )}
                    </div>
                  </div>
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    disabled={revokeMutation.isPending}
                    onClick={() => setConfirmTarget(conn)}
                  >
                    {t("mcpAssistantsRevoke")}
                  </Button>
                </li>
              );
            })}
          </ul>
        )}
      </div>

      <ConfirmDialog
        open={confirmTarget !== null}
        onOpenChange={(open) => {
          if (!open) setConfirmTarget(null);
        }}
        title={t("mcpAssistantsRevokeTitle").replace(
          "{client}",
          confirmTarget?.client_name || confirmTarget?.client_id || "",
        )}
        description={t("mcpAssistantsRevokeBody")}
        confirmLabel={t("mcpAssistantsRevoke")}
        cancelLabel={t("cancel")}
        variant="destructive"
        onConfirm={() => void handleRevoke()}
      />
    </section>
  );
}
