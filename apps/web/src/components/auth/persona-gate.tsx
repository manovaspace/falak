"use client";

import { DEMO_PERSONAS } from "@fryto/ops-core";
import { Button } from "@manovaspace/ui";
import { type ReactNode, useState } from "react";

import { useAuth } from "@/components/auth/auth-provider";
import { useT } from "@/components/i18n/locale-provider";

const fieldClass =
  "mt-1 w-full rounded-md border px-3 py-2 text-base outline-none";
const fieldStyle = {
  borderColor: "var(--fryto-steel)",
  color: "var(--fryto-charcoal)",
  background: "var(--fryto-white)",
} as const;

export function PersonaGate({ children }: { children: ReactNode }) {
  const { session, ready, unlockPersona } = useAuth();
  const t = useT();
  const [personaId, setPersonaId] = useState(DEMO_PERSONAS[0]?.id ?? "");

  if (!ready) {
    return (
      <main className="fryto-ops mx-auto flex min-h-dvh w-full max-w-lg items-center px-4">
        <p style={{ color: "var(--fryto-steel)" }}>{t("common.loading")}</p>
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
        {t("login.brand")}
      </p>
      <h1
        className="mt-2 text-3xl font-bold"
        style={{ color: "var(--fryto-charcoal)" }}
      >
        {t("login.title")}
      </h1>
      <p className="mt-2 text-sm" style={{ color: "var(--fryto-steel)" }}>
        {t("login.hint")}
      </p>
      <form
        className="mt-8 space-y-4"
        onSubmit={(e) => {
          e.preventDefault();
          unlockPersona(personaId);
        }}
      >
        <label
          className="block text-sm font-medium"
          style={{ color: "var(--fryto-charcoal)" }}
        >
          {t("login.label")}
          <select
            className={fieldClass}
            style={fieldStyle}
            value={personaId}
            onChange={(e) => setPersonaId(e.target.value)}
          >
            {DEMO_PERSONAS.map((persona) => (
              <option key={persona.id} value={persona.id}>
                {persona.name}
              </option>
            ))}
          </select>
        </label>
        <Button type="submit" className="w-full">
          {t("login.continue")}
        </Button>
      </form>
    </main>
  );
}
