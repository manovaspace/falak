import assert from "node:assert/strict";
import { afterEach, beforeEach, describe, it } from "node:test";
import { messages } from "../lib/i18n";
import { ShellTitleProvider, useShellTitle } from "../lib/shell-title";
import type { Store, User } from "../lib/store";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithRouter,
  resetTestSession,
  screen,
  seedTestSession,
  within,
} from "../test/render";
import AppShell, { type AppShellProps } from "./AppShell";

const TEST_USER: User = {
  id: "u-1",
  name: { fa: "علی رضایی", en: "Ali Rezaei" },
  phone: "+989120000000",
  role: "admin",
  active: true,
};

const TEST_STORE: Store = {
  balancesVisible: false,
  canManageCatalog: true,
  users: [TEST_USER],
  reasons: [],
};

const TEST_BRANDING = {
  display_name: "فرایتو",
  primary: null,
  primary_foreground: null,
  accent: null,
  has_logo: false,
  has_icon: false,
  logo_url: null,
  icon_url: null,
};

function ClaimedTitlePage({ claim }: { claim: string }) {
  useShellTitle(claim);
  return <div>page-body</div>;
}

function firstOf(elements: HTMLElement[]): HTMLElement {
  const el = elements[0];
  assert.ok(el);
  return el;
}

function renderAppShell(
  props: Partial<AppShellProps> = {},
  options: Parameters<typeof renderWithRouter>[1] = {},
) {
  const queryClient = options.queryClient ?? makeTestQueryClient();
  return renderWithRouter(
    <AppShell user={TEST_USER} store={TEST_STORE} {...props}>
      {props.children ?? <div>shell-child</div>}
    </AppShell>,
    { ...options, queryClient },
  );
}

describe("AppShell rendered behaviour", () => {
  beforeEach(() => {
    seedTestSession([
      "inventory.balance.read",
      "inventory.catalog.manage",
      "movements.read.own",
    ]);
  });

  afterEach(() => {
    cleanup();
    resetTestSession();
  });

  it("exports AppShell and renders children inside main", () => {
    assert.equal(typeof AppShell, "function");
    renderAppShell({
      children: <div data-testid="content">Hello Falak</div>,
    });
    const main = screen.getByRole("main");
    assert.ok(within(main).getByTestId("content"));
  });

  it("renders the in-flow notice slot inside main before SubscriptionNotice", () => {
    seedTestSession(["inventory.items.read"], {
      plan: {
        key: "growth",
        nameFa: "رشد",
        nameEn: "Growth",
        state: "suspended",
      },
    });

    renderAppShell({
      notice: <div data-testid="custom-notice">Custom Notice</div>,
    });

    const main = screen.getByRole("main");
    const customNotice = within(main).getByTestId("custom-notice");
    const subscriptionNotice = within(main).getByRole("status");
    assert.ok(
      subscriptionNotice.textContent?.includes(
        messages.fa.subscriptionReadOnlyTitle,
      ),
    );
    const relation = customNotice.compareDocumentPosition(subscriptionNotice);
    assert.ok(
      (relation & Node.DOCUMENT_POSITION_FOLLOWING) !== 0,
      "notice must render before SubscriptionNotice inside main",
    );
  });

  it("opens ModuleLauncher from desktop apps button and AppDrawer from mobile menu button", () => {
    renderAppShell({}, { pathname: "/inventory/items" });

    const appsBtn = screen.getByRole("button", {
      name: messages.fa.allModules,
    });
    fireEvent.click(appsBtn);
    const launcher = screen.getByRole("dialog", {
      name: messages.fa.allModules,
    });
    assert.ok(launcher);

    fireEvent.click(
      within(launcher).getByRole("button", { name: messages.fa.close }),
    );
    assert.equal(
      screen.queryByRole("dialog", { name: messages.fa.allModules }),
      null,
    );

    const menuBtn = screen.getByRole("button", { name: messages.fa.menu });
    fireEvent.click(menuBtn);
    const drawer = screen.getByRole("dialog");
    const switchBtn = within(drawer).getByRole("button", {
      name: new RegExp(messages.fa.switchModule),
    });
    fireEvent.click(switchBtn);

    assert.ok(
      screen.getByRole("dialog", { name: messages.fa.allModules }),
      "switching module from AppDrawer opens ModuleLauncher",
    );
  });

  it("renders ShellHeader with tenant display name and falls back to product name", () => {
    seedTestSession(["inventory.items.read"], { branding: TEST_BRANDING });
    renderAppShell();
    const banner = firstOf(screen.getAllByRole("banner"));
    assert.ok(within(banner).getByText("فرایتو"));
    cleanup();
    seedTestSession(["inventory.items.read"], { branding: null });
    renderAppShell();
    const fallbackBanner = firstOf(screen.getAllByRole("banner"));
    assert.ok(within(fallbackBanner).getByText(messages.fa.appName));
  });

  it("resolves page titles in order: explicit title > shell-title claim > manifest label", () => {
    renderWithRouter(
      <ShellTitleProvider>
        <AppShell user={TEST_USER} store={TEST_STORE}>
          <ClaimedTitlePage claim="عنوان صفحه سفارشی" />
        </AppShell>
      </ShellTitleProvider>,
      { pathname: "/inventory/items", queryClient: makeTestQueryClient() },
    );
    const claimedBanner = firstOf(screen.getAllByRole("banner"));
    assert.ok(
      within(claimedBanner).getByRole("heading", { name: "عنوان صفحه سفارشی" }),
    );
    cleanup();
    renderWithRouter(
      <ShellTitleProvider>
        <AppShell user={TEST_USER} store={TEST_STORE} title="عنوان صریح">
          <ClaimedTitlePage claim="عنوان صفحه سفارشی" />
        </AppShell>
      </ShellTitleProvider>,
      { pathname: "/inventory/items", queryClient: makeTestQueryClient() },
    );
    const explicitBanner = firstOf(screen.getAllByRole("banner"));
    assert.ok(
      within(explicitBanner).getByRole("heading", { name: "عنوان صریح" }),
    );
    cleanup();
    renderAppShell({}, { pathname: "/inventory/items" });
    const manifestBanner = firstOf(screen.getAllByRole("banner"));
    assert.ok(
      within(manifestBanner).getByRole("heading", { name: messages.fa.items }),
    );
  });

  it("shows tenant title on workspace root and compact wrapping page title on sub-routes in phone top bar", () => {
    seedTestSession(["inventory.items.read"], { branding: TEST_BRANDING });
    renderAppShell({}, { pathname: "/" });
    const rootTopBar = screen
      .getByRole("button", { name: messages.fa.menu })
      .closest("header");
    assert.ok(rootTopBar);
    assert.ok(within(rootTopBar).getByText("فرایتو"));

    cleanup();

    renderAppShell({}, { pathname: "/inventory/items" });
    const subTopBar = screen
      .getByRole("button", { name: messages.fa.menu })
      .closest("header");
    assert.ok(subTopBar);
    const titleSpan = within(subTopBar).getByText(messages.fa.items);
    assert.equal(titleSpan.classList.contains("truncate"), false);
    assert.ok(titleSpan.classList.contains("text-sm"));
    assert.ok(titleSpan.classList.contains("leading-tight"));
    assert.ok(titleSpan.classList.contains("px-11"));
    assert.equal(within(subTopBar).queryByText("فرایتو"), null);
  });

  it("renders a zero-height offline status region that shows localized banner when offline", () => {
    const descriptor = Object.getOwnPropertyDescriptor(
      Navigator.prototype,
      "onLine",
    );
    let isOnline = true;
    Object.defineProperty(Navigator.prototype, "onLine", {
      configurable: true,
      get: () => isOnline,
    });

    try {
      renderAppShell();
      const status = screen.getByRole("status");
      assert.equal(status.textContent, "");

      isOnline = false;
      fireEvent(window, new Event("offline"));
      assert.ok(status.textContent?.includes(messages.fa.offlineBanner));

      isOnline = true;
      fireEvent(window, new Event("online"));
      assert.equal(status.textContent, "");
    } finally {
      if (descriptor)
        Object.defineProperty(Navigator.prototype, "onLine", descriptor);
    }
  });

  it("switches top bars at lg and keeps header icon targets at least 44px", () => {
    renderAppShell({
      store: { ...TEST_STORE, balancesVisible: true },
    });

    const banner = firstOf(screen.getAllByRole("banner"));
    const desktopWrapper = banner.parentElement;
    assert.ok(desktopWrapper?.classList.contains("hidden"));
    assert.ok(desktopWrapper?.classList.contains("lg:block"));

    const menuBtn = screen.getByRole("button", { name: messages.fa.menu });
    const mobileHeader = menuBtn.closest("header");
    assert.ok(mobileHeader?.classList.contains("lg:hidden"));

    const buttons = [
      screen.getByRole("button", { name: messages.fa.allModules }),
      screen.getByRole("button", { name: messages.fa.me }),
      menuBtn,
      ...screen.getAllByRole("button", {
        name: messages.fa.notificationBellLabel,
      }),
    ];
    for (const btn of buttons) {
      assert.equal(btn.getAttribute("data-size"), "icon-touch");
      assert.ok(btn.classList.contains("size-11"));
    }
  });

  it("renders breadcrumbs and ModuleNavbar only when the route module is enabled", () => {
    renderAppShell(
      { modules: new Set(["inventory"]) },
      { pathname: "/inventory/items/1" },
    );
    assert.ok(
      screen.getByRole("navigation", { name: messages.fa.breadcrumbNav }),
    );
    assert.ok(
      screen.getAllByRole("navigation", {
        name: messages.fa.orgModuleInventory,
      }).length > 0,
    );

    cleanup();

    renderAppShell(
      { modules: new Set(["finance"]) },
      { pathname: "/inventory/items/1" },
    );
    assert.equal(
      screen.queryByRole("navigation", { name: messages.fa.breadcrumbNav }),
      null,
    );
    assert.equal(
      screen.queryByRole("navigation", {
        name: messages.fa.orgModuleInventory,
      }),
      null,
    );
  });

  it("never requests /api/v1/modules on mount", () => {
    const originalFetch = globalThis.fetch;
    const requestedUrls: string[] = [];
    globalThis.fetch = ((input: RequestInfo | URL) => {
      requestedUrls.push(String(input));
      return Promise.resolve(new Response("{}", { status: 200 }));
    }) as typeof fetch;

    try {
      renderAppShell();
      assert.equal(
        requestedUrls.some((url) => url.includes("/api/v1/modules")),
        false,
      );
    } finally {
      globalThis.fetch = originalFetch;
    }
  });

  it("opens user popover, navigates to /me, and invokes optional onLogout", () => {
    const pushed: string[] = [];
    let loggedOut = false;

    renderAppShell(
      { onLogout: () => (loggedOut = true) },
      { router: { push: (href: string) => pushed.push(href) } },
    );

    fireEvent.click(screen.getByRole("button", { name: messages.fa.me }));
    assert.ok(screen.getByText(TEST_USER.name.fa));
    assert.ok(screen.getByText(messages.fa.admin));

    const profileBtn = screen
      .getAllByRole("button", { name: messages.fa.me })
      .find((el) => el.textContent?.includes(messages.fa.me));
    assert.ok(profileBtn);
    fireEvent.click(profileBtn);
    assert.deepEqual(pushed, ["/me"]);

    fireEvent.click(screen.getByRole("button", { name: messages.fa.logout }));
    assert.equal(loggedOut, true);

    cleanup();

    renderAppShell({ onLogout: undefined });
    fireEvent.click(screen.getByRole("button", { name: messages.fa.me }));
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.logout }),
      null,
    );
  });

  it("shows the bell to every signed-in member and opens the notifications sheet", async () => {
    seedTestSession(["movements.read.own"]);
    renderAppShell({ store: { ...TEST_STORE, balancesVisible: false } });

    const bells = screen.getAllByRole("button", {
      name: messages.fa.notificationBellLabel,
    });
    assert.equal(bells.length, 2);

    fireEvent.click(firstOf(bells));
    assert.ok(
      await screen.findByRole("dialog", {
        name: messages.fa.notificationTitle,
      }),
      "clicking bell opens the notifications sheet",
    );
  });

  it("shows a Home link next to the menu bar off the root route and hides it on /", () => {
    renderAppShell({}, { pathname: "/" });
    assert.equal(
      screen.queryAllByRole("link", { name: messages.fa.home }).length,
      0,
    );

    cleanup();

    renderAppShell({}, { pathname: "/finance/transactions" });
    const homeLinks = screen.getAllByRole("link", { name: messages.fa.home });
    assert.equal(homeLinks.length, 2);
    for (const link of homeLinks) {
      assert.equal(link.getAttribute("href"), "/");
    }
  });
});
