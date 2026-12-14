import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  getMcpSettings,
  listMcpAudit,
  listOAuthConnections,
  revokeOAuthConnection,
  updateMcpSettings,
} from "../../../lib/oauth-authorize";
import { queryRoots } from "../../../shared/query-keys";

export const orgMcpKeys = {
  connections: [...queryRoots.iam, "oauth-connections", "org"] as const,
  settings: [...queryRoots.iam, "mcp-settings"] as const,
  audit: (decision: string, subject: string, toolName: string) =>
    [...queryRoots.iam, "mcp-audit", decision, subject, toolName] as const,
  auditAll: [...queryRoots.iam, "mcp-audit"] as const,
};

export function useOrgMcpSettings(enabled = true) {
  return useQuery({
    queryKey: orgMcpKeys.settings,
    queryFn: () => getMcpSettings(),
    enabled,
  });
}

export function useUpdateOrgMcpSettings() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: updateMcpSettings,
    onSuccess: (updated) => {
      client.setQueryData(orgMcpKeys.settings, updated);
    },
  });
}

export function useOrgMcpConnections(enabled = true) {
  return useQuery({
    queryKey: orgMcpKeys.connections,
    queryFn: () => listOAuthConnections({ scope: "org" }),
    enabled,
  });
}

export function useRevokeOrgMcpConnection() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (connectionId: string) =>
      revokeOAuthConnection(connectionId, "admin_revoked"),
    onSuccess: () =>
      client.invalidateQueries({ queryKey: orgMcpKeys.connections }),
  });
}

export function useOrgMcpAudit({
  decision,
  subject,
  toolName,
  enabled = true,
}: {
  decision?: "allowed" | "denied";
  subject?: string;
  toolName?: string;
  enabled?: boolean;
}) {
  const normSub = subject?.trim() ?? "";
  const normTool = toolName?.trim() ?? "";
  return useQuery({
    queryKey: orgMcpKeys.audit(decision ?? "", normSub, normTool),
    queryFn: () =>
      listMcpAudit({
        decision,
        subject: normSub || undefined,
        tool_name: normTool || undefined,
        page_size: 20,
      }),
    enabled,
  });
}
