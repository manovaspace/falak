"use client";

import type { Member } from "@falak/core/api/generated";
import {
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  ConfirmDialog,
  FieldMessage,
  Skeleton,
} from "@manovaspace/ui";
import { useMemo, useState } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { McpEndpointCard } from "../../../components/McpEndpointCard";
import { ToneBadge } from "../../../components/ui";
import { useAuthState, usePermissions } from "../../../lib/auth";
import { useI18n } from "../../../lib/i18n";
import {
  canManageMember,
  type MemberTier,
  memberDisplayName,
} from "../../../lib/members";
import type { OAuthConnection } from "../../../lib/oauth-authorize";
import { formatDateTime } from "../../../shared/format-date";
import {
  useOrgMcpAudit,
  useOrgMcpConnections,
  useRevokeOrgMcpConnection,
} from "../api/mcp";
import { useMemberScan, useSelfMember } from "../api/members";
import { McpWriteSettingsCard } from "./McpWriteSettingsCard";

/** Admin/owner panel on `/org/members` to inspect and revoke connected AI assistants and view MCP activity. */
export function McpConnectionsSection() {
  const { locale, t, localizeDigits } = useI18n();
  const permissions = usePermissions();
  const { session } = useAuthState();
  const canViewConnections = permissions.has("iam.roles.read");
  const canManageMcpSettings = permissions.has("iam.assignments.manage");
  const canViewAudit = permissions.has("iam.audit.read");
  const canRevokeOthers =
    permissions.has("iam.members.suspend") ||
    permissions.has("iam.assignments.manage");

  const selfSubject = session?.subject ?? "";
  const selfMember = useSelfMember(canViewConnections ? selfSubject : null);
  const callerTier: MemberTier | null = selfMember.data?.tier ?? null;

  const connQuery = useOrgMcpConnections(canViewConnections);
  const revokeMutation = useRevokeOrgMcpConnection();
  const roster = useMemberScan(canViewConnections || canViewAudit ? "" : null);

  const [decisionFilter, setDecisionFilter] = useState<
    "" | "allowed" | "denied"
  >("");
  const auditQuery = useOrgMcpAudit({
    decision: decisionFilter || undefined,
    enabled: canViewAudit,
  });

  const [confirmTarget, setConfirmTarget] = useState<OAuthConnection | null>(
    null,
  );
  const [notice, setNotice] = useState<{
    tone: "ok" | "error";
    text: string;
  } | null>(null);

  const membersBySubject = useMemo(() => {
    const map = new Map<string, Member>();
    for (const m of roster.data ?? []) {
      map.set(m.subject, m);
    }
    return map;
  }, [roster.data]);

  const activeConnections = (connQuery.data ?? []).filter((c) => !c.revoked_at);
  const auditItems = auditQuery.data?.items ?? [];

  if (!canViewConnections && !canViewAudit) {
    return null;
  }

  const canRevokeConnection = (conn: OAuthConnection) => {
    if (conn.user_id === selfSubject) return true;
    if (!canRevokeOthers || !callerTier) return false;
    const target = membersBySubject.get(conn.user_id);
    if (!target) return callerTier === "owner";
    return canManageMember(callerTier, target.tier);
  };

  const labelForSubject = (subject: string) => {
    const m = membersBySubject.get(subject);
    return m ? memberDisplayName(m, locale) : t("memberUnnamed");
  };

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
    <div className="mt-6 grid gap-6">
      {canViewConnections && (
        <McpWriteSettingsCard canManage={canManageMcpSettings} />
      )}
      {canViewConnections && (
        <section id="org-mcp-connections">
          <Card>
            <CardHeader>
              <CardTitle>
                <span className="text-base">{t("orgMcpConnectionsTitle")}</span>
              </CardTitle>
            </CardHeader>
            <CardContent>
              <div className="grid gap-3">
                <McpEndpointCard />
                {notice && (
                  <FieldMessage
                    variant={notice.tone === "ok" ? "success" : "error"}
                  >
                    {notice.text}
                  </FieldMessage>
                )}
                {connQuery.isPending ? (
                  <div className="h-14 w-full">
                    <Skeleton />
                  </div>
                ) : connQuery.isError ? (
                  <InlineLoadError
                    message={t("orgMcpConnectionsLoadFailed")}
                    onRetry={() => void connQuery.refetch()}
                  />
                ) : activeConnections.length === 0 ? (
                  <p className="m-0 text-sm text-muted-foreground">
                    {t("orgMcpConnectionsEmpty")}
                  </p>
                ) : (
                  <ul className="m-0 grid list-none gap-2 p-0">
                    {activeConnections.map((conn) => (
                      <li
                        key={conn.id}
                        className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-border/70 px-3 py-2.5"
                      >
                        <div className="min-w-0 grid gap-1">
                          <div className="flex flex-wrap items-center gap-2">
                            <span className="text-sm font-medium text-foreground">
                              {labelForSubject(conn.user_id)}
                            </span>
                            <ToneBadge tone="neutral">
                              {conn.client_name || conn.client_id}
                            </ToneBadge>
                          </div>
                          <span className="text-xs text-muted-foreground tabular-nums">
                            {t("mcpAssistantsConnectedAt").replace(
                              "{date}",
                              localizeDigits(
                                formatDateTime(conn.created_at, locale, {
                                  short: true,
                                }),
                              ),
                            )}
                          </span>
                        </div>
                        {canRevokeConnection(conn) && (
                          <Button
                            type="button"
                            variant="outline"
                            size="sm"
                            disabled={revokeMutation.isPending}
                            onClick={() => setConfirmTarget(conn)}
                          >
                            {t("mcpAssistantsRevoke")}
                          </Button>
                        )}
                      </li>
                    ))}
                  </ul>
                )}
              </div>
            </CardContent>
          </Card>
        </section>
      )}

      {canViewAudit && (
        <section id="org-mcp-audit">
          <Card>
            <CardHeader>
              <div className="flex flex-wrap items-center justify-between gap-3">
                <CardTitle>
                  <span className="text-base">{t("orgMcpAuditTitle")}</span>
                </CardTitle>
                <div className="flex flex-wrap items-center gap-1.5">
                  {(["", "allowed", "denied"] as const).map((val) => (
                    <Button
                      key={val || "all"}
                      type="button"
                      size="sm"
                      variant={decisionFilter === val ? "default" : "outline"}
                      onClick={() => setDecisionFilter(val)}
                    >
                      {val === ""
                        ? t("orgMcpAuditFilterAll")
                        : val === "allowed"
                          ? t("orgMcpAuditAllowed")
                          : t("orgMcpAuditDenied")}
                    </Button>
                  ))}
                </div>
              </div>
            </CardHeader>
            <CardContent>
              {auditQuery.isPending ? (
                <div className="h-14 w-full">
                  <Skeleton />
                </div>
              ) : auditQuery.isError ? (
                <InlineLoadError
                  message={t("orgMcpAuditLoadFailed")}
                  onRetry={() => void auditQuery.refetch()}
                />
              ) : auditItems.length === 0 ? (
                <p className="m-0 text-sm text-muted-foreground">
                  {t("orgMcpAuditEmpty")}
                </p>
              ) : (
                <ul className="m-0 grid list-none gap-2 p-0">
                  {auditItems.map((entry) => (
                    <li
                      key={entry.id}
                      className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-border/70 px-3 py-2 text-xs"
                    >
                      <div className="min-w-0 grid gap-1">
                        <div className="flex flex-wrap items-center gap-2">
                          <ToneBadge
                            tone={
                              entry.decision === "allowed"
                                ? "success"
                                : "warning"
                            }
                          >
                            {entry.decision === "allowed"
                              ? t("orgMcpAuditAllowed")
                              : t("orgMcpAuditDenied")}
                          </ToneBadge>
                          <span className="font-data font-medium text-foreground">
                            {entry.tool_name}
                          </span>
                          <span className="text-muted-foreground">
                            {labelForSubject(entry.subject)}
                          </span>
                        </div>
                        <div className="flex flex-wrap items-center gap-2 text-muted-foreground">
                          <span>{entry.client_id}</span>
                          {entry.deny_reason && (
                            <span>{entry.deny_reason}</span>
                          )}
                          {entry.unmasked_categories.length > 0 && (
                            <span>
                              {t("orgMcpAuditUnmasked").replace(
                                "{fields}",
                                entry.unmasked_categories.join(", "),
                              )}
                            </span>
                          )}
                          {entry.entity_type && (
                            <span>
                              {t("orgMcpAuditEntity").replace(
                                "{entity}",
                                entry.entity_type,
                              )}
                            </span>
                          )}
                          {entry.amount_minor_units != null && (
                            <span className="tabular-nums">
                              {t("orgMcpAuditAmount").replace(
                                "{amount}",
                                localizeDigits(
                                  Math.round(
                                    entry.amount_minor_units / 10,
                                  ).toLocaleString(),
                                ),
                              )}
                            </span>
                          )}
                          {entry.confirmation_ref &&
                            (entry.confirmation_ref.startsWith("/") ||
                              entry.confirmation_ref.startsWith(
                                "https://",
                              )) && (
                              <a
                                href={entry.confirmation_ref}
                                className="text-primary underline underline-offset-2"
                              >
                                {t("orgMcpAuditOpenDraft")}
                              </a>
                            )}
                        </div>
                      </div>
                      <span className="shrink-0 tabular-nums text-muted-foreground">
                        {localizeDigits(
                          formatDateTime(entry.created_at, locale, {
                            short: true,
                          }),
                        )}
                      </span>
                    </li>
                  ))}
                </ul>
              )}
            </CardContent>
          </Card>
        </section>
      )}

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
    </div>
  );
}
