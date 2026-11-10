import { client } from "@falak/core/api/generated/client";
import { getStoredStaffToken } from "./auth";

// Configure hey-api client baseUrl
client.setConfig({
  baseUrl: "",
});

// Attach staff bearer token on outgoing requests
client.interceptors.request.use((request: Request) => {
  const token = getStoredStaffToken();
  if (token) {
    request.headers.set("Authorization", `Bearer ${token}`);
  }
  return request;
});

export * from "@falak/core/api/generated";
export { client };
