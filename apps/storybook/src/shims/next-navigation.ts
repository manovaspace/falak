import { useSyncExternalStore } from "react";

export type StorybookRouterState = {
  pathname: string;
  search: string;
  params: Record<string, string | string[]>;
};

let routerState: StorybookRouterState = {
  pathname: "/",
  search: "",
  params: {},
};

const listeners = new Set<() => void>();
const historyStack: Array<{ pathname: string; search: string }> = [];

function emit() {
  for (const listener of listeners) listener();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

function getSnapshot(): StorybookRouterState {
  return routerState;
}

export function resetStorybookRouter(next?: Partial<StorybookRouterState>) {
  historyStack.length = 0;
  const rawPath = next?.pathname ?? "/";
  const [pathname, inlineSearch = ""] = rawPath.split("?");
  const search =
    next?.search !== undefined ? next.search.replace(/^\?/, "") : inlineSearch;
  routerState = {
    pathname: pathname || "/",
    search,
    params: next?.params ?? {},
  };
  emit();
}

export function navigateTo(
  href: string,
  options?: { replace?: boolean },
): void {
  const parsed = new URL(href, "http://falak.storybook.local");
  if (!options?.replace) {
    historyStack.push({
      pathname: routerState.pathname,
      search: routerState.search,
    });
  }
  routerState = {
    ...routerState,
    pathname: parsed.pathname || "/",
    search: parsed.search.replace(/^\?/, ""),
  };
  emit();
}

export function usePathname(): string {
  return useSyncExternalStore(subscribe, getSnapshot, getSnapshot).pathname;
}

export function useSearchParams(): URLSearchParams {
  const search = useSyncExternalStore(
    subscribe,
    getSnapshot,
    getSnapshot,
  ).search;
  return new URLSearchParams(search);
}

export function useParams<
  T extends Record<string, string | string[]> = Record<string, string>,
>(): T {
  return useSyncExternalStore(subscribe, getSnapshot, getSnapshot).params as T;
}

const routerObject = {
  push: (href: string) => navigateTo(href, { replace: false }),
  replace: (href: string) => navigateTo(href, { replace: true }),
  back: () => {
    const previous = historyStack.pop();
    if (!previous) return;
    routerState = {
      ...routerState,
      pathname: previous.pathname,
      search: previous.search,
    };
    emit();
  },
  forward: () => {},
  refresh: () => emit(),
  prefetch: async () => {},
};

export function useRouter() {
  return routerObject;
}

export function redirect(url: string): never {
  navigateTo(url, { replace: true });
  throw new Error(`NEXT_REDIRECT:${url}`);
}

export function notFound(): never {
  throw new Error("NEXT_NOT_FOUND");
}
