"use client";

import type { Member, OAuthConnection } from "@falak/core/api/generated";
import {
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  ConfirmDialog,
  FieldMessage,
  Row,
  RowList,
  SegmentedControl,
  Skeleton,
} from "@manovaspace/ui";
import { useMemo, useState } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { McpEndpointCard } from "../../../components/McpEndpointCard";
import { ToneBadge } from "../../../components/ui";
import { useAuthState } from "../../../lib/auth";
import { useI18n } from "../../../lib/i18n";
import {
  canManageMember,
  type MemberTier,
  memberDisplayName,
} from "../../../lib/members";
import { minorUnitsToToman } from "../../../lib/payment-rules";
import { useCan } from "../../../shared/capabilities";
import { formatNumber } from "../../../shared/format";
import { formatDateTime } from "../../../shared/format-date";
import {
  useOrgMcpAudit,
  useOrgMcpConnections,
  useRevokeOrgMcpConnection,
} from "../api/mcp";
import { useMemberScan, useSelfMember } from "../api/members";
import { McpWriteSettingsCard } from "./McpWriteSettingsCard";

type DecisionFilter = "" | "allowed" | "denied";

function denyReasonText(
  reason: string,
  t: ReturnType<typeof useI18n>["t"],
): string {
  if (reason === "rate_limited") return t("orgMcpAuditDenyRateLimited");
  if (reason === "internal_error") return t("orgMcpAuditDenyInternalError");
  if (reason.startsWith("forbidden:")) {
    const permission = reason.slice("forbidden:".length);
    return `${t("orgMcpAuditDenyForbidden")} (${permission})`;
  }
  return reason;
}

/** Admin/owner panel to inspect and revoke connected AI assistants and view MCP activity. */
export function McpConnectionsSection() {
  const { locale, t, localizeDigits } = useI18n();
  const can = useCan();
  const { session } = useAuthState();
  const canViewConnections = can("iam.roles.read");
  const canManageMcpSettings = can("iam.assignments.manage");
  const canViewAudit = can("iam.audit.read");
  const canRevokeOthers =
    can("iam.members.suspend") || can("iam.assignments.manage");

  const selfSubject = session?.subject ?? "";
  const selfMember = useSelfMember(canViewConnections ? selfSubject : null);
  const callerTier: MemberTier | null = selfMember.data?.tier ?? null;

  const connQuery = useOrgMcpConnections(canViewConnections);
  const revokeMutation = useRevokeOrgMcpConnection();
  const roster = useMemberScan(canViewConnections || canViewAudit ? "" : null);

  const [decisionFilter, setDecisionFilter] = useState<DecisionFilter>("");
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
  const auditItems = auditQuery.data?.pages.flatMap((page) => page.items) ?? [];

  if (!canViewConnections && !canViewAudit) {
    return null;
  }

  const canRevokeConnection = (conn: OAuthConnection) => {
    if (conn.user_id === selfSubject) return true;
    if (!canRevokeOthers || !callerTier) return false;
    const target = membersBySubject.get(conn.user_id);
    if (!target) return callerTier === "owner";
    if (target.roles.some((role) => role.key === "developer")) return false;
    return canManageMember(callerTier, target.tier);
  };

  const labelForSubject = (subject: string) => {
    if (roster.isPending) return t("loading");
    if (roster.isError) return t("memberUnnamed");
    const m = membersBySubject.get(subject);
    return m ? memberDisplayName(m, locale) : t("memberUnnamed");
  };

  const clientLabel = (clientId: string) =>
    activeConnections.find((conn) => conn.client_id === clientId)
      ?.client_name || clientId;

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
    <div className="grid gap-6">
      {canViewConnections && (
        <McpWriteSettingsCard canManage={canManageMcpSettings} />
      )}
      {roster.isError && (
        <InlineLoadError
          message={t("orgMcpRosterLoadFailed")}
          onRetry={() => void roster.refetch()}
        />
      )}
      {canViewConnections && (
        <section id="org-mcp-connections">
          <Card>
            <CardHeader>
              <CardTitle>{t("orgMcpConnectionsTitle")}</CardTitle>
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
                  <div className="h-14 w-full" aria-busy="true">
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
                  <RowList variant="inset">
                    {activeConnections.map((conn) => (
                      <Row
                        key={conn.id}
                        trailing={
                          canRevokeConnection(conn) ? (
                            <Button
                              type="button"
                              variant="outline"
                              size="sm"
                              disabled={revokeMutation.isPending}
                              onClick={() => setConfirmTarget(conn)}
                            >
                              {t("mcpAssistantsRevoke")}
                            </Button>
                          ) : undefined
                        }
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
                      </Row>
                    ))}
                  </RowList>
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
                <CardTitle>{t("orgMcpAuditTitle")}</CardTitle>
                <SegmentedControl
                  aria-label={t("orgMcpAuditTitle")}
                  value={decisionFilter}
                  onChange={(next) => setDecisionFilter(next as DecisionFilter)}
                  options={[
                    { value: "", label: t("orgMcpAuditFilterAll") },
                    { value: "allowed", label: t("orgMcpAuditAllowed") },
                    { value: "denied", label: t("orgMcpAuditDenied") },
                  ]}
                />
              </div>
            </CardHeader>
            <CardContent>
              {auditQuery.isPending ? (
                <div className="h-14 w-full" aria-busy="true">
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
                <>
                  <RowList variant="inset">
                    {auditItems.map((entry) => (
                      <Row
                        key={entry.id}
                        trailing={
                          <span className="shrink-0 tabular-nums text-xs text-muted-foreground">
                            {localizeDigits(
                              formatDateTime(entry.created_at, locale, {
                                short: true,
                              }),
                            )}
                          </span>
                        }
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
                            <span className="font-data text-sm font-medium text-foreground">
                              {entry.tool_name}
                            </span>
                            <span className="text-xs text-muted-foreground">
                              {labelForSubject(entry.subject)}
                            </span>
                          </div>
                          <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                            <span>{clientLabel(entry.client_id)}</span>
                            {entry.deny_reason && (
                              <span>
                                {denyReasonText(entry.deny_reason, t)}
                              </span>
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
                                  formatNumber(
                                    minorUnitsToToman(entry.amount_minor_units),
                                    locale,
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
                                  className="inline-flex min-h-11 items-center text-primary underline underline-offset-2"
                                >
                                  {t("orgMcpAuditOpenDraft")}
                                </a>
                              )}
                          </div>
                        </div>
                      </Row>
                    ))}
                  </RowList>
                  {auditQuery.hasNextPage && (
                    <div className="mt-3 flex justify-center">
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        disabled={auditQuery.isFetchingNextPage}
                        onClick={() => void auditQuery.fetchNextPage()}
                      >
                        {t("orgMcpAuditLoadMore")}
                      </Button>
                    </div>
                  )}
                </>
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
