"use client";

import {
  Button,
  Label,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useState } from "react";
import { useLedgerPage } from "../lib/data/ledger";
import { type Locale, useI18n } from "../lib/i18n";
import {
  type LocalStore,
  type Store,
  type User,
  updateUser,
} from "../lib/store";
import { ActivityRow } from "./ActivityPage";
import Icon from "./Icon";
import { InlineLoadError } from "./InlineLoadError";
import { Badge, EmptyState, IconButton, PhoneField } from "./ui";

const RECENT_CHANGES_LIMIT = 5;

function localized(entity: { name: Record<Locale, string> }, locale: Locale) {
  return entity.name[locale];
}

export type UserDetailPanelProps = {
  store: Store;
  target: User;
  currentUser: User;
  update: (updater: (store: LocalStore) => LocalStore) => void;
  onBack: () => void;
  onOpenTransaction: (id: string) => void;
};

export function UserDetailPanel({
  store,
  target,
  currentUser,
  update,
  onBack,
  onOpenTransaction,
}: UserDetailPanelProps) {
  const { locale, t, localizeDigits } = useI18n();
  const [role, setRole] = useState<User["role"]>(target.role);
  const [phone, setPhone] = useState(target.phone);
  const [error, setError] = useState("");

  const isSelf = target.id === currentUser.id;
  const isCurrentAdmin = currentUser.role === "admin";
  const isCurrentDeveloper = currentUser.role === "developer";

  const isAdminBlocked =
    isCurrentAdmin && (target.role === "admin" || target.role === "developer");

  const activeDevelopers = store.users.filter(
    (entry) => entry.role === "developer" && entry.active,
  );
  const isLastActiveDeveloper =
    target.role === "developer" &&
    target.active &&
    activeDevelopers.length <= 1;

  const roleSelectDisabled = isAdminBlocked || isLastActiveDeveloper;

  const availableRoles: User["role"][] = isCurrentDeveloper
    ? ["developer", "admin", "supervisor", "staff"]
    : target.role === "admin" || target.role === "developer"
      ? [target.role]
      : ["supervisor", "staff"];

  const phoneDisabled = isAdminBlocked;

  const toggleActiveDisabled =
    isAdminBlocked || isSelf || isLastActiveDeveloper;

  const phoneChanged = phone !== target.phone;
  const roleChanged = role !== target.role;
  const saveDisabled = isAdminBlocked || (!phoneChanged && !roleChanged);

  const lockNote = isAdminBlocked
    ? t("adminCannotEditAdmins")
    : isLastActiveDeveloper
      ? t("lastDeveloperLocked")
      : isSelf
        ? t("ownAccountLocked")
        : null;

  const {
    transactions: recentTransactions,
    isError: recentError,
    retry: retryRecent,
  } = useLedgerPage({ operator_id: target.id }, RECENT_CHANGES_LIMIT);

  const save = () => {
    if (isAdminBlocked) return;
    if (isLastActiveDeveloper && role !== "developer") {
      setError(t("lastDeveloperLocked"));
      return;
    }
    if (!/^09\d{9}$/.test(phone)) {
      setError(t("invalidPhone"));
      return;
    }
    if (
      store.users.some(
        (entry) => entry.id !== target.id && entry.phone === phone,
      )
    ) {
      setError(t("phoneTaken"));
      return;
    }
    update((current) => updateUser(current, target.id, { role, phone }));
  };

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
            {t(target.role)} · {localizeDigits(target.phone)}
          </small>
        </span>
      </div>
      <section className="user-detail-card">
        <div className="flex flex-col gap-1 w-full min-w-0">
          <Label className="text-xs font-semibold text-foreground">
            {t("role")}
          </Label>
          <Select
            value={role}
            onValueChange={(val: string) => setRole(val as User["role"])}
            disabled={roleSelectDisabled}
          >
            <SelectTrigger className="w-full h-10 text-sm rounded-lg border-border bg-card text-foreground">
              <SelectValue />
            </SelectTrigger>
            <SelectContent className="rounded-xl border border-border bg-card shadow-lg z-50">
              {availableRoles.map((r) => (
                <SelectItem key={r} value={r} className="text-sm">
                  {t(r)}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
        <PhoneField
          label={t("phone")}
          value={phone}
          error={error}
          disabled={phoneDisabled}
          onChange={(val) => {
            setPhone(val);
            setError("");
          }}
        />
        {lockNote && <p className="settings-note">{lockNote}</p>}
        <Button className="button--wide" disabled={saveDisabled} onClick={save}>
          {t("save")}
        </Button>
        <Button
          variant="secondary"
          className="button--wide"
          disabled={toggleActiveDisabled}
          onClick={() => {
            if (toggleActiveDisabled) return;
            update((current) =>
              updateUser(current, target.id, { active: !target.active }),
            );
          }}
        >
          {target.active ? t("deactivate") : t("activate")}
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
            <EmptyState title={t("noUserChanges")} />
          )}
        </div>
      </section>
    </div>
  );
}

export type TeamPageProps = {
  store: Store;
  update: (updater: (store: LocalStore) => LocalStore) => void;
  user: User;
  onOpenTransaction: (id: string) => void;
};

export default function TeamPage({
  store,
  update,
  user,
  onOpenTransaction,
}: TeamPageProps) {
  const { locale, t, localizeDigits } = useI18n();
  const [selectedUserId, setSelectedUserId] = useState<string | null>(null);
  const selectedUser = store.users.find((entry) => entry.id === selectedUserId);

  return (
    <div className="page">
      {selectedUser ? (
        <UserDetailPanel
          key={selectedUser.id}
          store={store}
          target={selectedUser}
          currentUser={user}
          update={update}
          onBack={() => setSelectedUserId(null)}
          onOpenTransaction={onOpenTransaction}
        />
      ) : (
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
                  {t(entry.role)} · {localizeDigits(entry.phone)}
                </small>
              </span>
              <Badge tone={entry.active ? "success" : "neutral"}>
                {entry.active ? t("active") : "—"}
              </Badge>
              <Icon name="chevron" />
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

export { TeamPage };
