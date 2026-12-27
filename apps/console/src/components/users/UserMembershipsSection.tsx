"use client";

import { Badge, Button, Card, CardContent } from "@manovaspace/ui";
import Link from "next/link";
import type { StaffUserMembership } from "../../lib/api";
import { useI18n } from "../../lib/i18n";

interface UserMembershipsSectionProps {
  memberships: StaffUserMembership[];
  formatDate: (value: string) => string;
  statusLabel: (status: string) => string;
}

export function UserMembershipsSection({
  memberships,
  formatDate,
  statusLabel,
}: UserMembershipsSectionProps) {
  const { t, localizeDigits } = useI18n();

  const roleLabel = (role: string) => {
    switch (role) {
      case "owner":
        return t("tier_owner");
      case "admin":
        return t("tier_admin");
      case "member":
        return t("tier_member");
      default:
        return role;
    }
  };

  const statusVariant = (status: string) => {
    switch (status.toLowerCase()) {
      case "active":
        return "success";
      case "disabled":
      case "suspended":
        return "danger";
      case "pending":
      case "invited":
      case "signup_pending":
        return "warning";
      default:
        return "neutral";
    }
  };

  return (
    <Card className="border-border bg-card">
      <CardContent className="flex flex-col gap-4 p-6">
        <h2 className="text-base font-bold text-foreground">
          {t("user_memberships_title")} ({localizeDigits(memberships.length)})
        </h2>
        {memberships.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            {t("user_memberships_empty")}
          </p>
        ) : (
          <div className="divide-y divide-border rounded-lg border border-border">
            {memberships.map((membership) => (
              <div
                key={membership.org_id}
                className="flex flex-col gap-2 p-4 sm:flex-row sm:items-center sm:justify-between"
              >
                <div className="flex min-w-0 flex-col gap-0.5">
                  <span className="font-bold text-sm text-foreground break-words">
                    {membership.org_name}
                  </span>
                  <span className="text-xs text-muted-foreground">
                    {t("joined_at_label")}: {formatDate(membership.joined_at)}
                  </span>
                </div>
                <div className="flex flex-wrap items-center gap-2">
                  <Badge variant="outline">{roleLabel(membership.role)}</Badge>
                  <Badge variant={statusVariant(membership.status)}>
                    {statusLabel(membership.status)}
                  </Badge>
                  {membership.org_slug && (
                    <Button asChild variant="ghost" size="sm">
                      <Link href={`/tenants/${membership.org_id}`}>
                        {t("manage")}
                      </Link>
                    </Button>
                  )}
                </div>
              </div>
            ))}
          </div>
        )}
      </CardContent>
    </Card>
  );
}
