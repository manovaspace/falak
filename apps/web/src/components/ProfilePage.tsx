"use client";

import { useState } from "react";
import { type Locale, useI18n } from "../lib/i18n";
import type { Message, User } from "../lib/store";
import Icon from "./Icon";
import { Badge, Button, EmptyState, IconButton, PageTitle } from "./ui";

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
  messages: Message[];
  onReadMessage: (messageId: string) => void;
  onBack: () => void;
  onLogout: () => void;
};

export default function ProfilePage({
  user,
  messages,
  onReadMessage,
  onBack,
  onLogout,
}: ProfilePageProps) {
  const { locale, t, localizeDigits } = useI18n();
  const [openMessageId, setOpenMessageId] = useState<string | null>(null);
  const sortedMessages = [...messages].sort((a, b) =>
    b.createdAt.localeCompare(a.createdAt),
  );
  const unreadCount = messages.filter((message) => !message.read).length;

  const toggleMessage = (message: Message) => {
    setOpenMessageId(openMessageId === message.id ? null : message.id);
    if (!message.read) onReadMessage(message.id);
  };

  return (
    <div className="page">
      <PageTitle
        title={t("profile")}
        leading={
          <IconButton
            className="page-back"
            icon="back"
            label={t("back")}
            onClick={onBack}
          />
        }
      />
      <section className="profile-card">
        <span className="avatar profile-card__avatar">
          {localized(user, locale).slice(0, 1)}
        </span>
        <dl className="profile-card__facts">
          <div>
            <dt>{t("name")}</dt>
            <dd>{localized(user, locale)}</dd>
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
            <EmptyState icon="message" title={t("noMessages")} />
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
