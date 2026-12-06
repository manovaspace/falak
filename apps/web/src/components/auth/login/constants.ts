import type { MessageKey } from "../../../lib/i18n";

export const METHOD_BUTTON =
  "h-12 w-full justify-start gap-3 border-border bg-card px-4 text-start text-base font-medium";

export const DEMO_BUTTON =
  "min-h-11 grow basis-36 justify-center border-border bg-card px-3 text-sm font-medium";

export const DEMO_ROLE_KEYS = new Map<string, MessageKey>([
  ["owner", "demoRoleOwner"],
  ["admin", "demoRoleAdmin"],
  ["supervisor", "demoRoleSupervisor"],
  ["staff", "demoRoleStaff"],
]);

export const ERROR_ID = "login-error";
export const IDENTIFIER_ID = "login-identifier";
export const PASSWORD_ID = "login-password";
