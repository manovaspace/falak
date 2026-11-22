"use client";

import { OpsApiError } from "@falak/core";
import { Badge, Button, Card, CardContent, Skeleton } from "@manovaspace/ui";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { staffListTenantOwners } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import { staffRequestError } from "../../lib/staff-errors";
import { InviteOwnerDialog } from "./InviteOwnerDialog";

interface TenantOwnersSectionProps {
  orgID: string;
}

/** Full subject ids are long; the list shows the head of the id. */
function shortSubject(subject: string): string {
  return subject.length > 12 ? `${subject.slice(0, 8)}…` : subject;
}

/**
 * Owners and admins of one tenant, with the pending owner invitations. Contacts
 * arrive masked from the API; no invite secret is ever fetched here.
 */
export function TenantOwnersSection({ orgID }: TenantOwnersSectionProps) {
  const { t, locale, localizeDigits } = useI18n();
  const [inviteOpen, setInviteOpen] = useState(false);

  const { data, isLoading, error } = useQuery({
    queryKey: ["staff", "tenant", orgID, "owners"],
    queryFn: async () => {
      const res = await staffListTenantOwners({ path: { id: orgID } });
      if (res.error || !res.data) {
        throw staffRequestError(res);
      }
      return res.data;
    },
    retry: false,
  });

  const dateLocale = locale === "fa" ? "fa-IR" : "en-US";
  const members = data?.members ?? [];
  const pending = data?.pending_invites ?? [];

  const loadErrorKey =
    error instanceof OpsApiError && error.status === 503
      ? "owners_service_unavailable"
      : "owners_load_failed";

  return (
    <Card className="border-border bg-card">
      <CardContent className="flex flex-col gap-5 p-6">
        <div className="flex items-center justify-between gap-3">
          <h2 className="text-base font-bold text-foreground">
            {t("owners_section_title")}
          </h2>
          {!error && (
            <Button
              variant="outline"
              size="sm"
              onClick={() => setInviteOpen(true)}
              className="min-h-11 text-xs"
            >
              {t("invite_owner")}
            </Button>
          )}
        </div>

        {isLoading && (
          <div className="flex flex-col gap-3">
            <Skeleton className="h-12 w-full" />
            <Skeleton className="h-12 w-full" />
          </div>
        )}

        {!isLoading && error && (
          <p className="text-sm text-destructive">{t(loadErrorKey)}</p>
        )}

        {!isLoading && !error && data && (
          <>
            {/* Members */}
            {members.length === 0 ? (
              <p className="text-sm text-muted-foreground">
                {t("owners_empty")}
              </p>
            ) : (
              <ul className="divide-y divide-border rounded-lg border border-border">
                {members.map((m) => (
                  <li
                    key={m.subject}
                    className="flex flex-col gap-2 p-4 sm:flex-row sm:items-center sm:justify-between"
                  >
                    <span
                      dir="ltr"
                      className="font-mono text-xs text-foreground"
                    >
                      {shortSubject(m.subject)}
                    </span>
                    <div className="flex items-center gap-3">
                      <Badge
                        variant={m.tier === "owner" ? "default" : "outline"}
                        className="text-xs"
                      >
                        {m.tier === "owner" ? t("tier_owner") : t("tier_admin")}
                      </Badge>
                      <span className="text-xs text-muted-foreground">
                        {t("joined_at_label")}:{" "}
                        {new Date(m.joined_at).toLocaleDateString(dateLocale)}
                      </span>
                    </div>
                  </li>
                ))}
              </ul>
            )}

            {/* Pending owner invitations */}
            <div className="flex flex-col gap-2">
              <h3 className="text-sm font-semibold text-foreground">
                {t("pending_invites_title")}
              </h3>
              {pending.length === 0 ? (
                <p className="text-sm text-muted-foreground">
                  {t("pending_invites_empty")}
                </p>
              ) : (
                <ul className="divide-y divide-border rounded-lg border border-border">
                  {pending.map((p) => (
                    <li
                      key={p.id}
                      className="flex flex-col gap-2 p-4 sm:flex-row sm:items-center sm:justify-between"
                    >
                      <div className="flex items-center gap-2">
                        <Badge variant="outline" className="text-xs">
                          {p.channel === "phone"
                            ? t("channel_phone")
                            : t("channel_email")}
                        </Badge>
                        <span
                          dir="ltr"
                          className="font-mono text-xs text-foreground"
                        >
                          {localizeDigits(p.contact_masked)}
                        </span>
                      </div>
                      <span className="text-xs text-muted-foreground">
                        {t("invite_expires_label")}:{" "}
                        {new Date(p.expires_at).toLocaleDateString(dateLocale)}
                      </span>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          </>
        )}
      </CardContent>

      <InviteOwnerDialog
        open={inviteOpen}
        onOpenChange={setInviteOpen}
        orgID={orgID}
      />
    </Card>
  );
}
