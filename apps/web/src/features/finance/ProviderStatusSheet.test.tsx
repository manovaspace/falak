import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import { messages } from "../../lib/i18n";
import { opsApi } from "../../shared/api";
import { queryRoots } from "../../shared/query-keys";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  resetTestSession,
  screen,
  seedTestSession,
  within,
} from "../../test/render";
import { partyDirectoryKeys, providerKeys } from "./api/keys";
import type { Provider } from "./model/providers";
import { ProviderDetailSheet } from "./ProviderDetailSheet";
import { ProviderStatusSheet } from "./ProviderStatusSheet";

const SAMPLE_PROVIDER: Provider = {
  id: "prov-1",
  name: "لبنیات سحر",
  phone: "09123456789",
  description: "تامین شیر و ماست",
  isActive: true,
};

const origGetProvider = opsApi.getProvider;
const origUpdateProvider = opsApi.updateProvider;
const origListPartyBalances = opsApi.listPartyBalances;

afterEach(() => {
  cleanup();
  resetTestSession();
  opsApi.getProvider = origGetProvider;
  opsApi.updateProvider = origUpdateProvider;
  opsApi.listPartyBalances = origListPartyBalances;
});

describe("ProviderStatusSheet & ProviderDetailSheet status field (#1438)", () => {
  it("renders static status fact without button or chevron when read-only", () => {
    seedTestSession(["finance.entries.read"]);
    opsApi.getProvider = () => new Promise(() => {});
    opsApi.listPartyBalances = async () => ({ as_of: "2026-12-20", items: [] });

    renderWithProviders(
      <ProviderDetailSheet
        providerId="prov-1"
        row={SAMPLE_PROVIDER}
        canWrite={false}
        onClose={() => {}}
        onMissing={() => {}}
      />,
      { queryClient: makeTestQueryClient() },
    );

    const dialog = screen.getByRole("dialog");
    assert.equal(
      within(dialog).queryByRole("button", {
        name: new RegExp(messages.fa.status),
      }),
      null,
    );
    assert.ok(within(dialog).getByText(messages.fa.status));
    assert.ok(within(dialog).getByText(messages.fa.active));
    assert.equal(
      within(dialog).queryByRole("button", {
        name: messages.fa.deactivateProvider,
      }),
      null,
    );
  });

  it("renders interactive status card button with min-h-11 wrapper and no chevron when writable", () => {
    seedTestSession(["finance.entries.write"]);
    opsApi.getProvider = () => new Promise(() => {});
    opsApi.listPartyBalances = async () => ({ as_of: "2026-12-20", items: [] });

    renderWithProviders(
      <ProviderDetailSheet
        providerId="prov-1"
        row={SAMPLE_PROVIDER}
        canWrite={true}
        onClose={() => {}}
        onMissing={() => {}}
      />,
      { queryClient: makeTestQueryClient() },
    );

    const dialog = screen.getByRole("dialog");
    const statusBtn = within(dialog).getByRole("button", {
      name: new RegExp(messages.fa.status),
    });
    assert.ok(statusBtn.parentElement?.className.includes("min-h-11"));
    assert.equal(statusBtn.querySelector("svg"), null);
    assert.equal(
      within(dialog).queryByRole("button", {
        name: messages.fa.deactivateProvider,
      }),
      null,
    );
  });

  it("disables commit until selection changes, shows warning and open-balance hint on deactivate, and cancels without mutating", () => {
    let submitted: boolean | undefined;
    let closed = false;

    renderWithProviders(
      <ProviderStatusSheet
        open={true}
        provider={SAMPLE_PROVIDER}
        pending={false}
        unpaidCount={2}
        remainingToman={150000}
        onClose={() => {
          closed = true;
        }}
        onSubmit={async (isActive) => {
          submitted = isActive;
        }}
      />,
    );

    const sheet = screen.getByRole("dialog", {
      name: messages.fa.providerStatusTitle,
    });
    const commitBtn = within(sheet).getByRole("button", {
      name: messages.fa.activateProvider,
    }) as HTMLButtonElement;
    assert.equal(commitBtn.disabled, true);

    fireEvent.click(
      within(sheet).getByRole("radio", {
        name: new RegExp(messages.fa.inactive),
      }),
    );

    assert.ok(within(sheet).getByText(messages.fa.deactivateProviderBody));
    assert.ok(within(sheet).getByText(/۲/));
    assert.ok(within(sheet).getByText(/۱۵۰[٬,]۰۰۰/));

    const deactivateBtn = within(sheet).getByRole("button", {
      name: messages.fa.deactivateProvider,
    }) as HTMLButtonElement;
    assert.equal(deactivateBtn.disabled, false);

    fireEvent.click(
      within(sheet).getByRole("button", { name: messages.fa.cancel }),
    );
    assert.equal(closed, true);
    assert.equal(submitted, undefined);
  });

  it("confirms deactivation (is_active: false) and invalidates providers, expenses, and parties caches", async () => {
    seedTestSession(["finance.entries.write"]);
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(providerKeys.all, []);
    queryClient.setQueryData(queryRoots.transactions, []);
    queryClient.setQueryData(partyDirectoryKeys.lookup({}), []);

    let sentPatch: Record<string, unknown> | undefined;
    opsApi.getProvider = async () =>
      ({
        ...SAMPLE_PROVIDER,
        is_active: true,
        summary: {
          expense_count: 1,
          total_minor_units: 1000000,
          remaining_minor_units: 0,
          unpaid_count: 0,
        },
      }) as unknown as Awaited<ReturnType<typeof opsApi.getProvider>>;
    opsApi.listPartyBalances = async () => ({ as_of: "2026-12-20", items: [] });
    opsApi.updateProvider = async (_id, patch) => {
      sentPatch = patch as Record<string, unknown>;
      return {
        ...SAMPLE_PROVIDER,
        is_active: false,
      } as unknown as Awaited<ReturnType<typeof opsApi.updateProvider>>;
    };

    renderWithProviders(
      <ProviderDetailSheet
        providerId="prov-1"
        row={SAMPLE_PROVIDER}
        canWrite={true}
        onClose={() => {}}
        onMissing={() => {}}
      />,
      { queryClient },
    );

    const dialog = screen.getByRole("dialog");
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: new RegExp(messages.fa.status),
      }),
    );

    const sheet = screen.getByRole("dialog", {
      name: messages.fa.providerStatusTitle,
    });
    fireEvent.click(
      within(sheet).getByRole("radio", {
        name: new RegExp(messages.fa.inactive),
      }),
    );
    fireEvent.click(
      within(sheet).getByRole("button", {
        name: messages.fa.deactivateProvider,
      }),
    );

    await new Promise((resolve) => setTimeout(resolve, 20));
    assert.deepEqual(sentPatch, { is_active: false });
    assert.equal(
      queryClient.getQueryState(providerKeys.all)?.isInvalidated,
      true,
    );
    assert.equal(
      queryClient.getQueryState(queryRoots.transactions)?.isInvalidated,
      true,
    );
    assert.equal(
      queryClient.getQueryState(partyDirectoryKeys.lookup({}))?.isInvalidated,
      true,
    );
    assert.ok(
      within(dialog).getByText(messages.fa.providerStatusDeactivatedNotice),
    );
  });

  it("keeps sheet open and shows localized error on 409 provider_name_taken", async () => {
    let closed = false;
    renderWithProviders(
      <ProviderStatusSheet
        open={true}
        provider={{ ...SAMPLE_PROVIDER, isActive: false }}
        pending={false}
        onClose={() => {
          closed = true;
        }}
        onSubmit={async () => {
          throw new OpsApiError(
            "duplicate",
            409,
            undefined,
            "provider_name_taken",
          );
        }}
      />,
    );

    const sheet = screen.getByRole("dialog", {
      name: messages.fa.providerStatusTitle,
    });
    fireEvent.click(
      within(sheet).getByRole("radio", {
        name: new RegExp(`^${messages.fa.active}`),
      }),
    );
    fireEvent.click(
      within(sheet).getByRole("button", {
        name: messages.fa.activateProvider,
      }),
    );

    await new Promise((resolve) => setTimeout(resolve, 20));
    assert.equal(closed, false);
    assert.ok(
      within(sheet)
        .getByRole("alert")
        .textContent?.includes(messages.fa.providerNameTakenError),
    );
  });
});
