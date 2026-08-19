"use client";

import { type DemoPersona, findPersonaAvatar } from "@fryto/ops-core";
import Image from "next/image";

import { useT } from "@/components/i18n/locale-provider";

type PersonaCardProps = {
  persona: DemoPersona;
  isActive?: boolean;
  onSelect: (persona: DemoPersona) => void;
  activeLabel?: string;
  wide?: boolean;
};

export function PersonaCard({
  persona,
  isActive = false,
  onSelect,
  activeLabel,
  wide = false,
}: PersonaCardProps) {
  const t = useT();
  const avatar = findPersonaAvatar(persona.id);
  const title =
    avatar?.title ??
    (persona.role === "manager" ? t("roles.manager") : t("roles.staff"));

  return (
    <button
      type="button"
      onClick={() => onSelect(persona)}
      className={`relative flex w-full rounded-2xl border bg-background p-4 text-start shadow-sm transition-all hover:border-primary/50 hover:shadow-md focus-visible:outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50 ${
        wide ? "items-center gap-4" : "flex-col items-center gap-3"
      } ${
        isActive ? "border-primary ring-2 ring-primary/15" : "border-border"
      }`}
    >
      {isActive && activeLabel ? (
        <span className="absolute start-3 top-3 rounded-full bg-primary px-2 py-1 text-[11px] font-semibold text-primary-foreground">
          {activeLabel}
        </span>
      ) : null}

      <div className="relative shrink-0 overflow-hidden rounded-full border border-primary/20 bg-primary/5">
        {avatar?.avatar_url ? (
          <Image
            src={avatar.avatar_url}
            alt=""
            width={wide ? 72 : 80}
            height={wide ? 72 : 80}
            className={wide ? "size-[72px]" : "size-20"}
          />
        ) : (
          <div
            className={`flex items-center justify-center font-semibold text-primary ${
              wide ? "size-[72px] text-xl" : "size-20 text-2xl"
            }`}
          >
            {persona.name.slice(0, 1)}
          </div>
        )}
      </div>

      <div className={wide ? "min-w-0 flex-1" : "w-full text-center"}>
        <div className="text-base font-semibold leading-snug text-foreground">
          {persona.name}
        </div>
        <div className="mt-1 text-sm text-muted-foreground">{title}</div>
      </div>
    </button>
  );
}
