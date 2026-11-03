import { cookies } from "next/headers";
import type { NextRequest } from "next/server";
import {
  apiOrigin,
  handleOrgSwitch,
  REFRESH_COOKIE,
} from "../../../../../lib/org-session";

export const dynamic = "force-dynamic";

/**
 * Same-origin organization switch. The refresh cookie is scoped to `/api/v1`,
 * so this handler lives under the same path and is the only place that may
 * read it. The response carries the new access token and never the refresh
 * token.
 */
export async function POST(request: NextRequest) {
  let body: unknown = null;
  try {
    body = await request.json();
  } catch {}

  const orgId =
    typeof body === "object" && body !== null
      ? (body as { org_id?: unknown }).org_id
      : undefined;

  const cookieStore = await cookies();
  const outcome = await handleOrgSwitch({
    orgId,
    refreshToken: cookieStore.get(REFRESH_COOKIE)?.value ?? null,
    fetchImpl: fetch,
    apiBase: apiOrigin(),
    secure: request.nextUrl.protocol === "https:",
  });

  if (outcome.cookie) {
    cookieStore.set(
      outcome.cookie.name,
      outcome.cookie.value,
      outcome.cookie.options,
    );
  }

  return Response.json(outcome.body, {
    status: outcome.status,
    headers: { "Cache-Control": "no-store" },
  });
}
