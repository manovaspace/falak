"use client";

import { DEMO_PERSONAS } from "@fryto/ops-core";
import type { ReactNode } from "react";

import { useAuth } from "@/components/auth/auth-provider";
import { PersonaCard } from "@/components/auth/persona-card";
import { useT } from "@/components/i18n/locale-provider";

export function PersonaGate({ children }: { children: ReactNode }) {
  const { session, ready, unlockPersona } = useAuth();
  const t = useT();
  const leadPersona = DEMO_PERSONAS[0];
  const otherPersonas = DEMO_PERSONAS.slice(1);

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
      <div className="mt-8 space-y-3">
        {leadPersona ? (
          <PersonaCard
            persona={leadPersona}
            onSelect={(persona) => unlockPersona(persona.id)}
            wide
          />
        ) : null}
        <div className="grid grid-cols-2 gap-3">
          {otherPersonas.map((persona) => (
            <PersonaCard
              key={persona.id}
              persona={persona}
              onSelect={(nextPersona) => unlockPersona(nextPersona.id)}
            />
          ))}
        </div>
      </div>
    </main>
  );
}
