import {
  callbackUri,
  decideCallback,
  expireCookie,
  failedResponse,
  homeResponse,
  idTokenNonceMatches,
  isSecureRequest,
  loadDiscovery,
  type OidcConfig,
  oidcConfig,
  parseTxCookie,
  postTokenRequest,
  readCookie,
  SESSION_COOKIE,
  SESSION_MAX_AGE_SECONDS,
  serializeCookie,
  sessionFromTokens,
  TX_COOKIE,
} from "@/lib/oidc";

export const runtime = "nodejs";
export const dynamic = "force-dynamic";

export async function GET(request: Request) {
  const url = new URL(request.url);
  const secure = isSecureRequest(request);
  const clearTx = expireCookie(TX_COOKIE, secure);

  const tx = parseTxCookie(
    readCookie(request.headers.get("cookie"), TX_COOKIE),
  );
  const decision = decideCallback(
    {
      code: url.searchParams.get("code"),
      state: url.searchParams.get("state"),
      error: url.searchParams.get("error"),
    },
    tx,
  );
  if (!decision.ok) return failedResponse(request, [clearTx]);

  let config: OidcConfig;
  try {
    config = oidcConfig();
  } catch {
    return failedResponse(request, [clearTx]);
  }

  const discovery = await loadDiscovery(config.issuer);
  if (!discovery) return failedResponse(request, [clearTx]);

  const tokens = await postTokenRequest(
    discovery.tokenEndpoint,
    new URLSearchParams({
      grant_type: "authorization_code",
      code: decision.code,
      redirect_uri: callbackUri(request),
      client_id: config.clientId,
      code_verifier: decision.tx.verifier,
    }),
  );
  if (!tokens) return failedResponse(request, [clearTx]);

  // The openid scope always returns an id_token; a response without one
  // cannot prove the nonce, so it fails.
  if (
    tokens.idToken === undefined ||
    !idTokenNonceMatches(tokens.idToken, decision.tx.nonce)
  ) {
    return failedResponse(request, [clearTx]);
  }

  const session = sessionFromTokens(tokens, Date.now(), null);
  return homeResponse(request, [
    serializeCookie(SESSION_COOKIE, JSON.stringify(session), {
      maxAgeSeconds: SESSION_MAX_AGE_SECONDS,
      secure,
    }),
    clearTx,
  ]);
}
