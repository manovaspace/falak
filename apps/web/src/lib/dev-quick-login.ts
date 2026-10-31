// Development-only shortcuts on the login page. They sign in through Orbit Auth
// like any other account, so the accounts must exist there: seed them with
// DEMO_MODE=true and AUTH_DEMO_USERS in the dev Orbit Auth. `next start` sets
// NODE_ENV to production, so a production build has them off unless
// NEXT_PUBLIC_DEV_QUICK_LOGIN=1 is set when that build runs. The hosted demo
// sets it so reviewers can switch personas without typing credentials.
//
// The flag is inlined at build time: setting it only for `next start` leaves the
// client bundle without the buttons and the server render with them.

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
  return (
    process.env.NODE_ENV === "development" ||
    process.env.NEXT_PUBLIC_DEV_QUICK_LOGIN === "1"
  );
}
