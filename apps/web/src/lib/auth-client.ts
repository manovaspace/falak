// Public entry point for the browser session. The implementation lives in
// lib/session/: the module state is in store.ts, and every name below keeps
// the path and signature importers already use.
export { BOOT_TIMEOUT_MS, REQUEST_TIMEOUT_MS } from "./session/http";
export { loadOrgs, switchOrg } from "./session/orgs";
export { parseSessionBranding } from "./session/parse";
export { refresh, retry, start } from "./session/refresh";
export { authenticatedRequest } from "./session/request";
export {
  acceptInviteAs,
  demoSignIn,
  type InviteSignInResult,
  signIn,
  signOut,
  updateDisplayName,
} from "./session/sign-in";
export {
  getState,
  resetForTests,
  setSessionBranding,
  subscribe,
} from "./session/store";
export {
  AuthError,
  type AuthState,
  type HostMismatch,
  type Session,
  type SessionRole,
  type UnavailableReason,
} from "./session/types";
