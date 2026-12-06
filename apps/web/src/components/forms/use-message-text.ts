"use client";

import { type MessageKey, messages, useI18n } from "../../lib/i18n";

function isMessageKey(value: string): value is MessageKey {
  return Object.hasOwn(messages.en, value);
}

/** Localized text for a form message. A MessageKey goes through t; other text is shown as it is. */
export function useMessageText() {
  const { t } = useI18n();
  return (message: string) => (isMessageKey(message) ? t(message) : message);
}
