import { queryRoots } from "../../../shared/query-keys";

export const signInMethodKeys = {
  /** The signed-in account's sign-in methods. */
  all: [...queryRoots.auth, "sign-in-methods"] as const,
};
