"use client";

import { useEffect, useState } from "react";

// Signed-in staff identity from GET /auth/session. The access token never
// reaches the browser; the API proxy attaches it on the server.
export interface StaffSession {
  subject: string;
  name: string | null;
  email: string | null;
  isStaff: boolean;
}

// Validates the /auth/session body. Never throws.
export function parseSessionBody(json: unknown): StaffSession | null {
  if (typeof json !== "object" || json === null) return null;
  const body = json as Record<string, unknown>;
  if (body.authenticated !== true) return null;
  if (typeof body.subject !== "string" || body.subject === "") return null;
  if (typeof body.isStaff !== "boolean") return null;
  return {
    subject: body.subject,
    name: typeof body.name === "string" ? body.name : null,
    email: typeof body.email === "string" ? body.email : null,
    isStaff: body.isStaff,
  };
}

async function requestStaffSession(): Promise<StaffSession | null> {
  try {
    const response = await fetch("/auth/session", {
      headers: { accept: "application/json" },
      cache: "no-store",
    });
    // 401 means signed out.
    if (!response.ok) return null;
    return parseSessionBody(await response.json());
  } catch {
    return null;
  }
}

let inFlight: Promise<StaffSession | null> | null = null;

// The gate and the header mount together. They share one request, so a
// refresh-token exchange never runs twice for the same page load.
export function fetchStaffSession(): Promise<StaffSession | null> {
  if (!inFlight) {
    inFlight = requestStaffSession().finally(() => {
      inFlight = null;
    });
  }
  return inFlight;
}

export function useStaffSession() {
  const [session, setSession] = useState<StaffSession | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let active = true;
    fetchStaffSession().then((next) => {
      if (!active) return;
      setSession(next);
      setLoading(false);
    });
    return () => {
      active = false;
    };
  }, []);

  const logout = async () => {
    try {
      await fetch("/auth/logout", { method: "POST", redirect: "manual" });
    } catch {
      // Reload anyway; the next session check decides what is shown.
    }
    window.location.assign("/");
  };

  return { session, loading, logout };
}
