import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import type { TransactionDraft as ApiTransactionDraft } from "./api-types";
import {
  draftFromApi,
  draftToJsonInput,
  draftToMultipartInput,
  draftToPostInput,
  isEmptyTransactionDraft,
  type TransactionWizardDraft,
} from "./transaction-draft";

const wizardDraft = (
  overrides: Partial<TransactionWizardDraft> = {},
): TransactionWizardDraft => ({
  step: 1,
  amount: "250000",
  categoryId: "c1111111-1111-1111-1111-111111111111",
  title: "بازار",
  purchaseAt: "2026-11-01T14:25:00.000Z",
  paidAmount: "100000",
  paidAll: false,
  paymentMethod: "cash",
  paidAt: "2026-11-01T14:25:00.000Z",
  accountId: "account-1",
  providerId: "provider-1",
  siteId: "site-1",
  dueOn: "2026-11-08",
  referenceNo: "",
  notes: "سبزی و میوه",
  hasFile: false,
  ...overrides,
});

const serverDraft = (
  overrides: Partial<ApiTransactionDraft> = {},
): ApiTransactionDraft => ({
  id: "d1111111-1111-1111-1111-111111111111",
  type: "out",
  record_status: "draft",
  title: "بازار",
  category_id: "c1111111-1111-1111-1111-111111111111",
  category_name_fa: "مواد اولیه",
  category_name_en: "Ingredients",
  currency_code: "IRR",
  currency_label: "Rial",
  denomination: "toman",
  entered_amount: "250000",
  amount_minor_units: "2500000",
  due_on: "2026-11-08",
  account_id: "account-1",
  account_name: "Reza — Melli",
  provider_id: "provider-1",
  provider_name: "Amin",
  site_id: "site-1",
  paid_amount: "100000",
  payment_method: "cash",
  paid_at: null,
  paid_all: false,
  step: 1,
  notes: "سبزی و میوه",
  purchase_at: "2026-11-01T14:25:00Z",
  uploader_subject: "u1",
  uploader_name: "Ali",
  original_filename: null,
  media_type: null,
  file_size: null,
  attachments: [],
  attachment_count: 0,
  has_receipt: false,
  stale: false,
  is_older_than_30_days: false,
  created_at: "2026-11-01T10:00:00Z",
  updated_at: "2026-11-01T10:05:00Z",
  ...overrides,
});

describe("server transaction draft mapping", () => {
  it("never uses localStorage in transaction-draft.ts", () => {
    const src = fs.readFileSync(
      path.resolve(__dirname, "./transaction-draft.ts"),
      "utf-8",
    );
    assert.equal(src.includes("localStorage"), false);
    assert.equal(src.includes("DraftStorage"), false);
  });

  it("maps a server draft into wizard form state and preserves the instant", () => {
    const mapped = draftFromApi(
      serverDraft({
        original_filename: "receipt.jpg",
        file_size: 4096,
      }),
    );
    assert.deepEqual(
      mapped,
      wizardDraft({
        hasFile: true,
        fileName: "receipt.jpg",
        fileSize: 4096,
      }),
    );
  });

  it("converts legacy date-only purchase_at values gracefully", () => {
    const mapped = draftFromApi(serverDraft({ purchase_at: "2026-11-01" }));
    assert.equal(mapped.purchaseAt, "2026-11-01T08:30:00.000Z");

    const json = draftToJsonInput(wizardDraft({ purchaseAt: "2026-11-01" }));
    assert.equal(json.purchase_at, "2026-11-01T08:30:00.000Z");

    const post = draftToPostInput(wizardDraft({ purchaseAt: "2026-11-01" }));
    assert.equal(post.purchase_at, "2026-11-01T08:30:00.000Z");

    const bad = draftFromApi(serverDraft({ purchase_at: "invalid" }));
    assert.equal(bad.purchaseAt, "");
  });

  it("preserves the real purchase_at instant in JSON, multipart, and post payloads", () => {
    const draft = wizardDraft({ purchaseAt: "2026-11-01T14:25:00.000Z" });
    assert.equal(
      draftToJsonInput(draft).purchase_at,
      "2026-11-01T14:25:00.000Z",
    );
    const file = new File([new Uint8Array([1])], "r.png", {
      type: "image/png",
    });
    assert.equal(
      draftToMultipartInput(draft, file).purchase_at,
      "2026-11-01T14:25:00.000Z",
    );
    assert.equal(
      draftToPostInput(draft).purchase_at,
      "2026-11-01T14:25:00.000Z",
    );
  });

  it("clears paidAmount in wizard state when paid_all is true", () => {
    const mapped = draftFromApi(
      serverDraft({ paid_all: true, paid_amount: "250000" }),
    );
    assert.equal(mapped.paidAll, true);
    assert.equal(mapped.paidAmount, "");
  });

  it("builds JSON input with explicit nulls for cleared optional fields", () => {
    const input = draftToJsonInput(
      wizardDraft({
        amount: "",
        title: "",
        notes: "",
        paidAmount: "",
        accountId: "",
        providerId: "",
        siteId: "",
        dueOn: "",
      }),
      { removeFile: true },
    );
    assert.equal(input.amount, null);
    assert.equal(input.title, null);
    assert.equal(input.site_id, null);
    assert.equal(input.paid_amount, null);
    assert.equal(input.payment_method, null);
    assert.equal(input.remove_file, true);
  });

  it("builds multipart input when a file is attached", () => {
    const file = new File([new Uint8Array([1, 2, 3])], "r.png", {
      type: "image/png",
    });
    const input = draftToMultipartInput(wizardDraft({ paidAll: true }), file);
    assert.equal(input.file, file);
    assert.equal(input.paid_amount, "250000");
    assert.equal(input.paid_all, true);
  });

  it("omits due_on in post payload when paid in full", () => {
    const input = draftToPostInput(
      wizardDraft({ paidAll: true, dueOn: "2026-11-08" }),
    );
    assert.equal(input.paid_amount, "250000");
    assert.equal(input.due_on, null);
  });

  it("treats a draft with no text, money or file as empty", () => {
    assert.equal(
      isEmptyTransactionDraft(
        wizardDraft({
          amount: "",
          title: "",
          notes: "",
          dueOn: "",
          paidAmount: "",
          accountId: "",
          providerId: "",
          siteId: "",
          hasFile: false,
        }),
      ),
      true,
    );
    assert.equal(isEmptyTransactionDraft(wizardDraft({ amount: "" })), false);
    assert.equal(
      isEmptyTransactionDraft(
        wizardDraft({
          amount: "",
          title: "",
          notes: "",
          dueOn: "",
          paidAmount: "",
          accountId: "",
          providerId: "",
          siteId: "",
          hasFile: true,
        }),
      ),
      false,
    );
    assert.equal(
      isEmptyTransactionDraft(
        wizardDraft({
          amount: "",
          title: "",
          notes: "",
          dueOn: "",
          paidAmount: "",
          accountId: "",
          providerId: "",
          siteId: "site-1",
          hasFile: false,
        }),
      ),
      false,
    );
  });
});
