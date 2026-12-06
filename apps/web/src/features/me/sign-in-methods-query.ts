import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useCallback } from "react";
import { opsApi } from "../../shared/api";
import { queryRoots } from "../../shared/query-keys";

/** The query key of the signed-in account's sign-in methods. */
export const SIGN_IN_METHODS_KEY = [
  ...queryRoots.auth,
  "sign-in-methods",
] as const;

/** The signed-in account's sign-in methods, and a refresh after a change. */
export function useSignInMethods() {
  const queryClient = useQueryClient();
  const query = useQuery({
    queryKey: SIGN_IN_METHODS_KEY,
    queryFn: () => opsApi.getSignInMethods(),
  });
  const refresh = useCallback(
    () => queryClient.invalidateQueries({ queryKey: SIGN_IN_METHODS_KEY }),
    [queryClient],
  );
  return { query, refresh };
}
