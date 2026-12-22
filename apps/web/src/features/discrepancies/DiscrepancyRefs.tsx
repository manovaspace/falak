"use client";

import { Row, RowList } from "@manovaspace/ui";
import Link from "next/link";
import { useI18n } from "../../lib/i18n";
import type { DiscrepancyRefSummary } from "./api/types";

type EntityRef = { module: string; type: string; id: string };

function refKey(ref: EntityRef): string {
  return `${ref.module}:${ref.type}:${ref.id}`;
}

/**
 * Source or resulting records as a list. An accessible record with a route is
 * a link; an inaccessible one shows only its label, with no status, amount or
 * link. A record with no summary in the response shows the restricted copy.
 */
export function DiscrepancyRefs({
  title,
  refs,
  summaries,
}: {
  title: string;
  refs: EntityRef[];
  summaries: DiscrepancyRefSummary[] | undefined;
}) {
  const { t } = useI18n();
  if (refs.length === 0) return null;

  const byKey = new Map(
    (summaries ?? []).map((summary) => [refKey(summary.ref), summary]),
  );

  return (
    <section className="space-y-2">
      <h3 className="text-sm font-semibold">{title}</h3>
      <RowList variant="inset">
        {refs.map((ref) => {
          const summary = byKey.get(refKey(ref));
          if (!summary) {
            return (
              <Row key={refKey(ref)}>
                <span className="text-muted-foreground">
                  {t("discrepancyRestrictedSource")}
                </span>
              </Row>
            );
          }
          if (summary.accessible && summary.path) {
            return (
              <Row key={refKey(ref)} asChild>
                <Link
                  href={summary.path}
                  className="flex min-h-11 items-center py-1.5"
                >
                  {summary.label}
                </Link>
              </Row>
            );
          }
          return (
            <Row key={refKey(ref)}>
              <span>{summary.label}</span>
            </Row>
          );
        })}
      </RowList>
    </section>
  );
}
