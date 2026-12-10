"use client";

import Icon from "../../../components/Icon";

/** Bidirectional transfer route with isolated account names and a direction-aware arrow. */
export function RouteText({ from, to }: { from: string; to: string }) {
  return (
    <span className="inline-flex min-w-0 items-center gap-1">
      <span className="min-w-0 truncate bidi-isolate">{from}</span>
      <Icon
        name="back"
        aria-hidden="true"
        className="size-3.5 shrink-0 ltr:-scale-x-100"
      />
      <span className="min-w-0 truncate bidi-isolate">{to}</span>
    </span>
  );
}
