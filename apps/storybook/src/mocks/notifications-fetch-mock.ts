function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json" },
  });
}

// Fixed feed for the shell bell in stories: one unread discrepancy, one read access request.
const ITEMS = [
  {
    id: "00000000-0000-4000-8000-00000000a001",
    org_id: "00000000-0000-4000-8000-0000000000f1",
    recipient_subject: "sb-user",
    kind: "discrepancy_assigned",
    title_key: "notifications.discrepancy.assigned",
    params: {},
    link: {
      module: "discrepancies",
      type: "discrepancy",
      id: "00000000-0000-4000-8000-00000000d001",
    },
    dedup_key: null,
    read_at: null,
    created_at: "2026-12-07T08:00:00Z",
  },
  {
    id: "00000000-0000-4000-8000-00000000a002",
    org_id: "00000000-0000-4000-8000-0000000000f1",
    recipient_subject: "sb-user",
    kind: "access_request",
    title_key: "notifications.access_request.requested",
    params: {},
    link: null,
    dedup_key: null,
    read_at: "2026-12-06T10:00:00Z",
    created_at: "2026-12-06T09:30:00Z",
  },
];

/** Answers the `/api/v1/me/notifications` endpoints. Returns null for any other path. */
export function handleNotificationRequest(
  url: URL,
  method: string,
): Response | null {
  const path = url.pathname;
  if (path === "/api/v1/me/notifications" && method === "GET") {
    return jsonResponse({
      items: ITEMS,
      page: 1,
      page_size: 20,
      total: ITEMS.length,
      unread_count: ITEMS.filter((item) => item.read_at === null).length,
    });
  }
  if (path === "/api/v1/me/notifications/read-all" && method === "POST") {
    return jsonResponse({ updated: 1 });
  }
  const read = path.match(/^\/api\/v1\/me\/notifications\/([^/]+)\/read$/);
  if (read && method === "POST") {
    const item = ITEMS.find((candidate) => candidate.id === read[1]);
    return item
      ? jsonResponse({ ...item, read_at: "2026-12-08T09:00:00Z" })
      : jsonResponse({ error: "not_found" }, 404);
  }
  return null;
}
