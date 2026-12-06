import type { MessageKey } from "./i18n";

export type LoginResult =
  | "ok"
  | "invalid"
  | "invalid-phone"
  | "invalid-identifier"
  | "no-org"
  | "unavailable";

export type Failure = Exclude<LoginResult, "ok">;

export function failureText(failure: Failure, t: (key: MessageKey) => string) {
  if (failure === "invalid-phone") return t("invalidPhone");
  if (failure === "invalid-identifier") return t("invalidIdentifier");
  if (failure === "no-org") return t("loginNoOrganization");
  if (failure === "unavailable") return t("loginUnavailable");
  return t("invalidLogin");
}
