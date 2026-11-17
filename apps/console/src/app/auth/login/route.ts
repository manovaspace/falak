import {
  buildAuthorizeUrl,
  callbackUri,
  failedResponse,
  isSecureRequest,
  loadDiscovery,
  type OidcConfig,
  oidcConfig,
  pkceChallenge,
  randomToken,
  redirectResponse,
  serializeCookie,
  TX_COOKIE,
  TX_MAX_AGE_SECONDS,
  type TxCookie,
} from "@/lib/oidc";

export const runtime = "nodejs";
export const dynamic = "force-dynamic";

export async function GET(request: Request) {
  const secure = isSecureRequest(request);

  let config: OidcConfig;
  try {
    config = oidcConfig();
  } catch (error) {
    console.error(error instanceof Error ? error.message : "OIDC config error");
    return failedResponse(request);
  }

  const discovery = await loadDiscovery(config.issuer);
  if (!discovery) return failedResponse(request);

  const tx: TxCookie = {
    state: randomToken(16),
    nonce: randomToken(16),
    verifier: randomToken(48),
  };
  const codeChallenge = await pkceChallenge(tx.verifier);

  const location = buildAuthorizeUrl(discovery.authorizationEndpoint, {
    clientId: config.clientId,
    redirectUri: callbackUri(request),
    state: tx.state,
    nonce: tx.nonce,
    codeChallenge,
  });

  return redirectResponse(location, [
    serializeCookie(TX_COOKIE, JSON.stringify(tx), {
      maxAgeSeconds: TX_MAX_AGE_SECONDS,
      secure,
    }),
  ]);
}
