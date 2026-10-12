"use client";

import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react";

type Role = "admin" | "manager" | "staff";
type OpsSession = {
  subject: string;
  label: string;
  role: Role;
  roles: Role[];
  permissions: string[];
};
type SessionResponse = {
  subject: string;
  roles: Role[];
  permissions: string[];
};

interface AuthContextValue {
  session: OpsSession | null;
  ready: boolean;
  authenticated: boolean;
  accessToken: string | null;
  login: (email: string, password: string) => Promise<void>;
  refreshSession: () => Promise<void>;
  requestOTP: (identifier: string) => Promise<void>;
  verifyOTP: (identifier: string, code: string) => Promise<void>;
  lock: () => void;
  request: (path: string, init?: RequestInit) => Promise<Response>;
  canManageCatalog: boolean;
  canManagePeople: boolean;
}

const API_BASE = (process.env.NEXT_PUBLIC_API_BASE_URL || "/api/v1").replace(
  /\/$/,
  "",
);
const AuthContext = createContext<AuthContextValue | null>(null);

async function readSession(token: string): Promise<SessionResponse> {
  const response = await fetch(`${API_BASE}/auth/session`, {
    headers: { Authorization: `Bearer ${token}` },
    credentials: "include",
  });
  if (!response.ok) throw new Error("Unable to read session");
  return response.json() as Promise<SessionResponse>;
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<OpsSession | null>(null);
  const [accessToken, setAccessToken] = useState<string | null>(null);
  const [ready, setReady] = useState(false);

  const acceptToken = useCallback(async (token: string) => {
    const result = await readSession(token);
    const roles = result.roles ?? [];
    const role = roles.includes("admin")
      ? "admin"
      : roles.includes("manager")
        ? "manager"
        : "staff";
    setAccessToken(token);
    setSession({
      subject: result.subject,
      label: result.subject,
      role,
      roles,
      permissions: result.permissions ?? [],
    });
  }, []);

  const refreshSession = useCallback(async () => {
    const response = await fetch(`${API_BASE}/auth/refresh`, {
      method: "POST",
      credentials: "include",
    });
    if (!response.ok) throw new Error("Session refresh failed");
    const result = (await response.json()) as { access_token?: string };
    if (!result.access_token)
      throw new Error(
        "Authentication response did not contain an access token",
      );
    await acceptToken(result.access_token);
  }, [acceptToken]);

  useEffect(() => {
    let active = true;
    void refreshSession()
      .catch(() => undefined)
      .finally(() => {
        if (active) setReady(true);
      });
    return () => {
      active = false;
    };
  }, [refreshSession]);

  const login = useCallback(
    async (email: string, password: string) => {
      const response = await fetch(`${API_BASE}/auth/login`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        credentials: "include",
        body: JSON.stringify({ email, password }),
      });
      if (!response.ok) throw new Error("Email or password was not accepted");
      const result = (await response.json()) as { access_token?: string };
      if (!result.access_token)
        throw new Error(
          "Authentication response did not contain an access token",
        );
      await acceptToken(result.access_token);
    },
    [acceptToken],
  );

  const requestOTP = useCallback(async (identifier: string) => {
    const response = await fetch(`${API_BASE}/auth/otp/request`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      credentials: "include",
      body: JSON.stringify({ identifier, channel: "mobile" }),
    });
    if (!response.ok)
      throw new Error("Orbit Auth did not accept the phone number");
  }, []);

  const verifyOTP = useCallback(
    async (identifier: string, code: string) => {
      const response = await fetch(`${API_BASE}/auth/otp/verify`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        credentials: "include",
        body: JSON.stringify({ identifier, channel: "mobile", code }),
      });
      if (!response.ok)
        throw new Error("Orbit Auth did not accept the verification code");
      const result = (await response.json()) as { access_token?: string };
      if (!result.access_token)
        throw new Error(
          "Authentication response did not contain an access token",
        );
      await acceptToken(result.access_token);
    },
    [acceptToken],
  );

  const lock = useCallback(() => {
    void fetch(`${API_BASE}/auth/logout`, {
      method: "POST",
      credentials: "include",
    });
    setAccessToken(null);
    setSession(null);
  }, []);

  const request = useCallback(
    async (path: string, init: RequestInit = {}) => {
      const url = `${API_BASE}${path.startsWith("/") ? path : `/${path}`}`;
      const send = (token: string | null) => {
        const headers = new Headers(init.headers);
        if (token) headers.set("Authorization", `Bearer ${token}`);
        return fetch(url, { ...init, headers, credentials: "include" });
      };
      let response = await send(accessToken);
      if (response.status === 401 && !path.includes("/auth/")) {
        const refresh = await fetch(`${API_BASE}/auth/refresh`, {
          method: "POST",
          credentials: "include",
        });
        if (refresh.ok) {
          const result = (await refresh.json()) as { access_token?: string };
          if (result.access_token) {
            await acceptToken(result.access_token);
            response = await send(result.access_token);
          }
        } else {
          setAccessToken(null);
          setSession(null);
        }
      }
      return response;
    },
    [accessToken, acceptToken],
  );

  const canManageCatalog = session?.roles.includes("admin") ?? false;
  const canManagePeople =
    session?.roles.some((role) => role === "admin" || role === "manager") ??
    false;
  const value = useMemo(
    () => ({
      session,
      ready,
      authenticated: Boolean(accessToken),
      accessToken,
      login,
      refreshSession,
      requestOTP,
      verifyOTP,
      lock,
      request,
      canManageCatalog,
      canManagePeople,
    }),
    [
      session,
      ready,
      accessToken,
      login,
      refreshSession,
      requestOTP,
      verifyOTP,
      lock,
      request,
      canManageCatalog,
      canManagePeople,
    ],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used within AuthProvider");
  return ctx;
}
