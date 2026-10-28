"use client";

import { Button } from "@manovaspace/ui";
import { type FormEvent, useState } from "react";
import { type Locale, useI18n } from "../lib/i18n";
import type { Message, User } from "../lib/store";
import Icon from "./Icon";
import { Badge, EmptyState, TextField } from "./ui";

function localized(entity: { name: Record<Locale, string> }, locale: Locale) {
  return entity.name[locale];
}

function formatNumber(value: number, locale: Locale) {
  return new Intl.NumberFormat(locale === "fa" ? "fa-IR" : "en-US", {
    maximumFractionDigits: 2,
  }).format(value);
}

function formatDate(date: string, locale: Locale) {
  return new Intl.DateTimeFormat(locale === "fa" ? "fa-IR" : "en-US", {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(date));
}

export type ProfilePageProps = {
  user: User;
  /** The account's own name as saved; empty until it is set. */
  displayName: string;
  messages: Message[];
  onReadMessage: (messageId: string) => void;
  onSaveName: (name: string) => Promise<void>;
  onBack?: () => void;
  onLogout: () => void;
};

export default function ProfilePage({
  user,
  displayName,
  messages,
  onReadMessage,
  onSaveName,
  onBack: _onBack,
  onLogout,
}: ProfilePageProps) {
  const { locale, t, localizeDigits } = useI18n();
  const [openMessageId, setOpenMessageId] = useState<string | null>(null);
  const [editingName, setEditingName] = useState(false);
  const [nameDraft, setNameDraft] = useState("");
  const [nameError, setNameError] = useState<string | null>(null);
  const [savingName, setSavingName] = useState(false);
  const nameSet = displayName.trim() !== "";
  const sortedMessages = [...messages].sort((a, b) =>
    b.createdAt.localeCompare(a.createdAt),
  );
  const unreadCount = messages.filter((message) => !message.read).length;

  const toggleMessage = (message: Message) => {
    setOpenMessageId(openMessageId === message.id ? null : message.id);
    if (!message.read) onReadMessage(message.id);
  };

  const startEditingName = () => {
    setNameDraft(displayName);
    setNameError(null);
    setEditingName(true);
  };

  const saveName = async (event: FormEvent) => {
    event.preventDefault();
    const name = nameDraft.trim();
    if (!name) {
      setNameError(t("profileNameRequired"));
      return;
    }
    setSavingName(true);
    try {
      await onSaveName(name);
      setEditingName(false);
    } catch {
      setNameError(t("profileNameSaveFailed"));
    } finally {
      setSavingName(false);
    }
  };

  return (
    <div className="page">
      <section className="profile-card">
        <span className="avatar profile-card__avatar">
          {localized(user, locale).slice(0, 1)}
        </span>
        <dl className="profile-card__facts">
          <div>
            <dt>{t("name")}</dt>
            <dd>
              {editingName ? (
                <form onSubmit={saveName} className="grid gap-2">
                  <TextField
                    label={t("name")}
                    value={nameDraft}
                    autoComplete="name"
                    maxLength={120}
                    placeholder={t("profileNamePlaceholder")}
                    error={nameError ?? undefined}
                    onChange={(event) => {
                      setNameDraft(event.target.value);
                      setNameError(null);
                    }}
                  />
                  <div className="flex gap-2">
                    <Button
                      type="submit"
                      disabled={savingName}
                      aria-busy={savingName || undefined}
                    >
                      {t("save")}
                    </Button>
                    <Button
                      type="button"
                      variant="secondary"
                      onClick={() => setEditingName(false)}
                    >
                      {t("cancel")}
                    </Button>
                  </div>
                </form>
              ) : (
                <span className="flex flex-wrap items-center gap-2">
                  <span
                    className={nameSet ? undefined : "text-muted-foreground"}
                  >
                    {nameSet
                      ? localized(user, locale)
                      : t("profileNameMissing")}
                  </span>
                  <Button
                    type="button"
                    variant="secondary"
                    className="h-8 px-3 text-xs"
                    onClick={startEditingName}
                  >
                    {t("edit")}
                  </Button>
                </span>
              )}
              {!editingName && (
                <small className="mt-1 block text-xs text-muted-foreground">
                  {t("profileNameHint")}
                </small>
              )}
            </dd>
          </div>
          <div>
            <dt>{t("phone")}</dt>
            <dd dir="ltr">{localizeDigits(user.phone)}</dd>
          </div>
          <div>
            <dt>{t("role")}</dt>
            <dd>{t(user.role)}</dd>
          </div>
          <div>
            <dt>{t("status")}</dt>
            <dd>
              <Badge tone={user.active ? "success" : "neutral"}>
                {user.active ? t("active") : "—"}
              </Badge>
            </dd>
          </div>
        </dl>
      </section>
      <section className="section-block" aria-labelledby="messages-heading">
        <div className="section-heading">
          <h2 id="messages-heading">{t("messages")}</h2>
          {unreadCount > 0 && (
            <span
              className="unread-badge"
              aria-label={`${formatNumber(unreadCount, locale)} ${t("unreadMessages")}`}
            >
              {formatNumber(unreadCount, locale)}
            </span>
          )}
        </div>
        <div className="activity-list">
          {sortedMessages.length ? (
            sortedMessages.map((message) => (
              <article className="message-item" key={message.id}>
                <button
                  type="button"
                  className="activity-row"
                  aria-expanded={openMessageId === message.id}
                  onClick={() => toggleMessage(message)}
                >
                  <span className="activity-row__icon action-card--blue">
                    <Icon name="message" />
                  </span>
                  <span className="activity-row__copy">
                    <strong>{message.title[locale]}</strong>
                    <small>{formatDate(message.createdAt, locale)}</small>
                  </span>
                  {!message.read && (
                    <span
                      className="unread-dot"
                      role="img"
                      aria-label={t("newMessage")}
                    />
                  )}
                  <Icon
                    name="chevron"
                    className={
                      openMessageId === message.id
                        ? "activity-row__arrow is-open"
                        : "activity-row__arrow"
                    }
                  />
                </button>
                {openMessageId === message.id && (
                  <p className="message-item__body">{message.body[locale]}</p>
                )}
              </article>
            ))
          ) : (
            <EmptyState title={t("noMessages")} />
          )}
        </div>
      </section>
      <Button variant="secondary" className="button--wide" onClick={onLogout}>
        {t("logout")}
      </Button>
    </div>
  );
}

export { ProfilePage };
