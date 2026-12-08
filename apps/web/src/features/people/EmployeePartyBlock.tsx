"use client";

import type { Party, PartyEngagement } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Badge,
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@manovaspace/ui";
import Link from "next/link";
import { useI18n } from "../../lib/i18n";
import type { MessageKey } from "../../lib/i18n/messages";
import { useCan } from "../../shared/capabilities";
import { formatDateTime } from "../../shared/format-date";

const ENGAGEMENT_TYPE_KEYS: Record<string, MessageKey> = {
  full_time: "employeePartyTypeFullTime",
  part_time: "employeePartyTypePartTime",
  hourly: "employeePartyTypeHourly",
  daily: "employeePartyTypeDaily",
  contractor: "employeePartyTypeContractor",
  intern: "employeePartyTypeIntern",
  partner: "employeePartyTypePartner",
};

export type EmployeePartyBlockProps = {
  fallbackName: string;
  partyId: string | null | undefined;
  engagementId: string | null | undefined;
  party: Party | undefined;
  isLoading: boolean;
  isError: boolean;
  onRetry: () => void;
};

/** Party summary card on `/people/staff/[id]` (never displays raw IDs). */
export function EmployeePartyBlock({
  fallbackName,
  partyId,
  engagementId,
  party,
  isLoading,
  isError,
  onRetry,
}: EmployeePartyBlockProps) {
  const { locale, t } = useI18n();
  const can = useCan();
  const canReadParty = can("parties.read");
  const canWriteParty = can("parties.write");

  const engagement: PartyEngagement | undefined =
    party?.engagements?.find((e) => e.id === engagementId) ??
    party?.engagements?.find((e) => e.is_active);

  const displayName = party?.display_name ?? fallbackName;

  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between gap-2">
        <CardTitle>{displayName}</CardTitle>
        {party && (
          <Badge variant={party.is_active ? "secondary" : "outline"}>
            {t(party.is_active ? "active" : "inactive")}
          </Badge>
        )}
      </CardHeader>
      <CardContent className="flex flex-col gap-3">
        {!partyId ? (
          <Alert>
            <AlertDescription>
              <strong>{t("employeePartyPendingLink")}</strong> —{" "}
              {t("employeePartyNotLinked")}
            </AlertDescription>
          </Alert>
        ) : isLoading ? (
          <div className="h-16 w-full rounded-md bg-muted" aria-busy="true" />
        ) : isError ? (
          <Alert variant="destructive">
            <AlertDescription className="flex items-center justify-between gap-2">
              <span>{t("employeePartyLoadError")}</span>
              <Button
                type="button"
                size="sm"
                variant="outline"
                onClick={onRetry}
              >
                {t("retry")}
              </Button>
            </AlertDescription>
          </Alert>
        ) : !engagement ? (
          <p className="m-0 text-sm text-muted-foreground">
            {t("employeePartyNoEngagement")}
          </p>
        ) : (
          <dl className="grid grid-cols-1 gap-2 text-sm sm:grid-cols-2">
            <div>
              <dt className="text-muted-foreground">
                {t("employeePartyEngagementType")}
              </dt>
              <dd>
                {t(
                  ENGAGEMENT_TYPE_KEYS[engagement.type] ??
                    "employeePartyNoEngagement",
                )}
              </dd>
            </div>
            {engagement.label && (
              <div>
                <dt className="text-muted-foreground">
                  {t("employeePartySite")}
                </dt>
                <dd>{engagement.label}</dd>
              </div>
            )}
            {engagement.starts_on && (
              <div>
                <dt className="text-muted-foreground">
                  {t("employeePartyStartDate")}
                </dt>
                <dd>{formatDateTime(engagement.starts_on, locale)}</dd>
              </div>
            )}
            {engagement.ends_on && (
              <div>
                <dt className="text-muted-foreground">
                  {t("employeePartyEndDate")}
                </dt>
                <dd>{formatDateTime(engagement.ends_on, locale)}</dd>
              </div>
            )}
          </dl>
        )}

        {!canWriteParty && partyId && (
          <p className="m-0 text-xs text-muted-foreground">
            {t("employeePartyEditEngagementHint")}
          </p>
        )}

        {canReadParty && partyId && (
          <div>
            <Button asChild variant="link" size="touch">
              <Link href={`/org/parties/${partyId}`}>
                {t("employeePartyViewParty")}
              </Link>
            </Button>
          </div>
        )}
      </CardContent>
    </Card>
  );
}
