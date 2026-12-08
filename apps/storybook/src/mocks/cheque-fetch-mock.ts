import type { Cheque, ChequeEvent } from "@falak/core/api/generated";
import type { FalakMockOptions } from "./fetch-mock";

const BASE_PATH = "/api/v1/cheques";

export const CHEQUE_ISSUED_REGISTERED_ID =
  "c0000000-0000-4000-8000-000000000001";
export const CHEQUE_ISSUED_BOUNCED_ID = "c0000000-0000-4000-8000-000000000002";
export const CHEQUE_RECEIVED_CONFIRMED_ID =
  "c0000000-0000-4000-8000-000000000003";
export const CHEQUE_RECEIVED_DRAFTED_ID =
  "c0000000-0000-4000-8000-000000000004";

const BASE_CHEQUE: Cheque = {
  allowed_actions: [],
  id: "",
  direction: "issued",
  purpose: "payment",
  serial: "",
  bank_code: "010",
  amount_minor_units: 0,
  currency: "IRT",
  issue_date: "2026-11-20",
  due_date: "2026-12-20",
  status: "registered",
  status_at: "2026-11-20T08:00:00Z",
  extras: {},
  version: 1,
  created_by_subject: "mock-subject",
  created_at: "2026-11-20T08:00:00Z",
  updated_at: "2026-11-20T08:00:00Z",
  attachments: [],
};

const CHEQUES: Cheque[] = [
  {
    ...BASE_CHEQUE,
    id: CHEQUE_ISSUED_REGISTERED_ID,
    serial: "100201",
    payee_party_name: "Sample Supplier",
    money_account_label: "Main current account",
    money_account_id: "66666666-6666-4666-8666-666666666601",
    amount_minor_units: 250000000,
    sayad_id: "1234567890123456",
    sayad_registered_at: "2026-11-21T08:00:00Z",
    status: "delivered",
    allowed_actions: ["clear", "bounce", "return"],
  },
  {
    ...BASE_CHEQUE,
    id: CHEQUE_ISSUED_BOUNCED_ID,
    serial: "100202",
    payee_party_name: "Sample Landlord",
    money_account_label: "Main current account",
    amount_minor_units: 80000000,
    due_date: "2026-12-01",
    status: "bounced",
    bounce_reason: "Insufficient funds",
    bounced_on: "2026-12-01",
    discrepancy_id: "99999999-9999-4999-8999-999999999901",
    allowed_actions: ["return"],
  },
  {
    ...BASE_CHEQUE,
    id: CHEQUE_RECEIVED_CONFIRMED_ID,
    direction: "received",
    serial: "550010",
    bank_code: "054",
    drawer_party_name: "Sample Customer",
    money_account_label: "Deposit account",
    amount_minor_units: 120000000,
    status: "confirmed",
    allowed_actions: ["deposit", "transfer", "return"],
  },
  {
    ...BASE_CHEQUE,
    id: CHEQUE_RECEIVED_DRAFTED_ID,
    direction: "received",
    serial: "550011",
    bank_code: "054",
    amount_minor_units: 30000000,
    due_date: "2027-01-15",
    status: "received",
    allowed_actions: [],
  },
];

function eventsFor(cheque: Cheque): ChequeEvent[] {
  return [
    {
      id: `${cheque.id}-e1`,
      cheque_id: cheque.id,
      kind: "created",
      occurred_at: cheque.created_at,
      actor_subject: "mock-subject",
      actor_name: "Mock user",
      to_status: "registered",
      created_at: cheque.created_at,
    },
    {
      id: `${cheque.id}-e2`,
      cheque_id: cheque.id,
      kind: "deliver",
      occurred_at: "2026-11-22T09:30:00Z",
      actor_subject: "mock-subject",
      actor_name: "Mock user",
      from_status: "registered",
      to_status: cheque.status,
      created_at: "2026-11-22T09:30:00Z",
    },
  ];
}

let seededFor: FalakMockOptions | null = null;
let cheques: Cheque[] = [];

function ensureSeeded(config: FalakMockOptions) {
  if (seededFor === config) return;
  seededFor = config;
  cheques = structuredClone(CHEQUES);
}

function json(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

function error(status: number, code: string): Response {
  return json({ statusCode: status, error: code, message: code }, status);
}

function listCheques(url: URL, config: FalakMockOptions): Response {
  if (config.mode === "error") return error(500, "internal_error");
  if (config.mode === "empty") {
    return json({ items: [], page: 1, page_size: 50, total: 0 });
  }
  const direction = url.searchParams.get("direction");
  const status = url.searchParams.get("status");
  const items = cheques.filter(
    (cheque) =>
      (!direction || cheque.direction === direction) &&
      (!status || cheque.status === status),
  );
  return json({ items, page: 1, page_size: 50, total: items.length });
}

export function handleChequeRequest(
  url: URL,
  init: RequestInit | undefined,
  config: FalakMockOptions,
): Response {
  ensureSeeded(config);
  const method = (init?.method ?? "GET").toUpperCase();
  const parts = url.pathname.slice(BASE_PATH.length).split("/").filter(Boolean);

  if (parts.length === 0 && method === "GET") return listCheques(url, config);
  if (parts.length === 0 && method === "POST") {
    const body = JSON.parse(String(init?.body ?? "{}")) as Partial<Cheque>;
    const created: Cheque = {
      ...BASE_CHEQUE,
      id: crypto.randomUUID(),
      direction: "received",
      serial: body.serial ?? "",
      bank_code: body.bank_code ?? "",
      amount_minor_units: body.amount_minor_units ?? 0,
      status: "received",
      allowed_actions: ["deposit", "transfer", "return"],
    };
    cheques = [created, ...cheques];
    return json(created, 201);
  }

  const [id, sub] = parts;
  const cheque = cheques.find((row) => row.id === id);
  if (!id || !cheque) return error(404, "cheque_not_found");
  if (parts.length === 1 && method === "GET") return json(cheque);
  if (sub === "events" && method === "GET") {
    return json({ items: eventsFor(cheque) });
  }
  return error(404, "not_found");
}
