import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useCallback } from "react";
import { opsApi } from "../../../shared/api";
import { signInMethodKeys } from "./keys";

/** The signed-in account's sign-in methods, and a refresh after a change. */
export function useSignInMethods() {
  const queryClient = useQueryClient();
  const query = useQuery({
    queryKey: signInMethodKeys.all,
    queryFn: () => opsApi.getSignInMethods(),
  });
  const refresh = useCallback(
    () => queryClient.invalidateQueries({ queryKey: signInMethodKeys.all }),
    [queryClient],
  );
  return { query, refresh };
}
