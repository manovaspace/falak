import {
  expireCookie,
  HOME_PATH,
  isSecureRequest,
  redirectResponse,
  SESSION_COOKIE,
  TX_COOKIE,
} from "@/lib/oidc";

export const runtime = "nodejs";
export const dynamic = "force-dynamic";

export async function POST(request: Request) {
  const secure = isSecureRequest(request);
  return redirectResponse(
    new URL(HOME_PATH, request.url).toString(),
    [expireCookie(SESSION_COOKIE, secure), expireCookie(TX_COOKIE, secure)],
    303,
  );
}
