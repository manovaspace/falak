import type { Attachment, Entry } from "@falak/core/api/generated";
import type { WizardDraftState } from "@falak/web/features/finance/model/wizard-draft-state";
import type { TransactionDraft } from "@falak/web/lib/api-types";
import {
  MOCK_MONEY_ACCOUNTS,
  MOCK_TRANSACTION_CATEGORIES,
  MOCK_USER_SUBJECT,
} from "./fixtures";

const BASE = "/api/v1/expenses/drafts";
const NOW = "2026-12-12T10:00:00Z";
export const RESTORED_DRAFT_ID = "d1320000-0000-4000-8000-000000000001";
export const IMAGE_ATTACHMENT_ID = "a1320000-0000-4000-8000-000000000001";
export const PDF_ATTACHMENT_ID = "a1320000-0000-4000-8000-000000000002";
export const RECEIPT_NAME =
  "receipt-with-a-long-filename-for-the-transaction-review.png";
export const CONTRACT_NAME =
  "قرارداد حمل و تحویل کالا با توضیحات کامل برای بررسی پیوست تراکنش.pdf";
const PNG_BASE64 =
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jN1sAAAAASUVORK5CYII=";

export type WizardDraftMockOptions = {
  restore?: boolean;
  requiredAttachment?: boolean;
  failSave?: number;
  failUpload?: number;
};
type Draft = TransactionDraft & {
  wizard_state: WizardDraftState;
  draft_revision: number;
};
type StoredFile = { attachment: Attachment; blob: Blob; fingerprint: string };
type RecordState = {
  draft: Draft;
  createFingerprint: string;
  files: Map<string, StoredFile>;
  removed: Set<string>;
  operations: Map<string, { fingerprint: string; value: unknown }>;
  posting?: { fingerprint: string; entry: Entry };
};

function json(value: unknown, status = 200) {
  return new Response(JSON.stringify(value), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}
function error(status: number, code: string) {
  return json({ statusCode: status, error: code, message: code }, status);
}
function canonical(value: unknown): string {
  if (Array.isArray(value)) return `[${value.map(canonical).join(",")}]`;
  if (value !== null && typeof value === "object") {
    return `{${Object.entries(value)
      .sort(([a], [b]) => a.localeCompare(b))
      .map(([key, item]) => `${JSON.stringify(key)}:${canonical(item)}`)
      .join(",")}}`;
  }
  return JSON.stringify(value) ?? "null";
}
export function mockReceiptFile(name = RECEIPT_NAME): File {
  const bytes = Uint8Array.from(atob(PNG_BASE64), (char) => char.charCodeAt(0));
  return new File([bytes], name, { type: "image/png" });
}
export function mockContractFile(name = CONTRACT_NAME): File {
  return new File(
    ["%PDF-1.4\n1 0 obj << /Type /Catalog >> endobj\n%%EOF"],
    name,
    { type: "application/pdf" },
  );
}
export function makeWizardMockState(
  overrides: Partial<WizardDraftState> = {},
): WizardDraftState {
  const category =
    MOCK_TRANSACTION_CATEGORIES.find((item) => item.slug === "ingredients") ??
    MOCK_TRANSACTION_CATEGORIES[1]!;
  return {
    version: 1,
    entryType: "out",
    step: 0,
    form: {
      amount: "500000",
      categoryId: category.id,
      title: "خرید مواد اولیه",
      purchaseAt: NOW,
      accountId: "",
      toMoneyAccountId: "",
      providerId: "",
      personPartyId: "",
      periodFrom: "",
      periodTo: "",
      siteId: "",
      paidAmount: "",
      paidAll: false,
      paymentMethod: "cash",
      paidAt: NOW,
      dueOn: "",
      referenceNo: "",
      notes: "",
    },
    itemLines: [],
    installmentsEnabled: false,
    installments: [],
    defaults: { kind: "other", caption: "مدارک تحویل کالا" },
    attachments: [
      { id: IMAGE_ATTACHMENT_ID },
      { id: PDF_ATTACHMENT_ID, kindOverride: "receipt", captionOverride: "" },
    ],
    paymentMethodManual: false,
    paidAtManual: false,
    ...overrides,
  };
}
function makeDraft(id: string, state: WizardDraftState): Draft {
  const category = MOCK_TRANSACTION_CATEGORIES.find(
    (item) => item.id === state.form.categoryId,
  );
  return {
    id,
    type: "out",
    record_status: "draft",
    title: state.form.title || null,
    category_id: category?.id ?? null,
    category_name_fa: category?.name_fa ?? null,
    category_name_en: category?.name_en ?? null,
    currency_code: "IRR",
    currency_label: "تومان",
    denomination: "toman",
    entered_amount: state.form.amount || null,
    amount_minor_units: state.form.amount
      ? String(Number(state.form.amount) * 10)
      : null,
    due_on: state.form.dueOn || null,
    account_id: state.form.accountId || null,
    account_name: null,
    provider_id: state.form.providerId || null,
    provider_name: null,
    site_id: state.form.siteId || null,
    paid_amount: state.form.paidAmount || null,
    payment_method: "cash",
    paid_at: state.form.paidAt || null,
    paid_all: state.form.paidAll,
    step: state.step === 0 ? 0 : 1,
    notes: state.form.notes || null,
    purchase_at: state.form.purchaseAt || null,
    uploader_subject: MOCK_USER_SUBJECT,
    uploader_name: "Mock user",
    original_filename: null,
    media_type: null,
    file_size: null,
    attachments: [],
    attachment_count: 0,
    has_receipt: false,
    stale: false,
    is_older_than_30_days: false,
    created_at: NOW,
    updated_at: NOW,
    wizard_state: structuredClone(state),
    draft_revision: 1,
  };
}
function attachment(
  id: string,
  owner: string,
  file: File,
  position: number,
  state: WizardDraftState,
): Attachment {
  const item = state.attachments.find((value) => value.id === id);
  return {
    id,
    owner_type: "entry",
    owner_id: owner,
    kind: item?.kindOverride ?? state.defaults.kind,
    caption: item?.captionOverride ?? state.defaults.caption,
    original_filename: file.name,
    media_type: file.type,
    size_bytes: file.size,
    sha256: null,
    position,
    created_at: NOW,
    created_by_subject: MOCK_USER_SUBJECT,
  };
}
function refresh(record: RecordState) {
  const items = [...record.files.values()]
    .map((item) => item.attachment)
    .sort((a, b) => a.position - b.position);
  Object.assign(record.draft, {
    attachments: items,
    attachment_count: items.length,
    has_receipt: items.some((item) => item.kind === "receipt"),
    original_filename: items[0]?.original_filename ?? null,
    media_type: items[0]?.media_type ?? null,
    file_size: items[0]?.size_bytes ?? null,
  });
}
async function bodyOf(init?: RequestInit): Promise<Record<string, unknown>> {
  if (!init?.body) return {};
  if (init.body instanceof FormData)
    return Object.fromEntries(init.body.entries());
  const contentType =
    init.headers instanceof Headers
      ? init.headers.get("Content-Type")
      : new Headers(init.headers).get("Content-Type");
  if (contentType?.includes("multipart/form-data")) {
    const response = new Response(init.body, {
      headers: { "Content-Type": contentType },
    });
    return Object.fromEntries((await response.formData()).entries());
  }
  const response = new Response(init.body, { headers: init.headers });
  const text = await response.text();
  if (!contentType && text.startsWith("--")) {
    const boundary = text.slice(2, text.indexOf("\r\n")).trim();
    if (boundary) {
      const formRes = new Response(init.body, {
        headers: {
          "Content-Type": `multipart/form-data; boundary=${boundary}`,
        },
      });
      return Object.fromEntries((await formRes.formData()).entries());
    }
  }
  return JSON.parse(text) as Record<string, unknown>;
}

/** Isolated draft state for one Storybook render. */
export class WizardDraftMock {
  private records = new Map<string, RecordState>();
  private saveFailures: number;
  private uploadFailures: number;
  readonly posted: Entry[] = [];

  constructor(readonly options: WizardDraftMockOptions = {}) {
    this.saveFailures = options.failSave ?? 0;
    this.uploadFailures = options.failUpload ?? 0;
    if (options.restore) {
      const state = makeWizardMockState();
      const record: RecordState = {
        draft: makeDraft(RESTORED_DRAFT_ID, state),
        createFingerprint: "restored",
        files: new Map(),
        removed: new Set(),
        operations: new Map(),
      };
      [mockReceiptFile(), mockContractFile()].forEach((file, index) => {
        const id = state.attachments[index]!.id;
        record.files.set(id, {
          attachment: attachment(id, record.draft.id, file, index, state),
          blob: file,
          fingerprint: "restored",
        });
      });
      refresh(record);
      this.records.set(record.draft.id, record);
    }
  }

  async handle(url: URL, init?: RequestInit): Promise<Response | null> {
    if (!url.pathname.startsWith(BASE)) return null;
    const method = (init?.method ?? "GET").toUpperCase();
    const match = new RegExp(
      `^${BASE}(?:/([^/]+))?(?:/(post|file|attachments))?(?:/([^/]+))?(?:/(file))?$`,
    ).exec(url.pathname);
    if (!match) return error(404, "expense_not_found");
    const [, id, action, attachmentId, fileAction] = match;
    if (!id && method === "GET") {
      const items = [...this.records.values()]
        .filter((item) => !item.posting)
        .map((item) => item.draft);
      return json({ items, page: 1, page_size: 20, total: items.length });
    }
    if (!id && method === "POST") {
      if (this.saveFailures > 0) {
        this.saveFailures -= 1;
        return error(503, "internal_error");
      }
      const body = await bodyOf(init);
      if (typeof body.draft_id !== "string" || !body.wizard_state)
        return error(400, "invalid_body");
      const key = body.draft_id;
      const fingerprint = canonical(body);
      const existing = this.records.get(key);
      if (existing)
        return existing.createFingerprint === fingerprint
          ? json(existing.draft)
          : error(409, "draft_operation_conflict");
      const record: RecordState = {
        draft: makeDraft(key, body.wizard_state as WizardDraftState),
        createFingerprint: fingerprint,
        files: new Map(),
        removed: new Set(),
        operations: new Map(),
      };
      this.records.set(key, record);
      return json(record.draft, 201);
    }
    const record = id ? this.records.get(id) : undefined;
    if (!record) return error(404, "expense_not_found");
    if (action === "file" || fileAction) {
      const stored = attachmentId
        ? record.files.get(attachmentId)
        : [...record.files.values()][0];
      return stored
        ? new Response(stored.blob, {
            headers: { "Content-Type": stored.attachment.media_type },
          })
        : error(404, "attachment_not_found");
    }
    if (!action && method === "GET") return json(record.draft);
    if (!action && method === "DELETE") {
      this.records.delete(id!);
      return new Response(null, { status: 204 });
    }
    const body =
      method === "DELETE"
        ? Object.fromEntries(url.searchParams.entries())
        : await bodyOf(init);
    let fingerprint = canonical({
      method,
      path: url.pathname,
      body: { ...body, file: undefined },
    });
    const upload = body.file;
    if (upload instanceof Blob)
      fingerprint += canonical({
        name: upload instanceof File ? upload.name : "blob",
        type: upload.type,
        bytes: Array.from(new Uint8Array(await upload.arrayBuffer())),
      });
    if (action === "post") {
      if (record.posting)
        return record.posting.fingerprint === fingerprint
          ? json(record.posting.entry)
          : error(409, "draft_operation_conflict");
    } else {
      const operationId =
        typeof body.operation_id === "string" ? body.operation_id : "";
      const replay = record.operations.get(operationId);
      if (replay)
        return replay.fingerprint === fingerprint
          ? method === "DELETE"
            ? new Response(null, { status: 204 })
            : json(replay.value)
          : error(409, "draft_operation_conflict");
    }
    if (Number(body.expected_revision) !== record.draft.draft_revision)
      return error(409, "draft_revision_conflict");
    if (!action && method === "PUT") {
      if (this.saveFailures > 0) {
        this.saveFailures -= 1;
        return error(503, "internal_error");
      }
      record.draft = {
        ...makeDraft(id!, body.wizard_state as WizardDraftState),
        draft_revision: record.draft.draft_revision + 1,
      };
      refresh(record);
      return this.acknowledge(record, body, fingerprint, record.draft);
    }
    if (action === "attachments") {
      if (method === "POST") {
        if (this.uploadFailures > 0) {
          this.uploadFailures -= 1;
          return error(503, "internal_error");
        }
        if (!(upload instanceof Blob) || typeof body.attachment_id !== "string")
          return error(400, "invalid_body");
        const key = body.attachment_id;
        if (record.removed.has(key))
          return error(409, "draft_operation_conflict");
        const existing = record.files.get(key);
        if (existing)
          return existing.fingerprint === fingerprint
            ? json({
                ...existing.attachment,
                draft_revision: record.draft.draft_revision,
              })
            : error(409, "draft_operation_conflict");
        if (record.files.size >= 20)
          return error(409, "attachment_limit_reached");
        const file =
          upload instanceof File
            ? upload
            : new File([upload], "attachment", { type: upload.type });
        const created = attachment(
          key,
          id!,
          file,
          Number(body.position ?? 0),
          record.draft.wizard_state,
        );
        created.kind = body.kind === "other" ? "other" : "receipt";
        created.caption =
          typeof body.caption === "string" ? body.caption : null;
        record.files.set(key, {
          attachment: created,
          blob: upload,
          fingerprint,
        });
        record.draft.draft_revision += 1;
        refresh(record);
        return this.acknowledge(
          record,
          body,
          fingerprint,
          { ...created, draft_revision: record.draft.draft_revision },
          201,
        );
      }
      const stored = attachmentId ? record.files.get(attachmentId) : undefined;
      if (!stored) return error(404, "attachment_not_found");
      if (method === "PUT" || method === "PATCH") {
        if (body.kind === "receipt" || body.kind === "other")
          stored.attachment.kind = body.kind;
        if ("caption" in body)
          stored.attachment.caption =
            typeof body.caption === "string" ? body.caption : null;
        if ("position" in body)
          stored.attachment.position = Number(body.position);
        record.draft.draft_revision += 1;
        refresh(record);
        return this.acknowledge(record, body, fingerprint, {
          ...stored.attachment,
          draft_revision: record.draft.draft_revision,
        });
      }
      if (method === "DELETE") {
        record.files.delete(attachmentId!);
        record.removed.add(attachmentId!);
        record.draft.draft_revision += 1;
        refresh(record);
        this.acknowledge(record, body, fingerprint, null);
        return new Response(null, { status: 204 });
      }
    }
    if (action === "post" && method === "POST") {
      const state = record.draft.wizard_state;
      const manifest = body.attachment_ids;
      if (
        !Array.isArray(manifest) ||
        canonical(manifest) !==
          canonical(state.attachments.map((item) => item.id)) ||
        manifest.length !== record.files.size ||
        manifest.some((key) => !record.files.has(String(key)))
      )
        return error(409, "draft_attachment_manifest_conflict");
      if (!(Number(state.form.amount) > 0)) return error(400, "invalid_amount");
      const category = MOCK_TRANSACTION_CATEGORIES.find(
        (item) => item.id === state.form.categoryId,
      );
      const amount = Number(state.form.amount) * 10;
      const paid = state.form.paidAll
        ? amount
        : Number(state.form.paidAmount || 0) * 10;
      const entry: Entry = {
        id: id!,
        type: state.entryType,
        version: 1,
        status: "posted",
        record_status: "posted",
        payment_status:
          paid >= amount ? "paid" : paid > 0 ? "partial" : "unpaid",
        title: state.form.title || null,
        category_id: state.entryType === "transfer" ? null : category?.id,
        category_name_fa: category?.name_fa,
        category_name_en: category?.name_en,
        nature: category?.nature,
        currency_code: "IRR",
        currency_label: "تومان",
        denomination_code: "TOMAN",
        entered_amount: state.form.amount,
        amount_minor_units: String(amount),
        amount_paid_units: String(paid),
        amount_remaining_units: String(amount - paid),
        occurred_at: state.form.purchaseAt,
        purchase_at: state.form.purchaseAt,
        account_id: state.form.accountId || null,
        money_account_id: state.form.accountId || null,
        money_account_name: MOCK_MONEY_ACCOUNTS.find(
          (item) => item.id === state.form.accountId,
        )?.label,
        to_money_account_id: state.form.toMoneyAccountId || null,
        to_money_account_name: MOCK_MONEY_ACCOUNTS.find(
          (item) => item.id === state.form.toMoneyAccountId,
        )?.label,
        provider_id: state.form.providerId || null,
        person_party_id: state.form.personPartyId || null,
        period_from: state.form.periodFrom || null,
        period_to: state.form.periodTo || null,
        due_on: state.form.dueOn || null,
        notes: state.form.notes || null,
        reference_no: state.form.referenceNo || null,
        site_id: state.form.siteId || null,
        attachments: record.draft.attachments,
        attachment_count: record.draft.attachment_count,
        has_receipt: record.draft.has_receipt,
        recorded_by_subject: MOCK_USER_SUBJECT,
        recorded_by_name: "Mock user",
        uploader_subject: MOCK_USER_SUBJECT,
        uploader_name: "Mock user",
        recorded_at: NOW,
        created_at: NOW,
        valuations: [],
        allowed_actions: ["edit", "attach"],
      };
      record.posting = { fingerprint, entry };
      this.posted.push(entry);
      return json(entry);
    }
    return error(405, "invalid_body");
  }

  private acknowledge(
    record: RecordState,
    body: Record<string, unknown>,
    fingerprint: string,
    value: unknown,
    status = 200,
  ) {
    if (typeof body.operation_id === "string")
      record.operations.set(body.operation_id, {
        fingerprint,
        value: structuredClone(value),
      });
    return json(value, status);
  }
}
