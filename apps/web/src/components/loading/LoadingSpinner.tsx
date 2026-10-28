"use client";

import { useOptionalI18n } from "../../lib/i18n";

export type SpinnerSize = "sm" | "md" | "lg";

const SIZE_CLASS: Record<SpinnerSize, string> = {
  sm: "size-4",
  md: "size-6",
  lg: "size-10",
};

/** Screen-reader label for loading states; English when outside the i18n provider. */
export function useLoadingLabel() {
  const i18n = useOptionalI18n();
  return i18n ? i18n.t("loading") : "Loading";
}

/**
 * A solid arc over a quiet track. `inverse` is for use on the brand-colored
 * surfaces (primary buttons, the boot screen).
 */
export function LoadingSpinner({
  size = "md",
  tone = "brand",
  label,
  className = "",
}: {
  size?: SpinnerSize;
  tone?: "brand" | "inverse";
  label?: string;
  className?: string;
}) {
  const fallbackLabel = useLoadingLabel();
  const track =
    tone === "inverse" ? "stroke-primary-foreground/30" : "stroke-border";
  const arc =
    tone === "inverse" ? "stroke-primary-foreground" : "stroke-primary";

  return (
    <span
      role="status"
      className={`inline-flex shrink-0 ${SIZE_CLASS[size]} ${className}`.trim()}
    >
      <svg
        viewBox="0 0 24 24"
        aria-hidden="true"
        className="size-full motion-safe:animate-spin motion-reduce:animate-pulse"
      >
        <circle
          cx="12"
          cy="12"
          r="9"
          fill="none"
          strokeWidth="3"
          className={track}
        />
        <circle
          cx="12"
          cy="12"
          r="9"
          fill="none"
          strokeWidth="3"
          strokeLinecap="round"
          strokeDasharray="42 57"
          className={arc}
        />
      </svg>
      <span className="sr-only">{label ?? fallbackLabel}</span>
    </span>
  );
}
