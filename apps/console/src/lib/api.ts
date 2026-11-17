import { client } from "@falak/core/api/generated/client";

// Every request goes to the same-origin proxy, which attaches the staff access
// token from the httpOnly session cookie. Generated paths start with /api/v1,
// so the browser calls /api-proxy/api/v1/... and the proxy forwards to the API.
export const API_PROXY_BASE_URL = "/api-proxy";

client.setConfig({
  baseUrl: API_PROXY_BASE_URL,
});

export * from "@falak/core/api/generated";
export { client };
