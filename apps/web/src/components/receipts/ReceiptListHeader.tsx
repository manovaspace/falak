"use client";

import { useI18n } from "../../lib/i18n";

/** Column header above the desktop receipt rows; hidden on phones. */
export function ReceiptListHeader() {
  const { locale, t } = useI18n();

  return (
    <div className="hidden lg:grid grid-cols-[2.5rem_minmax(0,1fr)_10rem_12rem_7rem_7rem_0.25rem] items-center gap-3 px-2 pb-2 text-xs font-semibold text-muted-foreground">
      <span aria-hidden="true" />
      <span>{t("receiptTitle")}</span>
      <span>{t("receiptCategory")}</span>
      <span className="text-end">{t("amount")}</span>
      <span>{t("receiptDate")}</span>
      <span>{t("uploadedBy")}</span>
      <span className="sr-only">{locale === "fa" ? "مشاهده" : "View"}</span>
    </div>
  );
}
