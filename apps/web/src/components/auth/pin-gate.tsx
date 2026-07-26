"use client";

import { Button } from "@manovaspace/ui";
import { type ReactNode, useState } from "react";

import { useAuth } from "@/components/auth/auth-provider";

const fieldClass =
  "mt-1 w-full rounded-md border px-3 py-2 text-center text-2xl tracking-[0.4em] outline-none";
const fieldStyle = {
  borderColor: "var(--fryto-steel)",
  color: "var(--fryto-charcoal)",
  background: "var(--fryto-white)",
} as const;

export function PinGate({ children }: { children: ReactNode }) {
  const { session, ready, unlock } = useAuth();
  const [pin, setPin] = useState("");
  const [error, setError] = useState<string | null>(null);

  if (!ready) {
    return (
      <main className="fryto-ops mx-auto flex min-h-dvh w-full max-w-lg items-center px-4">
        <p style={{ color: "var(--fryto-steel)" }}>Loading…</p>
      </main>
    );
  }

  if (session) {
    return children;
  }

  return (
    <main className="fryto-ops mx-auto flex min-h-dvh w-full max-w-lg flex-col justify-center px-4 py-8">
      <p
        className="text-sm font-semibold tracking-wide uppercase"
        style={{ color: "var(--fryto-anabi)" }}
      >
        Fryto Ops
      </p>
      <h1
        className="mt-2 text-3xl font-bold"
        style={{ color: "var(--fryto-charcoal)" }}
      >
        Enter PIN
      </h1>
      <p className="mt-2 text-sm" style={{ color: "var(--fryto-steel)" }}>
        Local demo gate only — not real security. Manager <code>1111</code>,
        Staff <code>2222</code>.
      </p>
      <form
        className="mt-8 space-y-4"
        onSubmit={(e) => {
          e.preventDefault();
          if (!unlock(pin)) {
            setError("Wrong PIN");
            setPin("");
            return;
          }
          setError(null);
        }}
      >
        <label
          className="block text-sm font-medium"
          style={{ color: "var(--fryto-charcoal)" }}
        >
          PIN
          <input
            className={fieldClass}
            style={fieldStyle}
            type="password"
            inputMode="numeric"
            autoComplete="one-time-code"
            maxLength={8}
            value={pin}
            onChange={(e) => {
              setPin(e.target.value.replace(/\D/g, ""));
              setError(null);
            }}
          />
        </label>
        {error ? (
          <p
            className="text-sm"
            style={{ color: "var(--fryto-anabi)" }}
            role="alert"
          >
            {error}
          </p>
        ) : null}
        <Button type="submit" className="w-full">
          Unlock
        </Button>
      </form>
    </main>
  );
}
