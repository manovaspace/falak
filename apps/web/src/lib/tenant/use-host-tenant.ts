"use client";

import { useEffect, useState } from "react";
import {
  currentHostSlug,
  type HostTenant,
  resolveHostTenant,
} from "./host-tenant";

export type HostTenantState = {
  /** The tenant of the current host; null on a host that names no tenant. */
  tenant: HostTenant | null;
  /** True once the lookup answered, or at once on a host that names no tenant. */
  ready: boolean;
};

/**
 * The tenant of the host the page is on, for pages that render before any
 * session exists (sign-in). On a non-tenant host it is ready immediately with
 * no tenant, so the page keeps the platform brand.
 */
export function useHostTenant(): HostTenantState {
  const [state, setState] = useState<HostTenantState>({
    tenant: null,
    ready: false,
  });

  useEffect(() => {
    let cancelled = false;
    if (!currentHostSlug()) {
      setState({ tenant: null, ready: true });
      return;
    }
    void resolveHostTenant().then((tenant) => {
      if (!cancelled) setState({ tenant, ready: true });
    });
    return () => {
      cancelled = true;
    };
  }, []);

  return state;
}
