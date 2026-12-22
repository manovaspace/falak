"use client";

import { buttonVariants, cn } from "@manovaspace/ui";
import Link from "next/link";
import { useI18n } from "../../lib/i18n";
import { useCan } from "../../shared/capabilities";

/**
 * Contextual cross-links from a provider or party detail sheet to the cheque
 * register (`finance.cheques.read`) and guarantees register
 * (`finance.guarantees.manage`). Renders nothing when the viewer holds neither.
 */
export function CounterpartyChequeLinks({
  partyId,
  partyName,
  onNavigate,
}: {
  partyId: string;
  partyName: string;
  onNavigate?: () => void;
}) {
  const { t } = useI18n();
  const can = useCan();
  const canReadCheques = can("finance.cheques.read");
  const canManageGuarantees = can("finance.guarantees.manage");

  if (!canReadCheques && !canManageGuarantees) return null;

  const trimmedName = partyName.trim();
  const chequesHref = trimmedName
    ? `/finance/cheques?q=${encodeURIComponent(trimmedName)}`
    : "/finance/cheques";
  const guaranteesHref = `/finance/cheques/guarantees?party=${encodeURIComponent(partyId)}`;

  return (
    <div className="flex flex-wrap gap-2">
      {canReadCheques && (
        <Link
          href={chequesHref}
          onClick={onNavigate}
          className={cn(
            buttonVariants({ variant: "outline" }),
            "min-h-11 flex-1",
          )}
        >
          {t("partyViewCheques")}
        </Link>
      )}
      {canManageGuarantees && (
        <Link
          href={guaranteesHref}
          onClick={onNavigate}
          className={cn(
            buttonVariants({ variant: "outline" }),
            "min-h-11 flex-1",
          )}
        >
          {t("partyViewGuarantees")}
        </Link>
      )}
    </div>
  );
}
