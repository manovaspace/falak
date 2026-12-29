"use client";

import type {
  IamAssignmentInput,
  IamRoleCloneInput,
  IamRoleInput,
} from "@falak/core/api/generated";
import {
  type QueryClient,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { MAX_SCROLL_LOADS } from "../../../lib/list";
import { opsApi } from "../../../shared/api";
import type { SiteOption } from "../model/iam";
import { accountKeys, iamKeys } from "./keys";

/** Audit rows per request; the API caps any page at 100. */
export const IAM_AUDIT_PAGE_SIZE = 20;

/** Pending access requests per page. */
export const ACCESS_REQUESTS_PAGE_SIZE = 20;

/** Every access write changes the audit log and may change the account list. */
function invalidateAccess(client: QueryClient) {
  return Promise.all([
    client.invalidateQueries({ queryKey: iamKeys.roles }),
    client.invalidateQueries({ queryKey: iamKeys.assignmentsAll }),
    client.invalidateQueries({ queryKey: iamKeys.auditAll }),
    client.invalidateQueries({ queryKey: accountKeys.list }),
  ]);
}

/** Organization sites for the scope picker and existing site-scoped grants. */
export function useSiteOptions(enabled = true) {
  const query = useQuery({
    queryKey: iamKeys.sites,
    queryFn: () => opsApi.listSites(true),
    enabled,
  });
  const sites: SiteOption[] = (query.data ?? []).map((site) => ({
    id: site.id,
    name: site.name,
    active: site.active,
  }));
  return { sites, isPending: query.isPending, isError: query.isError };
}

export function useIamPermissions(enabled = true) {
  return useQuery({
    queryKey: iamKeys.permissions,
    queryFn: () => opsApi.listIamPermissions(),
    enabled,
    staleTime: 5 * 60_000,
  });
}

export function useIamRoles(enabled = true) {
  return useQuery({
    queryKey: iamKeys.roles,
    queryFn: () => opsApi.listIamRoles(),
    enabled,
  });
}

export function useCreateIamRole() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: IamRoleInput) => opsApi.createIamRole(input),
    onSuccess: () => invalidateAccess(client),
  });
}

export function useCloneIamRole() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({
      sourceKey,
      input,
    }: {
      sourceKey: string;
      input: IamRoleCloneInput;
    }) => opsApi.cloneIamRole(sourceKey, input),
    onSuccess: () => invalidateAccess(client),
  });
}

export function useUpdateIamRole() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ key, input }: { key: string; input: IamRoleInput }) =>
      opsApi.updateIamRole(key, {
        name: input.name,
        permissions: input.permissions,
        ...(input.reason ? { reason: input.reason } : {}),
      }),
    onSuccess: () => invalidateAccess(client),
  });
}

export function useDeleteIamRole() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({
      key,
      moveTo,
      reason,
    }: {
      key: string;
      moveTo?: string;
      reason?: string;
    }) => opsApi.deleteIamRole(key, moveTo, reason),
    onSuccess: () => invalidateAccess(client),
  });
}

/** Grants for one subject; disabled until a subject is chosen. */
export function useIamAssignments(subject: string | null, enabled = true) {
  return useQuery({
    queryKey: iamKeys.assignments(subject ?? ""),
    queryFn: () => opsApi.listIamAssignments(subject ?? ""),
    enabled: enabled && Boolean(subject),
  });
}

export function useCreateIamAssignment() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: IamAssignmentInput) =>
      opsApi.createIamAssignment(input),
    onSuccess: () => invalidateAccess(client),
  });
}

export function useDeleteIamAssignment() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => opsApi.deleteIamAssignment(id),
    onSuccess: () => invalidateAccess(client),
  });
}

/**
 * One audit page set, filtered by action and subject. The next page is fetched
 * with the cursor the API returned, so new rows never shift the list.
 */
export function useIamAudit({
  action,
  subject,
  enabled = true,
}: {
  action?: string;
  subject?: string;
  enabled?: boolean;
}) {
  const normalizedSubject = subject?.trim() ?? "";
  return useInfiniteQuery({
    queryKey: iamKeys.audit(action ?? "", normalizedSubject),
    queryFn: ({ pageParam }) =>
      opsApi.listIamAudit({
        cursor: pageParam,
        action: action || undefined,
        subject: normalizedSubject || undefined,
        page_size: IAM_AUDIT_PAGE_SIZE,
      }),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (last, pages) =>
      pages.length >= MAX_SCROLL_LOADS ? undefined : last.next_cursor,
    enabled,
  });
}

export function useIamPermissionReview(
  permission: string,
  query?: { scope_type?: "org" | "site" | "location"; scope_id?: string },
  enabled = true,
) {
  return useQuery({
    queryKey: iamKeys.reviewPermission(
      permission,
      query?.scope_type,
      query?.scope_id,
    ),
    queryFn: () => opsApi.reviewIamPermission(permission, query),
    enabled: enabled && Boolean(permission),
  });
}

export function useIamMemberReview(subject: string, enabled = true) {
  return useQuery({
    queryKey: iamKeys.reviewMember(subject),
    queryFn: () => opsApi.reviewIamMember(subject),
    enabled: enabled && Boolean(subject),
  });
}

export function useIamAccessRequests(
  enabled = true,
  page = 1,
  pageSize = ACCESS_REQUESTS_PAGE_SIZE,
) {
  return useQuery({
    queryKey: iamKeys.accessRequests("pending", page, pageSize),
    queryFn: () =>
      opsApi.listIamAccessRequests({
        status: "pending",
        page,
        page_size: pageSize,
      }),
    enabled,
  });
}

export function useResolveIamAccessRequest() {
  const client = useQueryClient();
  return useMutation<
    unknown,
    unknown,
    { id: string; decision: "approved" | "dismissed" }
  >({
    mutationFn: ({ id, decision }) =>
      opsApi.resolveIamAccessRequest(id, { decision }),
    onSuccess: () =>
      Promise.all([
        client.invalidateQueries({ queryKey: iamKeys.accessRequestsAll }),
        invalidateAccess(client),
      ]),
  });
}
