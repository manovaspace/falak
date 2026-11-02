"use client";

import { Button } from "@manovaspace/ui";
import { useState } from "react";
import { useLedgerPage } from "../lib/data/ledger";
import { formatPhone } from "../lib/format";
import { type Locale, useI18n } from "../lib/i18n";
import type { Store, User } from "../lib/store";
import { ActivityRow } from "./ActivityPage";
import Icon from "./Icon";
import { InlineLoadError } from "./InlineLoadError";
import { ClocheEmptyState, IconButton, ToneBadge } from "./ui";

const RECENT_CHANGES_LIMIT = 5;

function localized(entity: { name: Record<Locale, string> }, locale: Locale) {
  return entity.name[locale];
}

export type UserDetailPanelProps = {
  store: Store;
  target: User;
  onBack: () => void;
  onOpenTransaction: (id: string) => void;
  onOpenSettings: () => void;
};

/** Read-only operator profile. Roles are assigned from Settings, where the API is authoritative. */
export function UserDetailPanel({
  store,
  target,
  onBack,
  onOpenTransaction,
  onOpenSettings,
}: UserDetailPanelProps) {
  const { locale, t } = useI18n();

  const {
    transactions: recentTransactions,
    isError: recentError,
    retry: retryRecent,
  } = useLedgerPage({ operator_id: target.id }, RECENT_CHANGES_LIMIT);

  return (
    <div className="user-detail">
      <div className="user-detail__header">
        <IconButton
          icon="back"
          label={t("back")}
          onClick={onBack}
          className="page-back"
        />
        <span>
          <strong>{localized(target, locale)}</strong>
          <small>
            {t(target.role)} · {formatPhone(target.phone, locale)}
          </small>
        </span>
      </div>
      <section className="user-detail-card">
        <div className="flex flex-col gap-1 w-full min-w-0">
          <span className="text-xs font-semibold text-foreground">
            {t("role")}
          </span>
          <ToneBadge>{t(target.role)}</ToneBadge>
        </div>
        <div className="flex flex-col gap-1 w-full min-w-0">
          <span className="text-xs font-semibold text-foreground">
            {t("phone")}
          </span>
          <span dir="ltr" className="text-sm text-foreground">
            {target.phone ? formatPhone(target.phone, locale) : "—"}
          </span>
        </div>
        <div className="flex flex-col gap-1 w-full min-w-0">
          <span className="text-xs font-semibold text-foreground">
            {t("status")}
          </span>
          <ToneBadge tone={target.active ? "success" : "neutral"}>
            {target.active ? t("active") : t("inactive")}
          </ToneBadge>
        </div>
        <p className="settings-note">{t("teamAccessInSettings")}</p>
        <Button
          variant="secondary"
          className="button--wide"
          onClick={onOpenSettings}
        >
          {t("openSettings")}
        </Button>
      </section>
      <section className="section-block" aria-labelledby="recent-changes">
        <div className="section-heading">
          <h2 id="recent-changes">{t("recentChanges")}</h2>
        </div>
        <div className="activity-list">
          {recentError ? (
            <InlineLoadError
              message={t("historyLoadFailed")}
              onRetry={retryRecent}
            />
          ) : recentTransactions.length ? (
            recentTransactions.map((transaction) => (
              <ActivityRow
                key={transaction.id}
                transaction={transaction}
                store={store}
                onOpen={() => onOpenTransaction(transaction.id)}
              />
            ))
          ) : (
            <ClocheEmptyState title={t("noUserChanges")} />
          )}
        </div>
      </section>
    </div>
  );
}

export type TeamPageProps = {
  store: Store;
  onOpenTransaction: (id: string) => void;
  onOpenSettings: () => void;
};

export default function TeamPage({
  store,
  onOpenTransaction,
  onOpenSettings,
}: TeamPageProps) {
  const { locale, t } = useI18n();
  const [selectedUserId, setSelectedUserId] = useState<string | null>(null);
  const selectedUser = store.users.find((entry) => entry.id === selectedUserId);

  return (
    <div className="page">
      {selectedUser ? (
        <UserDetailPanel
          key={selectedUser.id}
          store={store}
          target={selectedUser}
          onBack={() => setSelectedUserId(null)}
          onOpenTransaction={onOpenTransaction}
          onOpenSettings={onOpenSettings}
        />
      ) : (
        <>
          <p className="settings-note">{t("teamReadOnly")}</p>
          <div className="management-list">
            {store.users.map((entry) => (
              <button
                type="button"
                key={entry.id}
                className="management-row management-row--action"
                onClick={() => setSelectedUserId(entry.id)}
              >
                <span className="avatar">
                  {localized(entry, locale).slice(0, 1)}
                </span>
                <span>
                  <strong>{localized(entry, locale)}</strong>
                  <small dir="ltr">
                    {t(entry.role)} · {formatPhone(entry.phone, locale)}
                  </small>
                </span>
                <ToneBadge tone={entry.active ? "success" : "neutral"}>
                  {entry.active ? t("active") : "—"}
                </ToneBadge>
                <Icon name="chevron" />
              </button>
            ))}
          </div>
        </>
      )}
    </div>
  );
}

export { TeamPage };
