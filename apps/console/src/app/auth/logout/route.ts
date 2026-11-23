import {
  expireCookie,
  HOME_PATH,
  isSecureRequest,
  publicUrl,
  redirectResponse,
  SESSION_COOKIE,
  TX_COOKIE,
} from "@/lib/oidc";

export const runtime = "nodejs";
export const dynamic = "force-dynamic";

export async function POST(request: Request) {
  const secure = isSecureRequest(request);
  return redirectResponse(
    publicUrl(request, HOME_PATH),
    [expireCookie(SESSION_COOKIE, secure), expireCookie(TX_COOKIE, secure)],
    303,
  );
}
