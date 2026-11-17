import {
  API_TIMEOUT_MS,
  apiOrigin,
  forwardedHeaders,
  refreshSession,
  upstreamUrl,
} from "@/lib/api-proxy";
import {
  expireCookie,
  isSecureRequest,
  isSessionExpired,
  jsonResponse,
  parseSessionCookie,
  readCookie,
  SESSION_COOKIE,
  SESSION_MAX_AGE_SECONDS,
  serializeCookie,
} from "@/lib/oidc";

export const runtime = "nodejs";
export const dynamic = "force-dynamic";

async function proxy(request: Request): Promise<Response> {
  const url = new URL(request.url);
  const secure = isSecureRequest(request);
  const clear = expireCookie(SESSION_COOKIE, secure);

  const target = upstreamUrl(apiOrigin(), url.pathname, url.search);
  if (target === null) return jsonResponse(400, { error: "invalid_path" });

  const raw = readCookie(request.headers.get("cookie"), SESSION_COOKIE);
  if (raw === null) return jsonResponse(401, { error: "unauthenticated" });
  let session = parseSessionCookie(raw);
  if (!session) {
    return jsonResponse(401, { error: "unauthenticated" }, [clear]);
  }

  const cookies: string[] = [];
  const now = Date.now();
  if (isSessionExpired(session, now)) {
    const refreshed = await refreshSession(session, now);
    if (!refreshed) {
      return jsonResponse(401, { error: "unauthenticated" }, [clear]);
    }
    session = refreshed;
    cookies.push(
      serializeCookie(SESSION_COOKIE, JSON.stringify(session), {
        maxAgeSeconds: SESSION_MAX_AGE_SECONDS,
        secure,
      }),
    );
  }

  // The body streams through unread, so multipart form fields such as
  // idempotency_key reach the API unchanged.
  const init: RequestInit & { duplex: "half" } = {
    method: request.method,
    headers: forwardedHeaders(request.headers, session.accessToken),
    body: request.body,
    duplex: "half",
    redirect: "manual",
    cache: "no-store",
    signal: AbortSignal.timeout(API_TIMEOUT_MS),
  };

  let upstream: Response;
  try {
    upstream = await fetch(target, init);
  } catch {
    return jsonResponse(502, { error: "upstream_unavailable" }, cookies);
  }

  const headers = new Headers({ "cache-control": "no-store" });
  const contentType = upstream.headers.get("content-type");
  if (contentType) headers.set("content-type", contentType);
  for (const cookie of cookies) headers.append("Set-Cookie", cookie);
  return new Response(upstream.body, { status: upstream.status, headers });
}

export async function GET(request: Request) {
  return proxy(request);
}

export async function POST(request: Request) {
  return proxy(request);
}

export async function PUT(request: Request) {
  return proxy(request);
}

export async function PATCH(request: Request) {
  return proxy(request);
}

export async function DELETE(request: Request) {
  return proxy(request);
}
