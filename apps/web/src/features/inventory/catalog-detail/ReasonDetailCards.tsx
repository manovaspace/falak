"use client";

import { type Locale, useI18n } from "../../../lib/i18n";
import type { NamedEntity } from "../../../lib/store";
import { useLedgerPage } from "../api/ledger";

export function ReasonDetailCards({
  reason,
  locale: _locale,
}: {
  reason: NamedEntity;
  locale?: Locale;
}) {
  const { t, localizeDigits } = useI18n();
  // The API counts every ledger line recorded with this reason, across all history.
  const { total: usageCount } = useLedgerPage({ reason_code: reason.id }, 1);

  return (
    <div className="flex flex-col gap-6">
      <section className="mt-9 md:mt-12">
        <div className="flex items-center justify-between mb-4">
          <h3>{t("specifications")}</h3>
        </div>
        <dl className="m-0 grid grid-cols-2 gap-4 rounded-xl border border-border bg-card p-4 sm:grid-cols-3">
          <div>
            <dt className="mb-1 text-xs text-muted-foreground">
              {t("reasonType")}
            </dt>
            <dd className="m-0 text-sm font-semibold">
              {reason.type ? t(reason.type) : "—"}
            </dd>
          </div>
          <div>
            <dt className="mb-1 text-xs text-muted-foreground">
              {t("requiresDescription")}
            </dt>
            <dd className="m-0 text-sm font-semibold">
              {reason.isOther ? t("yes") : t("no")}
            </dd>
          </div>
          <div>
            <dt className="mb-1 text-xs text-muted-foreground">
              {t("usageCount")}
            </dt>
            <dd className="m-0 text-sm font-semibold">
              {localizeDigits(String(usageCount))}
            </dd>
          </div>
        </dl>
      </section>
    </div>
  );
}
