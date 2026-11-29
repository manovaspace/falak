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
