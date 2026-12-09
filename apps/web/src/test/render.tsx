import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  cleanup as cleanupRendered,
  type RenderResult,
  render,
} from "@testing-library/react";
import {
  AppRouterContext,
  type AppRouterInstance,
} from "next/dist/shared/lib/app-router-context.shared-runtime";
import {
  PathnameContext,
  SearchParamsContext,
} from "next/dist/shared/lib/hooks-client-context.shared-runtime";
import type { ReactElement } from "react";
import type { CapabilityManifest, FieldState } from "../lib/capabilities";
import { I18nProvider, type Locale } from "../lib/i18n";
import {
  resetForTests,
  setState as setSessionState,
  setStarted,
} from "../lib/session/store";
import type { Session } from "../lib/session/types";
import { capabilitiesKey } from "../shared/capabilities";
import { KitLocaleBridge } from "../shared/kit-locale";
import { queryRoots } from "../shared/query-keys";

export { fireEvent, screen, within } from "@testing-library/react";

// The key I18nProvider and the kit locale provider both read on mount.
const LOCALE_STORAGE_KEY = "falak-locale";

export type RenderOptions = {
  locale?: Locale;
  queryClient?: QueryClient;
};

export type RouterRenderOptions = RenderOptions & {
  pathname?: string;
  router?: Partial<AppRouterInstance>;
};

export type NavigationRenderOptions = RouterRenderOptions & {
  searchParams?: string | URLSearchParams;
};

const NOOP_ROUTER = {
  back: () => {},
  forward: () => {},
  refresh: () => {},
  push: () => {},
  replace: () => {},
  prefetch: () => {},
} as unknown as AppRouterInstance;

/**
 * Renders a screen inside `renderWithProviders` plus Next.js App Router
 * pathname and router contexts so shell components using `usePathname` and
 * `useRouter` render without a Next server.
 */
export function renderWithRouter(
  ui: ReactElement,
  options: RouterRenderOptions = {},
): RenderResult {
  const router: AppRouterInstance = { ...NOOP_ROUTER, ...options.router };
  return renderWithProviders(
    <AppRouterContext.Provider value={router}>
      <PathnameContext.Provider value={options.pathname ?? "/"}>
        {ui}
      </PathnameContext.Provider>
    </AppRouterContext.Provider>,
    options,
  );
}

/**
 * Renders a screen inside `renderWithRouter` plus Next.js search-params
 * context so screens using `useSearchParams` render without a Next server.
 */
export function renderWithNavigation(
  ui: ReactElement,
  options: NavigationRenderOptions = {},
): RenderResult {
  const params =
    options.searchParams instanceof URLSearchParams
      ? options.searchParams
      : new URLSearchParams(options.searchParams ?? "");
  return renderWithRouter(
    <SearchParamsContext.Provider value={params}>
      {ui}
    </SearchParamsContext.Provider>,
    options,
  );
}

/**
 * Renders a screen inside the providers the app layout mounts: the query
 * client, the app locale and the kit locale bridge. Locale is seeded through
 * the storage key the app reads on mount, so the screen starts in that locale.
 */
export function renderWithProviders(
  ui: ReactElement,
  options: RenderOptions = {},
): RenderResult {
  localStorage.setItem(LOCALE_STORAGE_KEY, options.locale ?? "fa");
  const queryClient =
    options.queryClient ??
    new QueryClient({ defaultOptions: { queries: { retry: false } } });
  if (seededCapabilities) {
    queryClient.setQueryDefaults(queryRoots.capabilities, {
      staleTime: Number.POSITIVE_INFINITY,
    });
    queryClient.setQueryData(
      capabilitiesKey(seededCapabilities.orgId),
      seededCapabilities.manifest,
    );
  }

  return render(
    <QueryClientProvider client={queryClient}>
      <I18nProvider>
        <KitLocaleBridge>{ui}</KitLocaleBridge>
      </I18nProvider>
    </QueryClientProvider>,
  );
}

/**
 * Unmounts rendered screens and resets the per-test browser state (locale
 * storage and the document language). Use it as `afterEach(cleanup)`.
 */
export function cleanup(): void {
  cleanupRendered();
  localStorage.removeItem(LOCALE_STORAGE_KEY);
  document.documentElement.removeAttribute("lang");
  document.documentElement.removeAttribute("dir");
}

/** QueryClient with retries disabled and staleTime Infinity for pre-seeded render tests. */
export function makeTestQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: {
      queries: { retry: false, staleTime: Number.POSITIVE_INFINITY },
    },
  });
}

/** The manifest a seeded session stands for: every permission granted org-wide. */
let seededCapabilities: { orgId: string; manifest: CapabilityManifest } | null =
  null;

/**
 * Seeds an authenticated session with the given permissions without triggering
 * network refresh. The capability manifest the screens read is seeded with the
 * same permissions, so `useCan()` answers from the same list.
 */
export function seedTestSession(
  permissions: string[] = [],
  overrides: Partial<Session> = {},
  fields: Record<string, FieldState> = {},
): void {
  setStarted(true);
  const session: Session = {
    subject: "user-1",
    displayName: "Test User",
    roles: ["admin"],
    permissions,
    modules: ["inventory", "finance", "people"],
    org: { id: "org-1", name: "Test Org" },
    orgs: [{ id: "org-1", name: "Test Org" }],
    orgsLoaded: true,
    ...overrides,
  };
  setSessionState({ status: "authenticated", session });
  seededCapabilities = {
    orgId: session.org?.id ?? "org-1",
    manifest: {
      org_id: session.org?.id ?? "org-1",
      version: "test",
      modules: [...session.modules],
      permissions: Object.fromEntries(
        permissions.map((permission) => [permission, { scope: "org" }]),
      ),
      fields,
    },
  };
}

/** Resets auth session store state after tests that called `seedTestSession`. */
export function resetTestSession(): void {
  resetForTests();
  seededCapabilities = null;
}
