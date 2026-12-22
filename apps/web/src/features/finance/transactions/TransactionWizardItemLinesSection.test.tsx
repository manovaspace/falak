import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { useState } from "react";
import { messages } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  resetTestSession,
  screen,
  seedTestSession,
} from "../../../test/render";
import {
  validateWizardItemLines,
  type WizardItemLineDraft,
  wizardLinesToEntryLines,
} from "../model/purchase-linking";
import { TransactionWizardItemLinesSection } from "./TransactionWizardItemLinesSection";

function Harness({
  inventoryEnabled,
  canReadCatalog = true,
  onLines,
  onApplyTotal,
}: {
  inventoryEnabled: boolean;
  canReadCatalog?: boolean;
  onLines: (lines: WizardItemLineDraft[]) => void;
  onApplyTotal: (total: number) => void;
}) {
  const [lines, setLines] = useState<WizardItemLineDraft[]>([]);
  const validation = validateWizardItemLines(lines, {
    entryType: "out",
    inventoryEnabled,
    itemLinesMode: "optional",
  });
  return (
    <TransactionWizardItemLinesSection
      lines={lines}
      onChange={(next) => {
        setLines(next);
        onLines(next);
      }}
      validation={validation}
      inventoryEnabled={inventoryEnabled}
      canReadCatalog={canReadCatalog}
      itemLinesRequired={false}
      onApplyLinesTotal={onApplyTotal}
    />
  );
}

describe("TransactionWizardItemLinesSection", () => {
  const origListItems = opsApi.listItems.bind(opsApi);
  const origListLocations = opsApi.listLocations.bind(opsApi);
  const origListUnitConversions = opsApi.listUnitConversions.bind(opsApi);

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listItems = origListItems;
    opsApi.listLocations = origListLocations;
    opsApi.listUnitConversions = origListUnitConversions;
  });

  function mockCatalog() {
    opsApi.listItems = async () =>
      ({
        items: [
          {
            id: "item-1",
            name_fa: "سینه مرغ",
            name_en: "Chicken breast",
            category_id: "c1",
            unit: "kg",
            storage_condition: "fridge",
            glyph: "",
            color: "sage",
            is_active: true,
          },
          {
            id: "item-2",
            name_fa: "روغن سرخ‌کردنی",
            name_en: "Cooking oil",
            category_id: "c1",
            unit: "liter",
            storage_condition: "ambient",
            glyph: "",
            color: "amber",
            is_active: true,
          },
        ],
        total: 2,
        page: 1,
        page_size: 20,
      }) as never;
    opsApi.listLocations = async () =>
      ({
        items: [
          {
            id: "loc-1",
            name_fa: "یخچال اصلی",
            name_en: "Main fridge",
            is_active: true,
          },
        ],
        total: 1,
        page: 1,
        page_size: 20,
      }) as never;
    opsApi.listUnitConversions = async () =>
      ({
        items: [],
      }) as never;
  }

  it("allows picking an item, attaching receive allocations when inventory is enabled, and applying total", async () => {
    seedTestSession(["finance.entries.write", "inventory.catalog.read"]);
    mockCatalog();
    let latestLines: WizardItemLineDraft[] = [];
    let appliedTotal = 0;

    renderWithProviders(
      <Harness
        inventoryEnabled={true}
        onLines={(next) => {
          latestLines = next;
        }}
        onApplyTotal={(total) => {
          appliedTotal = total;
        }}
      />,
      { queryClient: makeTestQueryClient() },
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.purchaseLinesAdd }),
    );

    // Pick inventory item
    fireEvent.click(
      screen.getByLabelText(new RegExp(messages.fa.purchaseLineItemLabel)),
    );
    const itemOption = await screen.findByText("سینه مرغ");
    fireEvent.click(itemOption);

    // Add receive allocation for the item
    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.purchaseAllocationAdd }),
    );
    fireEvent.click(
      screen.getByLabelText(
        new RegExp(messages.fa.purchaseAllocationLocationLabel),
      ),
    );
    const locOption = await screen.findByText("یخچال اصلی");
    fireEvent.click(locOption);

    const allocQty = screen.getByLabelText(
      new RegExp(messages.fa.purchaseAllocationQtyLabel),
    );
    fireEvent.change(allocQty, { target: { value: "5" } });

    const lineQty = screen.getByLabelText(
      new RegExp(`^${messages.fa.purchaseLineQtyLabel}(?:\\s*\\*)?$`),
    );
    fireEvent.change(lineQty, { target: { value: "5" } });

    const unitPrice = screen.getByLabelText(
      new RegExp(messages.fa.purchaseLineUnitPriceLabel),
    );
    fireEvent.change(unitPrice, { target: { value: "100000" } });

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.purchaseLinesUseTotal }),
    );
    assert.equal(appliedTotal, 500000);

    const serialized = wizardLinesToEntryLines(latestLines, {
      entryType: "out",
      inventoryEnabled: true,
    });
    assert.deepEqual(serialized, [
      {
        item_id: "item-1",
        description: "سینه مرغ",
        quantity: 5,
        unit_price: 100000,
        total_price: 500000,
        receive_allocations: [{ location_id: "loc-1", quantity: 5 }],
      },
    ]);
  });

  it("hides inventory item picker and receive allocations when inventory module is disabled", () => {
    seedTestSession(["finance.entries.write"], { modules: ["finance"] });
    let listedItems = false;
    opsApi.listItems = async (...args) => {
      listedItems = true;
      return origListItems(...args);
    };

    renderWithProviders(
      <Harness
        inventoryEnabled={false}
        onLines={() => {}}
        onApplyTotal={() => {}}
      />,
      { queryClient: makeTestQueryClient() },
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.purchaseLinesAdd }),
    );
    assert.equal(
      screen.queryByLabelText(new RegExp(messages.fa.purchaseLineItemLabel)),
      null,
    );
    assert.equal(
      screen.queryByRole("button", {
        name: messages.fa.purchaseAllocationAdd,
      }),
      null,
    );
    assert.equal(listedItems, false);
  });

  it("shows explicit no-item choice and note when inventory+catalog are enabled, and hides stock controls without catalog.read", async () => {
    seedTestSession(["finance.entries.write", "inventory.catalog.read"]);
    mockCatalog();

    renderWithProviders(
      <Harness
        inventoryEnabled={true}
        canReadCatalog={true}
        onLines={() => {}}
        onApplyTotal={() => {}}
      />,
      { queryClient: makeTestQueryClient() },
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.purchaseLinesAdd }),
    );
    assert.ok(screen.getByText(messages.fa.purchaseLineNoItem));
    assert.ok(screen.getByText(messages.fa.purchaseLineNoItemHint));
    assert.equal(messages.fa.purchaseLineQtyLabel, "مقدار");
    assert.ok(
      screen.getByLabelText(new RegExp(messages.fa.purchaseLineQtyLabel)),
    );

    cleanup();
    resetTestSession();
    seedTestSession(["finance.entries.write"]);

    renderWithProviders(
      <Harness
        inventoryEnabled={true}
        canReadCatalog={false}
        onLines={() => {}}
        onApplyTotal={() => {}}
      />,
      { queryClient: makeTestQueryClient() },
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.purchaseLinesAdd }),
    );
    assert.equal(
      screen.queryByLabelText(new RegExp(messages.fa.purchaseLineItemLabel)),
      null,
    );
    assert.equal(screen.queryByText(messages.fa.purchaseLineNoItemHint), null);
  });

  it("auto-fills description when switching items unless the user edited it", async () => {
    seedTestSession(["finance.entries.write", "inventory.catalog.read"]);
    mockCatalog();

    renderWithProviders(
      <Harness
        inventoryEnabled={true}
        canReadCatalog={true}
        onLines={() => {}}
        onApplyTotal={() => {}}
      />,
      { queryClient: makeTestQueryClient() },
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.purchaseLinesAdd }),
    );

    // Pick item A
    fireEvent.click(
      screen.getByLabelText(new RegExp(messages.fa.purchaseLineItemLabel)),
    );
    fireEvent.click(await screen.findByText("سینه مرغ"));
    const descInput = screen.getByLabelText(
      new RegExp(messages.fa.purchaseLineDescLabel),
    ) as HTMLInputElement;
    assert.equal(descInput.value, "سینه مرغ");

    // Switch to item B while description still matches item A -> replaces with B
    fireEvent.click(
      screen.getByLabelText(new RegExp(messages.fa.purchaseLineItemLabel)),
    );
    fireEvent.click(await screen.findByText("روغن سرخ‌کردنی"));
    assert.equal(descInput.value, "روغن سرخ‌کردنی");

    // User edits description -> switching back to item A preserves user text
    fireEvent.change(descInput, { target: { value: "روغن مخصوص سرخ‌کردن" } });
    fireEvent.click(
      screen.getByLabelText(new RegExp(messages.fa.purchaseLineItemLabel)),
    );
    fireEvent.click(await screen.findByText("سینه مرغ"));
    assert.equal(descInput.value, "روغن مخصوص سرخ‌کردن");
  });

  it("shows stock unit and serializes optional supplier_unit only when chosen", () => {
    const withDefaultUnit: WizardItemLineDraft[] = [
      {
        id: "line-1",
        itemId: "item-1",
        description: "سینه مرغ",
        quantity: "2",
        supplierUnit: "",
        unitPrice: "50000",
        receiveAllocations: [],
      },
    ];
    assert.deepEqual(
      wizardLinesToEntryLines(withDefaultUnit, {
        entryType: "out",
        inventoryEnabled: true,
      }),
      [
        {
          item_id: "item-1",
          description: "سینه مرغ",
          quantity: 2,
          unit_price: 50000,
          total_price: 100000,
        },
      ],
    );

    const withSupplierUnit: WizardItemLineDraft[] = [
      {
        ...withDefaultUnit[0]!,
        supplierUnit: "pack",
      },
    ];
    assert.deepEqual(
      wizardLinesToEntryLines(withSupplierUnit, {
        entryType: "out",
        inventoryEnabled: true,
      }),
      [
        {
          item_id: "item-1",
          description: "سینه مرغ",
          quantity: 2,
          supplier_unit: "pack",
          unit_price: 50000,
          total_price: 100000,
        },
      ],
    );
  });
});
