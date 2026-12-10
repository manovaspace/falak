import { Button, Field, Input } from "@manovaspace/ui";
import type {
  ButtonHTMLAttributes,
  InputHTMLAttributes,
  ReactNode,
} from "react";
import { useId } from "react";
import { useShellTitle } from "../lib/shell-title";
import Icon, { type IconName } from "./Icon";

export function IconButton({
  label,
  icon,
  className = "",
  ...props
}: ButtonHTMLAttributes<HTMLButtonElement> & {
  label: string;
  icon: IconName;
}) {
  return (
    <Button
      variant="ghost"
      size="icon"
      className={className}
      aria-label={label}
      title={label}
      {...props}
    >
      <Icon name={icon} />
    </Button>
  );
}

/**
 * Detail-page back button: 44px touch target below `lg` and mirrored icon in RTL.
 */
export function BackButton({
  className = "",
  label,
  ...props
}: Omit<ButtonHTMLAttributes<HTMLButtonElement>, "children"> & {
  label: string;
}) {
  return (
    <Button
      variant="ghost"
      size="icon"
      className={`max-lg:min-w-11 max-lg:min-h-11 ${className}`.trim()}
      aria-label={label}
      title={label}
      {...props}
    >
      <Icon name="back" className="rtl:-scale-x-100" />
    </Button>
  );
}

export function TextField({
  label,
  icon,
  error,
  className = "",
  id,
  required,
  ...props
}: Omit<InputHTMLAttributes<HTMLInputElement>, "size"> & {
  label?: string;
  icon?: IconName;
  error?: string;
}) {
  const generatedId = useId();
  const inputId = id ?? generatedId;
  return (
    <Field
      label={label}
      htmlFor={inputId}
      error={error}
      required={required}
      className={className || undefined}
    >
      <Input
        id={inputId}
        size="touch"
        required={required}
        startAddon={
          icon ? (
            <Icon name={icon} className="size-4 text-muted-foreground" />
          ) : undefined
        }
        {...props}
      />
    </Field>
  );
}

/**
 * The page's back button and subtitle. The title itself is shown by the shell
 * header, so the page only claims it here.
 */
export function PageTitle({
  title,
  subtitle,
  leading,
}: {
  title: string;
  subtitle?: string;
  leading?: ReactNode;
}) {
  useShellTitle(title);
  return (
    <header className="mb-4 flex items-start justify-between gap-4 max-[35rem]:mb-6">
      {leading}
      {subtitle && (
        <div className="min-w-0 flex-1">
          <p className="mt-2 text-base text-muted-foreground">{subtitle}</p>
        </div>
      )}
    </header>
  );
}

const TONE_BADGE_CLASSES = {
  neutral: "text-muted-foreground bg-muted",
  default: "text-muted-foreground bg-muted",
  success: "text-success-ink bg-status-success/12",
  warning: "text-warning-ink bg-gold-soft",
  danger: "text-danger bg-tone-coral-soft",
} as const;

// The kit Badge only has solid variants; status pills use soft success/warning tones.
export function ToneBadge({
  children,
  tone = "neutral",
}: {
  children: ReactNode;
  tone?: "neutral" | "success" | "warning" | "danger" | "default";
}) {
  return (
    <span
      className={`inline-flex w-fit items-center gap-1 rounded-full px-2.5 py-1 text-xs font-semibold [&_svg]:size-3.5 [&_svg]:shrink-0 ${TONE_BADGE_CLASSES[tone]}`}
    >
      {children}
    </span>
  );
}
