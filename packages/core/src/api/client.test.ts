import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { describe, it } from "node:test";
import { fileURLToPath } from "node:url";
import * as ts from "typescript";
import {
  apiErrorCode,
  OpsApiClient,
  OpsApiError,
  parseApiErrorBody,
} from "./client";

type RecordedCall = { path: string; init?: RequestInit };

/** Fake injected request adapter: records each path and answers with a JSON body. */
function recordingClient(body: unknown = []) {
  const calls: RecordedCall[] = [];
  const client = new OpsApiClient(async (path, init) => {
    calls.push({ path, init });
    return new Response(JSON.stringify(body), {
      status: 200,
      headers: { "Content-Type": "application/json" },
    });
  });
  return { client, calls };
}

describe("parseApiErrorBody", () => {
  it("reads the envelope error field as the code", () => {
    const parsed = parseApiErrorBody({
      statusCode: 403,
      error: "subscription_suspended",
      message: "subscription is suspended",
      requestId: "req-1",
      details: { subscription_state: "suspended" },
    });
    assert.equal(parsed.code, "subscription_suspended");
    assert.equal(parsed.message, "subscription is suspended");
    assert.equal(parsed.requestId, "req-1");
  });

  it("treats the generic API_ERROR code as no code", () => {
    assert.equal(
      parseApiErrorBody({ error: "API_ERROR", message: "boom" }).code,
      undefined,
    );
  });

  it("falls back to a string code field when error is generic", () => {
    assert.equal(
      parseApiErrorBody({ error: "API_ERROR", code: "custom_code" }).code,
      "custom_code",
    );
  });

  it("reads a plan-limit body, which has no message", () => {
    const parsed = parseApiErrorBody({
      error: "plan_limit_reached",
      meter: "active_items",
      limit: 5,
      used: 5,
    });
    assert.equal(parsed.code, "plan_limit_reached");
    assert.equal(parsed.message, undefined);
    assert.equal(parsed.details, undefined);
  });

  it("passes plain-object details through and drops arrays", () => {
    assert.deepEqual(
      parseApiErrorBody({ error: "x", details: { module: "finance" } }).details,
      { module: "finance" },
    );
    assert.equal(
      parseApiErrorBody({ error: "x", details: ["a"] }).details,
      undefined,
    );
  });

  it("yields no fields for a non-JSON or empty body", () => {
    assert.deepEqual(parseApiErrorBody(undefined), {});
    assert.deepEqual(parseApiErrorBody("<html>502</html>"), {});
    assert.deepEqual(parseApiErrorBody(null), {});
  });
});

describe("accounts and providers paths", () => {
  it("lists accounts without the /api/v1 prefix and keeps the query string", async () => {
    const { client, calls } = recordingClient();
    await client.listAccounts({ include_inactive: false });
    const [call] = calls;
    assert.ok(call);
    assert.equal(calls.length, 1);
    assert.ok(call.path.startsWith("/accounts"));
    assert.ok(!call.path.startsWith("/api/v1"));
    assert.equal(call.path, "/accounts?include_inactive=false");
  });

  it("reads one account and one provider with their summary paths", async () => {
    const { client, calls } = recordingClient({ id: "x", summary: {} });
    await client.getAccount("acc-1");
    await client.getProvider("prov-1");
    assert.equal(calls.length, 2);
    assert.equal(calls[0]?.path, "/accounts/acc-1");
    assert.equal(calls[0]?.init?.method, "GET");
    assert.equal(calls[1]?.path, "/providers/prov-1");
    assert.equal(calls[1]?.init?.method, "GET");
  });

  it("lists providers with search and inactive flag in the query string", async () => {
    const { client, calls } = recordingClient();
    await client.listProviders({ include_inactive: false, q: "x" });
    const [call] = calls;
    assert.ok(call);
    assert.equal(calls.length, 1);
    assert.ok(call.path.startsWith("/providers"));
    assert.ok(!call.path.startsWith("/api/v1"));
    const url = new URL(call.path, "http://local.invalid");
    assert.equal(url.pathname, "/providers");
    assert.equal(url.searchParams.get("include_inactive"), "false");
    assert.equal(url.searchParams.get("q"), "x");
  });

  it("lists, reads, creates and updates money accounts on /money-accounts", async () => {
    const { client, calls } = recordingClient([]);
    await client.listMoneyAccounts({
      include_inactive: true,
      q: "saman",
      kind: "bank_account",
    });
    await client.getMoneyAccount("ma-1");
    await client.createMoneyAccount({
      kind: "cash_box",
      label: "صندوق",
      site_id: "site-1",
    });
    await client.updateMoneyAccount("ma-1", { is_active: false });
    await client.listParties({ include_inactive: false, page_size: 100 });

    assert.equal(calls.length, 5);
    const listUrl = new URL(calls[0]!.path, "http://local.invalid");
    assert.equal(listUrl.pathname, "/money-accounts");
    assert.equal(listUrl.searchParams.get("include_inactive"), "true");
    assert.equal(listUrl.searchParams.get("q"), "saman");
    assert.equal(listUrl.searchParams.get("kind"), "bank_account");
    assert.equal(calls[1]?.path, "/money-accounts/ma-1");
    assert.equal(calls[1]?.init?.method, "GET");
    assert.equal(calls[2]?.path, "/money-accounts");
    assert.equal(calls[2]?.init?.method, "POST");
    assert.equal(calls[3]?.path, "/money-accounts/ma-1");
    assert.equal(calls[3]?.init?.method, "PATCH");
    const partiesUrl = new URL(calls[4]!.path, "http://local.invalid");
    assert.equal(partiesUrl.pathname, "/parties");
    assert.equal(partiesUrl.searchParams.get("include_inactive"), "false");
    assert.equal(partiesUrl.searchParams.get("page_size"), "100");
  });

  it("creates a account with POST to /accounts and the JSON body", async () => {
    const { client, calls } = recordingClient({ id: "ba-1" });
    await client.createAccount({
      holder_name: "Ali",
      bank_name: "Mellat",
      account_ref: "6037",
    });
    const [call] = calls;
    assert.ok(call);
    assert.equal(calls.length, 1);
    assert.equal(call.path, "/accounts");
    assert.equal(call.init?.method, "POST");
    const sent = JSON.parse(
      new TextDecoder().decode(call.init?.body as ArrayBuffer),
    );
    assert.deepEqual(sent, {
      holder_name: "Ali",
      bank_name: "Mellat",
      account_ref: "6037",
    });
  });
});

describe("OpsApiError code and details", () => {
  it("keeps the existing constructor arguments working without code", () => {
    const error = new OpsApiError("insufficient stock", 409, "req-2");
    assert.equal(error.status, 409);
    assert.equal(error.requestId, "req-2");
    assert.equal(error.code, undefined);
    assert.equal(error.details, undefined);
    assert.equal(apiErrorCode(error), undefined);
  });

  it("exposes code through apiErrorCode only for OpsApiError", () => {
    const error = new OpsApiError(
      "suspended",
      403,
      undefined,
      "subscription_suspended",
    );
    assert.equal(apiErrorCode(error), "subscription_suspended");
    assert.equal(apiErrorCode(new Error("subscription_suspended")), undefined);
    assert.equal(apiErrorCode(undefined), undefined);
  });
});

describe("module launcher paths", () => {
  it("lists modules with GET /modules", async () => {
    const { client, calls } = recordingClient({
      modules: [],
      can_manage: false,
    });
    await client.listModules();
    assert.equal(calls.length, 1);
    assert.equal(calls[0]?.path, "/modules");
    assert.equal(calls[0]?.init?.method, "GET");
  });

  it("turns a module on and off with POST to its enable and disable routes", async () => {
    const { client, calls } = recordingClient({ key: "finance" });
    await client.enableModule("finance");
    await client.disableModule("finance");
    assert.equal(calls.length, 2);
    assert.equal(calls[0]?.path, "/modules/finance/enable");
    assert.equal(calls[0]?.init?.method, "POST");
    assert.equal(calls[1]?.path, "/modules/finance/disable");
    assert.equal(calls[1]?.init?.method, "POST");
  });

  it("requests an upgrade with POST to the module's requests route", async () => {
    const { client, calls } = recordingClient({ id: "r1", status: "open" });
    await client.requestModule("people");
    assert.equal(calls.length, 1);
    assert.equal(calls[0]?.path, "/modules/people/requests");
    assert.equal(calls[0]?.init?.method, "POST");
  });
});

describe("M1 payments and spreading paths", () => {
  it("targets /payments, /payments/spread, /payments/:id/allocate, and /payments/:id/void", async () => {
    const { client, calls } = recordingClient({ items: [], total: 0 });
    await client.listFinancePayments({ direction: "out", unallocated: true });
    await client.spreadFinancePayment({
      direction: "out",
      counterparty_party_id: "p-1",
      amount: "500000",
    });
    await client.recordFinancePayment({
      direction: "out",
      money_account_id: "m-1",
      amount: "500000",
      method: "bank_transfer",
    });
    await client.allocateFinancePayment("pay-1", {
      allocations: [{ entry_id: "e-1", amount: "500000" }],
    });
    await client.voidFinancePayment("pay-1", { reason: "duplicate" });
    await client.listPartyPaymentDetails("p-1");

    assert.equal(calls[0]?.path, "/payments?direction=out&unallocated=true");
    assert.equal(calls[1]?.path, "/payments/spread");
    assert.equal(calls[1]?.init?.method, "POST");
    assert.equal(calls[2]?.path, "/payments");
    assert.equal(calls[2]?.init?.method, "POST");
    assert.equal(calls[3]?.path, "/payments/pay-1/allocations");
    assert.equal(calls[4]?.path, "/payments/pay-1/void");
    assert.equal(calls[5]?.path, "/parties/p-1/payment-details");
  });
});

describe("parties and current-accounts paths", () => {
  it("targets /parties, /parties/:id/roles, /parties/:id/payment-details, and /current-accounts", async () => {
    const { client, calls } = recordingClient({ items: [], total: 0 });
    await client.listParties({ q: "ali", role: "staff" });
    await client.getParty("p-1");
    await client.linkPartyMember("p-1", { subject: "usr-1" });
    await client.addPartyRole("p-1", { role: "staff" });
    await client.addPartyPaymentDetail("p-1", {
      kind: "card",
      value: "6104337812345678",
    });
    await client.deactivatePartyPaymentDetail("p-1", "pd-1");
    await client.listCurrentAccounts({ direction: "business_owes" });
    await client.getCurrentAccount("p-1", { from: "2026-11-01" });

    assert.equal(calls[0]?.path, "/parties?q=ali&role=staff");
    assert.equal(calls[1]?.path, "/parties/p-1");
    assert.equal(calls[2]?.path, "/parties/p-1/link");
    assert.equal(calls[3]?.path, "/parties/p-1/roles");
    assert.equal(calls[4]?.path, "/parties/p-1/payment-details");
    assert.equal(
      calls[5]?.path,
      "/parties/p-1/payment-details/pd-1/deactivate",
    );
    assert.equal(calls[6]?.path, "/current-accounts?direction=business_owes");
    assert.equal(calls[7]?.path, "/current-accounts/p-1?from=2026-11-01");
  });
});

describe("createEntry JSON and multipart", () => {
  it("sends JSON to /entries when no file is provided", async () => {
    const { client, calls } = recordingClient({ id: "ent-1" });
    await client.createEntry({
      type: "out",
      category_id: "cat-1",
      amount: "50000",
      payment: {
        money_account_id: "acc-1",
        method: "cash",
        amount: "50000",
        paid_at: "2026-12-03T10:00:00.000Z",
      },
    });
    assert.equal(calls.length, 1);
    const [call] = calls;
    assert.ok(call);
    assert.equal(call.path, "/entries");
    assert.equal(call.init?.method, "POST");
    const contentType = new Headers(call.init?.headers).get("Content-Type");
    assert.ok(contentType?.includes("application/json"));
    const sent = JSON.parse(
      new TextDecoder().decode(call.init?.body as ArrayBuffer),
    );
    assert.equal(sent.type, "out");
    assert.equal(sent.amount, "50000");
    assert.equal(sent.payment.money_account_id, "acc-1");
  });

  it("sends multipart/form-data to /entries when a file is provided", async () => {
    const { client, calls } = recordingClient({ id: "ent-2" });
    const file = new File(["%PDF-1.7\nreceipt"], "deposit.pdf", {
      type: "application/pdf",
    });
    await client.createEntry({
      type: "in",
      category_id: "cat-in",
      amount: "25000",
      title: "Deposit slip",
      file,
      kind: "receipt",
      caption: "Bank slip",
      sha256: "a".repeat(64),
      payment: JSON.stringify({
        money_account_id: "acc-1",
        method: "cash",
        amount: "25000",
        paid_at: "2026-12-03T10:00:00.000Z",
      }),
    });
    assert.equal(calls.length, 1);
    const [call] = calls;
    assert.ok(call);
    assert.equal(call.path, "/entries");
    assert.equal(call.init?.method, "POST");
    const headers = new Headers(call.init?.headers);
    const contentType = headers.get("Content-Type") ?? "";
    assert.ok(
      contentType.startsWith("multipart/form-data;"),
      `expected multipart/form-data, got ${contentType}`,
    );
    const formData = await new Request("http://local.invalid/entries", {
      method: "POST",
      headers,
      body: call.init?.body,
    }).formData();
    assert.equal(formData.get("type"), "in");
    assert.equal(formData.get("category_id"), "cat-in");
    assert.equal(formData.get("amount"), "25000");
    assert.equal(formData.get("title"), "Deposit slip");
    assert.equal(formData.get("kind"), "receipt");
    assert.equal(formData.get("caption"), "Bank slip");
    assert.equal(formData.get("sha256"), "a".repeat(64));
    assert.deepEqual(JSON.parse(String(formData.get("payment"))), {
      money_account_id: "acc-1",
      method: "cash",
      amount: "25000",
      paid_at: "2026-12-03T10:00:00.000Z",
    });
    const uploaded = formData.get("file");
    assert.ok(uploaded instanceof File);
    assert.equal(uploaded.name, "deposit.pdf");
    assert.equal(await uploaded.text(), "%PDF-1.7\nreceipt");
  });

  it("sends item lines with receive_allocations in JSON createEntry", async () => {
    const { client, calls } = recordingClient({ id: "ent-3" });
    await client.createEntry({
      type: "out",
      category_id: "cat-1",
      amount: "100000",
      lines: [
        {
          item_id: "item-1",
          description: "Flour",
          quantity: 10,
          unit_price: 10000,
          total_price: 100000,
          receive_allocations: [{ location_id: "loc-1", quantity: 10 }],
        },
      ],
    });
    assert.equal(calls.length, 1);
    const sent = JSON.parse(
      new TextDecoder().decode(calls[0]?.init?.body as ArrayBuffer),
    );
    assert.deepEqual(sent.lines[0].receive_allocations, [
      { location_id: "loc-1", quantity: 10 },
    ]);
  });
});

describe("purchase linking paths", () => {
  it("corrects receive allocations with PUT /entries/:id/lines/:lineId/receive-allocations", async () => {
    const { client, calls } = recordingClient({ id: "ent-1" });
    await client.correctReceiveAllocations("ent-1", "line-1", {
      allocations: [{ location_id: "loc-2", quantity: 5 }],
    });
    assert.equal(calls.length, 1);
    assert.equal(
      calls[0]?.path,
      "/entries/ent-1/lines/line-1/receive-allocations",
    );
    assert.equal(calls[0]?.init?.method, "PUT");
    const body = JSON.parse(
      new TextDecoder().decode(calls[0]?.init?.body as ArrayBuffer),
    );
    assert.deepEqual(body, {
      allocations: [{ location_id: "loc-2", quantity: 5 }],
    });
  });

  it("lists unbilled receipts with GET /unbilled-receipts and query params", async () => {
    const { client, calls } = recordingClient({ items: [] });
    await client.listUnbilledReceipts({ site_id: "site-1", limit: 25 });
    assert.equal(calls.length, 1);
    assert.equal(calls[0]?.path, "/unbilled-receipts?site_id=site-1&limit=25");
    assert.equal(calls[0]?.init?.method, "GET");
  });

  it("lists, links, and unlinks receipt links for a bill line", async () => {
    const { client, calls } = recordingClient({ links: [] });
    await client.listReceiptLinks("ent-1", "line-1");
    await client.linkReceipts("ent-1", "line-1", {
      batch_ids: ["batch-1", "batch-2"],
    });
    await client.unlinkReceipt("ent-1", "line-1", "batch-1");
    assert.equal(calls.length, 3);
    assert.equal(calls[0]?.path, "/entries/ent-1/lines/line-1/receipt-links");
    assert.equal(calls[0]?.init?.method, "GET");
    assert.equal(calls[1]?.path, "/entries/ent-1/lines/line-1/receipt-links");
    assert.equal(calls[1]?.init?.method, "POST");
    assert.deepEqual(
      JSON.parse(new TextDecoder().decode(calls[1]?.init?.body as ArrayBuffer)),
      { batch_ids: ["batch-1", "batch-2"] },
    );
    assert.equal(
      calls[2]?.path,
      "/entries/ent-1/lines/line-1/receipt-links/batch-1",
    );
    assert.equal(calls[2]?.init?.method, "DELETE");
  });
});

describe("file downloads through the generated SDK", () => {
  it("fetches an expense file from /expenses/:id/file and returns its bytes as a Blob", async () => {
    const calls: RecordedCall[] = [];
    const client = new OpsApiClient(async (path, init) => {
      calls.push({ path, init });
      return new Response(new Uint8Array([1, 2, 3, 255]), {
        status: 200,
        headers: { "Content-Type": "application/pdf" },
      });
    });
    const blob = await client.downloadTransactionFile("abc");
    assert.ok(blob instanceof Blob);
    assert.deepEqual(
      new Uint8Array(await blob.arrayBuffer()),
      new Uint8Array([1, 2, 3, 255]),
    );
    assert.equal(calls.length, 1);
    const [call] = calls;
    assert.ok(call);
    assert.equal(call.path, "/expenses/abc/file");
    assert.equal(call.init?.method, "GET");
  });

  it("turns a 404 JSON error envelope into OpsApiError with status, code and request id", async () => {
    const client = new OpsApiClient(
      async () =>
        new Response(
          JSON.stringify({
            error: "expense_file_not_found",
            message: "expense has no file",
            requestId: "req-404",
          }),
          {
            status: 404,
            headers: { "Content-Type": "application/json" },
          },
        ),
    );
    await assert.rejects(client.downloadTransactionFile("missing"), (error) => {
      assert.ok(error instanceof OpsApiError);
      assert.equal(error.status, 404);
      assert.equal(apiErrorCode(error), "expense_file_not_found");
      assert.equal(error.requestId, "req-404");
      assert.equal(error.message, "expense has no file");
      return true;
    });
  });
});

const clientSourcePath = fileURLToPath(new URL("./client.ts", import.meta.url));

function parseClientSource(): ts.SourceFile {
  return ts.createSourceFile(
    clientSourcePath,
    readFileSync(clientSourcePath, "utf8"),
    ts.ScriptTarget.Latest,
    true,
    ts.ScriptKind.TS,
  );
}

function lineOf(sourceFile: ts.SourceFile, node: ts.Node): number {
  return (
    sourceFile.getLineAndCharacterOfPosition(node.getStart(sourceFile)).line + 1
  );
}

/** Walks every node of the file, calling visit for each. */
function walk(sourceFile: ts.SourceFile, visit: (node: ts.Node) => void) {
  const step = (node: ts.Node): void => {
    visit(node);
    ts.forEachChild(node, step);
  };
  ts.forEachChild(sourceFile, step);
}

describe("notification paths", () => {
  it("reads the member's own feed with GET and the paging query", async () => {
    const { client, calls } = recordingClient({
      items: [],
      total: 0,
      page: 2,
      page_size: 20,
      unread_count: 0,
    });
    await client.listMyNotifications({ page: 2, page_size: 20 });
    assert.equal(calls[0]?.path, "/me/notifications?page=2&page_size=20");
    assert.equal(calls[0]?.init?.method, "GET");
  });

  it("marks one notification read and every unread one with POST", async () => {
    const { client, calls } = recordingClient({
      id: "n-1",
      read_at: "2026-12-08T09:00:00Z",
    });
    await client.markMyNotificationRead("n-1");
    await client.markAllMyNotificationsRead();
    assert.equal(calls[0]?.path, "/me/notifications/n-1/read");
    assert.equal(calls[0]?.init?.method, "POST");
    assert.equal(calls[1]?.path, "/me/notifications/read-all");
    assert.equal(calls[1]?.init?.method, "POST");
  });
});

describe("cheque paths", () => {
  it("lists, reads, records and lists events of cheques over /cheques", async () => {
    const { client, calls } = recordingClient({
      items: [],
      page: 1,
      page_size: 50,
      total: 0,
    });
    await client.listCheques({
      direction: "issued",
      due_from: "2026-12-01",
      page: 1,
    });
    await client.getCheque("c-1");
    await client.createCheque({
      direction: "received",
      serial: "123",
      bank_code: "010",
      amount_minor_units: 10,
      issue_date: "2026-12-01",
      due_date: "2026-12-10",
    });
    await client.listChequeEvents("c-1");
    assert.equal(
      calls[0]?.path,
      "/cheques?direction=issued&due_from=2026-12-01&page=1",
    );
    assert.equal(calls[0]?.init?.method, "GET");
    assert.equal(calls[1]?.path, "/cheques/c-1");
    assert.equal(calls[2]?.path, "/cheques");
    assert.equal(calls[2]?.init?.method, "POST");
    assert.equal(calls[3]?.path, "/cheques/c-1/events");
    assert.equal(calls[3]?.init?.method, "GET");
  });

  it("downloads one cheque attachment file as a blob", async () => {
    const client = new OpsApiClient(
      async () => new Response(new Uint8Array([1, 2, 3]), { status: 200 }),
    );
    const blob = await client.downloadChequeAttachmentFile("c-1", "a-1");
    assert.ok(blob instanceof Blob);
    assert.deepEqual(
      Array.from(new Uint8Array(await blob.arrayBuffer())),
      [1, 2, 3],
    );
  });
});

describe("discrepancy paths", () => {
  it("lists and summarises discrepancies with GET and the query string", async () => {
    const { client, calls } = recordingClient({ items: [], total: 0 });
    await client.listDiscrepancies({ status: "open", page: 2 });
    await client.getDiscrepanciesSummary({ site_id: "s-1" });
    assert.equal(calls[0]?.path, "/discrepancies?status=open&page=2");
    assert.equal(calls[0]?.init?.method, "GET");
    assert.equal(calls[1]?.path, "/discrepancies/summary?site_id=s-1");
    assert.equal(calls[1]?.init?.method, "GET");
  });

  it("reads one discrepancy and its history with GET on /discrepancies/:id", async () => {
    const { client, calls } = recordingClient({ items: [] });
    await client.getDiscrepancy("d-1");
    await client.listDiscrepancyHistory("d-1");
    assert.equal(calls[0]?.path, "/discrepancies/d-1");
    assert.equal(calls[0]?.init?.method, "GET");
    assert.equal(calls[1]?.path, "/discrepancies/d-1/history");
    assert.equal(calls[1]?.init?.method, "GET");
  });

  it("updates a discrepancy with PATCH and writes resolve, dismiss and reassign with POST", async () => {
    const { client, calls } = recordingClient({ id: "d-1" });
    await client.updateDiscrepancy("d-1", { due_on: "2026-12-10" });
    await client.resolveDiscrepancy("d-1", {
      resolution_kind: "corrected",
      resolution_note: null,
    });
    await client.dismissDiscrepancy("d-1", { reason: "duplicate" });
    await client.reassignDiscrepancy("d-1", { assigned_role: "supervisor" });
    assert.equal(calls[0]?.path, "/discrepancies/d-1");
    assert.equal(calls[0]?.init?.method, "PATCH");
    assert.equal(calls[1]?.path, "/discrepancies/d-1/resolve");
    assert.equal(calls[1]?.init?.method, "POST");
    assert.equal(calls[2]?.path, "/discrepancies/d-1/dismiss");
    assert.equal(calls[2]?.init?.method, "POST");
    assert.equal(calls[3]?.path, "/discrepancies/d-1/reassign");
    assert.equal(calls[3]?.init?.method, "POST");
  });
});

describe("finance report paths", () => {
  it("reads P&L, cash, totals and their CSV exports", async () => {
    const { client, calls } = recordingClient({});
    await client.getProfitAndLossReport({ from: "2026-11-22", unit: "USD" });
    await client.exportProfitAndLossReportCsv({ from: "2026-11-22" });
    await client.getCashReport({ at: "2026-12-08" });
    await client.exportCashReportCsv({ at: "2026-12-08" });
    await client.getTotalsReport({ group_by: "site", unit: "TOMAN" });
    await client.exportTotalsReportCsv({ group_by: "nature" });
    assert.equal(
      calls[0]?.path,
      "/reports/profit-and-loss?from=2026-11-22&unit=USD",
    );
    assert.equal(
      calls[1]?.path,
      "/reports/profit-and-loss.csv?from=2026-11-22",
    );
    assert.equal(calls[2]?.path, "/reports/cash?at=2026-12-08");
    assert.equal(calls[3]?.path, "/reports/cash.csv?at=2026-12-08");
    assert.equal(calls[4]?.path, "/reports/totals?group_by=site&unit=TOMAN");
    assert.equal(calls[5]?.path, "/reports/totals.csv?group_by=nature");
  });
});

describe("assets paths", () => {
  it("lists, reads, creates, updates, moves, changes status, and scans assets", async () => {
    const { client, calls } = recordingClient({});
    await client.listAssets({ site_id: "s-1", status: "in_service", page: 2 });
    await client.scanAsset("AST-001");
    await client.getAsset("a-1");
    await client.createAsset({
      class_id: "c-1",
      code: "AST-001",
      name: "Fridge",
      site_id: "s-1",
      ownership: "owned",
      acquired_on: "2026-12-01",
      acquisition: "purchase",
    });
    await client.updateAsset("a-1", { name: "Updated Fridge", notes: null });
    await client.moveAsset("a-1", { to_site_id: "s-2", location_label: null });
    await client.changeAssetStatus("a-1", {
      to_status: "disposed",
      disposal_kind: "sale",
    });
    assert.equal(
      calls[0]?.path,
      "/assets?site_id=s-1&status=in_service&page=2",
    );
    assert.equal(calls[1]?.path, "/assets/scan?code=AST-001");
    assert.equal(calls[2]?.path, "/assets/a-1");
    assert.equal(calls[3]?.path, "/assets");
    assert.equal(calls[3]?.init?.method, "POST");
    assert.equal(calls[4]?.path, "/assets/a-1");
    assert.equal(calls[4]?.init?.method, "PATCH");
    assert.equal(calls[5]?.path, "/assets/a-1/move");
    assert.equal(calls[5]?.init?.method, "POST");
    assert.equal(calls[6]?.path, "/assets/a-1/status");
    assert.equal(calls[6]?.init?.method, "POST");
  });

  it("handles asset classes, drafts, reminders, links, history, and counts", async () => {
    const { client, calls } = recordingClient([]);
    await client.listAssetClasses(true);
    await client.createAssetClass({ name: "Freezers" });
    await client.updateAssetClass("cl-1", { useful_life_months: null });
    await client.listAssetDrafts();
    await client.completeAssetDraft("dr-1", { class_id: "cl-1" });
    await client.dismissAssetDraft("dr-1");
    await client.listAssetReminders(30);
    await client.listAssetLinks("a-1");
    await client.listAssetEvents("a-1");
    await client.listAssetRevisions("a-1");
    await client.listAssetCounts("s-1");
    await client.openAssetCount("s-1");
    await client.getAssetCount("cnt-1");
    await client.recordAssetCountLine("cnt-1", {
      asset_id: "a-1",
      result: "found",
    });
    await client.closeAssetCount("cnt-1");

    assert.equal(calls[0]?.path, "/assets/classes?include_inactive=true");
    assert.equal(calls[1]?.path, "/assets/classes");
    assert.equal(calls[1]?.init?.method, "POST");
    assert.equal(calls[2]?.path, "/assets/classes/cl-1");
    assert.equal(calls[2]?.init?.method, "PATCH");
    assert.equal(calls[3]?.path, "/assets/drafts");
    assert.equal(calls[4]?.path, "/assets/drafts/dr-1/complete");
    assert.equal(calls[5]?.path, "/assets/drafts/dr-1/dismiss");
    assert.equal(calls[6]?.path, "/assets/reminders?within_days=30");
    assert.equal(calls[7]?.path, "/assets/a-1/links");
    assert.equal(calls[8]?.path, "/assets/a-1/events");
    assert.equal(calls[9]?.path, "/assets/a-1/revisions");
    assert.equal(calls[10]?.path, "/assets/counts?site_id=s-1");
    assert.equal(calls[11]?.path, "/assets/counts");
    assert.equal(calls[11]?.init?.method, "POST");
    assert.equal(calls[12]?.path, "/assets/counts/cnt-1");
    assert.equal(calls[13]?.path, "/assets/counts/cnt-1/lines");
    assert.equal(calls[13]?.init?.method, "POST");
    assert.equal(calls[14]?.path, "/assets/counts/cnt-1/close");
    assert.equal(calls[14]?.init?.method, "POST");
  });
});

describe("money-domain party balances, credit allocations, and installments paths", () => {
  it("routes party balances, credit allocations, and installments through the generated SDK", async () => {
    const { client, calls } = recordingClient({ items: [] });

    await client.listPartyBalances();
    await client.listEntryCreditAllocations("entry-1");
    await client.createEntryCreditAllocation("entry-1", {
      target_entry_id: "entry-2",
      amount_minor_units: "50000",
    });
    await client.putEntryInstallments("entry-1", {
      installments: [
        {
          installment_no: 1,
          due_on: "2026-04-01",
          amount_minor_units: "100000",
        },
      ],
    });

    assert.equal(calls.length, 4);
    assert.equal(calls[0]?.path, "/expenses/party-balances");
    assert.equal(calls[0]?.init?.method, "GET");
    assert.equal(calls[1]?.path, "/entries/entry-1/credit-allocations");
    assert.equal(calls[1]?.init?.method, "GET");
    assert.equal(calls[2]?.path, "/entries/entry-1/credit-allocations");
    assert.equal(calls[2]?.init?.method, "POST");
    assert.equal(calls[3]?.path, "/entries/entry-1/installments");
    assert.equal(calls[3]?.init?.method, "PUT");
  });
});

describe("client.ts source guards", () => {
  it("passes a client property to every call of a named import from ./generated", () => {
    const sourceFile = parseClientSource();
    const generated = new Set<string>();
    for (const statement of sourceFile.statements) {
      if (!ts.isImportDeclaration(statement)) continue;
      if (
        !ts.isStringLiteral(statement.moduleSpecifier) ||
        statement.moduleSpecifier.text !== "./generated"
      )
        continue;
      const bindings = statement.importClause?.namedBindings;
      if (statement.importClause?.isTypeOnly || !bindings) continue;
      if (!ts.isNamedImports(bindings)) continue;
      for (const element of bindings.elements) generated.add(element.name.text);
    }
    assert.ok(generated.size > 0, "no named imports from ./generated found");

    let checked = 0;
    const missing: string[] = [];
    walk(sourceFile, (node) => {
      if (
        !ts.isCallExpression(node) ||
        !ts.isIdentifier(node.expression) ||
        !generated.has(node.expression.text)
      )
        return;
      checked += 1;
      const [first] = node.arguments;
      const hasClient =
        first !== undefined &&
        ts.isObjectLiteralExpression(first) &&
        first.properties.some(
          (property) =>
            (ts.isPropertyAssignment(property) ||
              ts.isShorthandPropertyAssignment(property)) &&
            ts.isIdentifier(property.name) &&
            property.name.text === "client",
        );
      if (!hasClient)
        missing.push(
          `${node.expression.text} at client.ts:${lineOf(sourceFile, node)}`,
        );
    });

    assert.ok(checked > 0, "no generated SDK calls found in client.ts");
    assert.deepEqual(
      missing,
      [],
      `generated SDK call without a client property: ${missing.join(", ")}`,
    );
  });

  it("calls this.request only inside the constructor", () => {
    const sourceFile = parseClientSource();
    const sites: ts.CallExpression[] = [];
    walk(sourceFile, (node) => {
      if (
        ts.isCallExpression(node) &&
        ts.isPropertyAccessExpression(node.expression) &&
        node.expression.expression.kind === ts.SyntaxKind.ThisKeyword &&
        node.expression.name.text === "request"
      )
        sites.push(node);
    });
    assert.ok(sites.length > 0, "no this.request( call found in client.ts");

    const outside = sites.filter((site) => {
      let current: ts.Node | undefined = site.parent;
      while (current && !ts.isConstructorDeclaration(current)) {
        current = current.parent;
      }
      return current === undefined;
    });
    assert.deepEqual(
      outside.map((site) => `client.ts:${lineOf(sourceFile, site)}`),
      [],
      "this.request( must appear only inside the constructor",
    );
  });
});
