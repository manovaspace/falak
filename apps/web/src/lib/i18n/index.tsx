import {
  type Locale,
  I18nProvider as SharedI18nProvider,
  useI18n as useSharedI18n,
  useOptionalI18n as useSharedOptionalI18n,
} from "@falak/web-shared/i18n";
import type { ReactNode } from "react";
import { toPersianNumerals } from "../../shared/numerals";
import { type MessageKey, messages } from "./messages";

export type { Locale, MessageKey };
export { messages };

function localizeWebDigits(value: string | number, locale: Locale) {
  return locale === "fa" ? toPersianNumerals(String(value)) : String(value);
}

export function I18nProvider({ children }: { children: ReactNode }) {
  return (
    <SharedI18nProvider
      messages={messages}
      storageKey="falak-locale"
      localizeDigits={localizeWebDigits}
    >
      {children}
    </SharedI18nProvider>
  );
}

export function useI18n() {
  return useSharedI18n<MessageKey>();
}

export function useOptionalI18n() {
  return useSharedOptionalI18n<MessageKey>();
}
