// Development-only shortcuts on the login page. They sign in through Orbit Auth
// like any other account, so the accounts must exist there: seed them with
// DEMO_MODE=true and AUTH_DEMO_USERS in the dev Orbit Auth. They are unavailable
// in production builds because `next start` sets NODE_ENV to production.

export type DevQuickLoginRole = "developer" | "admin" | "supervisor" | "staff";

export type DevQuickLoginAccount = {
  role: DevQuickLoginRole;
  mobile: string;
};

export const DEV_QUICK_LOGIN_PASSWORD = "1111";

export const DEV_QUICK_LOGIN_ACCOUNTS: readonly DevQuickLoginAccount[] = [
  { role: "developer", mobile: "09120000000" },
  { role: "admin", mobile: "09120000001" },
  { role: "supervisor", mobile: "09120000003" },
  { role: "staff", mobile: "09120000002" },
];

export function isDevQuickLoginEnabled(): boolean {
  return process.env.NODE_ENV === "development";
}
