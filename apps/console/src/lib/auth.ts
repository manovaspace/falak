"use client";

import { useEffect, useState } from "react";

export interface StaffSession {
  subject: string;
  name?: string;
  email?: string;
  isStaff: boolean;
  token: string;
}

const TOKEN_KEY = "falak_staff_token";

export function getStoredStaffToken(): string | null {
  if (typeof window === "undefined") return null;
  try {
    const local = localStorage.getItem(TOKEN_KEY);
    if (local) return local;

    // Cookie fallback
    const match = document.cookie.match(
      new RegExp(`(^| )${TOKEN_KEY}=([^;]+)`),
    );
    if (match?.[2]) return match[2];
  } catch {}
  return process.env.NEXT_PUBLIC_STAFF_DEV_TOKEN || null;
}

export function setStoredStaffToken(token: string) {
  if (typeof window === "undefined") return;
  try {
    localStorage.setItem(TOKEN_KEY, token);
    // biome-ignore lint/suspicious/noDocumentCookie: cookie persistence for staff session
    document.cookie = `${TOKEN_KEY}=${token}; path=/; max-age=86400; SameSite=Lax`;
  } catch {}
}

export function clearStoredStaffToken() {
  if (typeof window === "undefined") return;
  try {
    localStorage.removeItem(TOKEN_KEY);
    // biome-ignore lint/suspicious/noDocumentCookie: cookie persistence for staff session
    document.cookie = `${TOKEN_KEY}=; path=/; max-age=0; SameSite=Lax`;
  } catch {}
}

interface JwtPayload {
  sub?: string;
  name?: string;
  preferred_username?: string;
  email?: string;
  realm_access?: { roles?: string[] };
}

export function parseJwtPayload(token: string): JwtPayload | null {
  try {
    const base64Url = token.split(".")[1];
    if (!base64Url) return null;
    const base64 = base64Url.replace(/-/g, "+").replace(/_/g, "/");
    const jsonPayload = decodeURIComponent(
      atob(base64)
        .split("")
        .map((c) => `%${(`00${c.charCodeAt(0).toString(16)}`).slice(-2)}`)
        .join(""),
    );
    return JSON.parse(jsonPayload);
  } catch {
    return null;
  }
}

export function parseStaffSession(token: string): StaffSession | null {
  const payload = parseJwtPayload(token);
  if (!payload?.sub) return null;

  const roles = payload.realm_access?.roles || [];
  const isStaff = roles.includes("staff");

  return {
    subject: payload.sub,
    name: payload.name || payload.preferred_username || payload.sub,
    email: payload.email,
    isStaff,
    token,
  };
}

export function useStaffSession() {
  const [session, setSession] = useState<StaffSession | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const token = getStoredStaffToken();
    if (token) {
      const parsed = parseStaffSession(token);
      setSession(parsed);
    } else {
      setSession(null);
    }
    setLoading(false);
  }, []);

  const loginWithToken = (token: string) => {
    setStoredStaffToken(token);
    setSession(parseStaffSession(token));
  };

  const logout = () => {
    clearStoredStaffToken();
    setSession(null);
  };

  return { session, loading, loginWithToken, logout };
}
