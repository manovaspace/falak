import type {
  McpSettings,
  McpSettingsInput,
  OAuthConnection,
} from "@falak/core/api/generated";
import {
  getIamMcpSettings,
  listIamMcpAudit,
  oauthListConnections,
  oauthRevokeConnection,
  updateIamMcpSettings,
} from "@falak/core/api/generated";
import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { oauthApiClient } from "../../../lib/oauth-authorize";
import { queryRoots } from "../../../shared/query-keys";

type GeneratedResult<T> = Promise<{
  data?: T;
  error?: unknown;
  response?: Response;
}>;

async function unwrapGenerated<T>(operation: GeneratedResult<T>): Promise<T> {
  const result = await operation;
  if (result.error !== undefined || !result.response?.ok) {
    throw new Error(`HTTP ${result.response?.status ?? 0}`);
  }
  return result.data as T;
}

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
    queryFn: () =>
      unwrapGenerated<McpSettings>(
        getIamMcpSettings({ client: oauthApiClient }),
      ),
    enabled,
  });
}

export function useUpdateOrgMcpSettings() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: McpSettingsInput) =>
      unwrapGenerated<McpSettings>(
        updateIamMcpSettings({ client: oauthApiClient, body: input }),
      ),
    onSuccess: (updated) => {
      client.setQueryData(orgMcpKeys.settings, updated);
    },
  });
}

export function useOrgMcpConnections(enabled = true) {
  return useQuery({
    queryKey: orgMcpKeys.connections,
    queryFn: async (): Promise<OAuthConnection[]> => {
      const body = await unwrapGenerated(
        oauthListConnections({
          client: oauthApiClient,
          query: { scope: "org" },
        }),
      );
      return Array.isArray(body.connections) ? body.connections : [];
    },
    enabled,
  });
}

export function useRevokeOrgMcpConnection() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (connectionId: string) => {
      await unwrapGenerated(
        oauthRevokeConnection({
          client: oauthApiClient,
          path: { connection_id: connectionId },
          query: { reason: "admin_revoked" },
        }),
      );
    },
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
  return useInfiniteQuery({
    queryKey: orgMcpKeys.audit(decision ?? "", normSub, normTool),
    queryFn: ({ pageParam }) =>
      unwrapGenerated(
        listIamMcpAudit({
          client: oauthApiClient,
          query: {
            cursor: pageParam,
            decision,
            subject: normSub || undefined,
            tool_name: normTool || undefined,
            page_size: 20,
          },
        }),
      ),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last) => last.next_cursor,
    enabled,
  });
}
