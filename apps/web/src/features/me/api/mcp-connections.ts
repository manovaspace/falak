import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  listOAuthConnections,
  requestMcpAccess,
  revokeOAuthConnection,
} from "../../../lib/oauth-authorize";
import { queryRoots } from "../../../shared/query-keys";

export const mcpConnectionKeys = {
  self: [...queryRoots.auth, "oauth-connections", "self"] as const,
};

export function useMyMcpConnections(enabled = true) {
  return useQuery({
    queryKey: mcpConnectionKeys.self,
    queryFn: () => listOAuthConnections({ scope: "self" }),
    enabled,
  });
}

export function useRevokeMyMcpConnection() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (connectionId: string) =>
      revokeOAuthConnection(connectionId, "user_revoked"),
    onSuccess: () =>
      client.invalidateQueries({ queryKey: mcpConnectionKeys.self }),
  });
}

export function useRequestMcpAccess() {
  return useMutation({
    mutationFn: (note?: string) => requestMcpAccess(note),
  });
}
