import { Button, cn, FieldMessage, Input, Label } from "@manovaspace/ui";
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

export function TextField({
  label,
  icon,
  error,
  className = "",
  id,
  "aria-describedby": describedBy,
  ...props
}: InputHTMLAttributes<HTMLInputElement> & {
  label?: string;
  icon?: IconName;
  error?: string;
}) {
  const generatedId = useId();
  const inputId = id ?? generatedId;
  const errorId = `${inputId}-error`;
  const describedByIds =
    [describedBy, error ? errorId : undefined].filter(Boolean).join(" ") ||
    undefined;
  return (
    <div className={cn("grid gap-1.5", className)}>
      {label && <Label htmlFor={inputId}>{label}</Label>}
      <div className="relative">
        {icon && (
          <Icon
            name={icon}
            className="pointer-events-none absolute start-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
          />
        )}
        <Input
          id={inputId}
          aria-invalid={error ? true : undefined}
          aria-describedby={describedByIds}
          className={icon ? "ps-9" : undefined}
          {...props}
        />
      </div>
      {error && <FieldMessage id={errorId}>{error}</FieldMessage>}
    </div>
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
    <header className="page-title">
      {leading}
      {subtitle && (
        <div>
          <p>{subtitle}</p>
        </div>
      )}
    </header>
  );
}

// The kit Badge only has solid variants; status pills use soft success/warning tones.
export function ToneBadge({
  children,
  tone = "neutral",
}: {
  children: ReactNode;
  tone?: "neutral" | "success" | "warning" | "danger" | "default";
}) {
  return <span className={`badge badge--${tone}`}>{children}</span>;
}
