import { toLatinNumerals, toPersianNumerals } from "../../shared/numerals";
import type { Locale } from "../i18n";
import { messages } from "../i18n";

/** A stored +98 mobile reads as people type it (09…); any other contact is returned as it is. */
export function contactForDisplay(contact: string): string {
  return /^\+989\d{9}$/.test(contact) ? `0${contact.slice(3)}` : contact;
}

/** A contact as shown: a phone in the reader's digits, an email exactly as written. */
export function contactText(
  contact: string,
  localizeDigits: (value: string) => string,
): string {
  return contact.includes("@")
    ? contact
    : localizeDigits(contactForDisplay(contact));
}

/** The contact fields a member's name can fall back to. The members list carries a name only today. */
export type MemberIdentity = {
  display_name?: string | null;
  phone?: string | null;
  email?: string | null;
};

/**
 * What to call a member: the first non-empty of display name, phone (in the
 * locale's digits) and email; otherwise the localized unnamed-member label.
 * The subject id is never returned, so no member or audit actor is shown as an id.
 */
export function memberDisplayName(
  member: MemberIdentity,
  locale: Locale,
): string {
  const name = (member.display_name ?? "").trim().replace(/\s+/g, " ");
  if (name) return name;
  const phone = member.phone?.trim();
  if (phone) {
    const readable = contactForDisplay(phone);
    return locale === "fa"
      ? toPersianNumerals(readable)
      : toLatinNumerals(readable);
  }
  const email = member.email?.trim();
  if (email) return email;
  return messages[locale].memberUnnamed;
}
