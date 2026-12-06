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
import { PathnameContext } from "next/dist/shared/lib/hooks-client-context.shared-runtime";
import type { ReactElement } from "react";
import { I18nProvider, type Locale } from "../lib/i18n";
import { KitLocaleBridge } from "../shared/kit-locale";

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
