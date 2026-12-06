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
    <div className="detail-cards">
      <section className="mt-9 md:mt-12">
        <div className="flex items-center justify-between mb-4">
          <h3>{t("specifications")}</h3>
        </div>
        <div className="detail-grid">
          <div>
            <dt>{t("reasonType")}</dt>
            <dd>{reason.type ? t(reason.type) : "—"}</dd>
          </div>
          <div>
            <dt>{t("requiresDescription")}</dt>
            <dd>{reason.isOther ? t("yes") : t("no")}</dd>
          </div>
          <div>
            <dt>{t("usageCount")}</dt>
            <dd>{localizeDigits(String(usageCount))}</dd>
          </div>
        </div>
      </section>
    </div>
  );
}
