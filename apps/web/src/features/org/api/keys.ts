import type { MemberPageQuery } from "../../../lib/members";
import { queryRoots } from "../../../shared/query-keys";

export const accountKeys = {
  all: queryRoots.accounts,
  list: [...queryRoots.accounts, "list"] as const,
};

export const brandingKeys = {
  all: queryRoots.branding,
  current: [...queryRoots.branding, "current"] as const,
};

export const iamKeys = {
  all: queryRoots.iam,
  permissions: [...queryRoots.iam, "permissions"] as const,
  roles: [...queryRoots.iam, "roles"] as const,
  assignmentsAll: [...queryRoots.iam, "assignments"] as const,
  assignments: (subject: string) =>
    [...queryRoots.iam, "assignments", subject] as const,
  sites: [...queryRoots.iam, "sites"] as const,
  auditAll: [...queryRoots.iam, "audit"] as const,
  audit: (action: string, subject: string) =>
    [...queryRoots.iam, "audit", action, subject] as const,
  reviewPermission: (
    permission: string,
    scopeType?: "org" | "site" | "location",
    scopeId?: string,
  ) =>
    [
      ...queryRoots.iam,
      "review",
      "permission",
      permission,
      scopeType ?? "",
      scopeId ?? "",
    ] as const,
  reviewMember: (subject: string) =>
    [...queryRoots.iam, "review", "member", subject] as const,
  accessRequestsAll: [...queryRoots.iam, "access-requests"] as const,
  accessRequests: (status: string, page: number, pageSize: number) =>
    [...queryRoots.iam, "access-requests", status, page, pageSize] as const,
};

export const memberKeys = {
  all: queryRoots.members,
  page: (query: MemberPageQuery | null) =>
    query
      ? ([
          ...queryRoots.members,
          "page",
          query.q ?? "",
          query.page,
          query.page_size,
        ] as const)
      : ([...queryRoots.members, "page", "idle"] as const),
  scan: (q: string | null) =>
    q === null
      ? ([...queryRoots.members, "scan", "idle"] as const)
      : ([...queryRoots.members, "scan", q] as const),
  self: (subject: string) => [...queryRoots.members, "self", subject] as const,
  invites: [...queryRoots.members, "invites"] as const,
  offboarding: (subject: string) =>
    [...queryRoots.members, "offboarding", subject] as const,
};

export const moduleKeys = {
  all: queryRoots.modules,
};

export const planKeys = {
  status: queryRoots.planStatus,
};
