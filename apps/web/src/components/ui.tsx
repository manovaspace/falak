import { Button, cn, FieldMessage, Input, Label } from "@manovaspace/ui";
import type {
  ButtonHTMLAttributes,
  InputHTMLAttributes,
  ReactNode,
  SelectHTMLAttributes,
} from "react";
import { useId } from "react";
import { useOptionalI18n } from "../lib/i18n";
import {
  formatIranPhoneDisplay,
  formatIranPhoneSpacing,
  toLatinNumerals,
  toPersianNumerals,
} from "../lib/numerals";
import ClocheMascot from "./ClocheMascot";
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

export function PhoneField({
  label,
  value,
  onChange,
  placeholder,
  error,
  locale,
  className = "",
  disabled,
  onKeyDown,
  onCopy,
  "aria-describedby": describedBy,
  ...props
}: Omit<InputHTMLAttributes<HTMLInputElement>, "value" | "onChange"> & {
  label?: string;
  value: string;
  onChange: (value: string) => void;
  error?: string;
  locale?: "fa" | "en";
}) {
  const i18n = useOptionalI18n();
  const generatedId = useId();
  const errorId = `${generatedId}-error`;
  const describedByIds =
    [describedBy, error ? errorId : undefined].filter(Boolean).join(" ") ||
    undefined;
  const activeLocale = locale ?? i18n?.locale ?? "fa";
  const isPersian = activeLocale === "fa";

  const displayValue = formatIranPhoneDisplay(value, isPersian);
  const defaultPlaceholder = formatIranPhoneDisplay("09120000001", isPersian);
  const resolvedPlaceholder =
    placeholder !== undefined
      ? isPersian
        ? toPersianNumerals(placeholder)
        : toLatinNumerals(placeholder)
      : defaultPlaceholder;

  const handleKeyDown = (event: React.KeyboardEvent<HTMLInputElement>) => {
    if (event.key === "Backspace") {
      const input = event.currentTarget;
      const { selectionStart, selectionEnd } = input;
      if (
        selectionStart !== null &&
        selectionStart === selectionEnd &&
        selectionStart > 0
      ) {
        if (input.value[selectionStart - 1] === " ") {
          event.preventDefault();
          const chars = Array.from(input.value);
          chars.splice(selectionStart - 2, 2);
          const newDigits = toLatinNumerals(chars.join(""))
            .replace(/\D/g, "")
            .slice(0, 11);
          onChange(newDigits);
          const newPos = Math.max(0, selectionStart - 2);
          requestAnimationFrame(() => {
            input.setSelectionRange(newPos, newPos);
          });
          return;
        }
      }
    }
    onKeyDown?.(event);
  };

  const handleChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    const input = event.target;
    const cursor = input.selectionStart ?? input.value.length;
    const rawBeforeCursor = input.value.slice(0, cursor);
    const digitsBeforeCursor = toLatinNumerals(rawBeforeCursor).replace(
      /\D/g,
      "",
    ).length;

    const rawLatin = toLatinNumerals(input.value);
    const cleanDigits = rawLatin.replace(/\D/g, "").slice(0, 11);

    onChange(cleanDigits);

    requestAnimationFrame(() => {
      if (!input) return;
      const formatted = formatIranPhoneSpacing(cleanDigits);
      const displayed = isPersian ? toPersianNumerals(formatted) : formatted;
      let count = 0;
      let newCursorPos = displayed.length;
      for (let i = 0; i < displayed.length; i++) {
        const char = displayed[i];
        if (char && /\d|[۰-۹]/.test(char)) {
          count++;
          if (count === digitsBeforeCursor) {
            newCursorPos = i + 1;
            break;
          }
        }
      }
      input.setSelectionRange(newCursorPos, newCursorPos);
    });
  };

  const handleCopy = (event: React.ClipboardEvent<HTMLInputElement>) => {
    const input = event.currentTarget;
    const start = input.selectionStart ?? 0;
    const end = input.selectionEnd ?? 0;
    if (start !== end) {
      const selected = input.value.slice(start, end);
      const latin = toLatinNumerals(selected).replace(/\s/g, "");
      event.clipboardData.setData("text/plain", latin);
      event.preventDefault();
    } else if (value) {
      event.clipboardData.setData("text/plain", value);
      event.preventDefault();
    }
    onCopy?.(event);
  };

  return (
    <label className={`field ${className}`}>
      {label && <span className="field__label">{label}</span>}
      <span className="field__control">
        <input
          type="text"
          inputMode="tel"
          autoComplete="tel"
          dir="ltr"
          spellCheck={false}
          value={displayValue}
          placeholder={resolvedPlaceholder}
          disabled={disabled}
          aria-invalid={error ? true : undefined}
          aria-describedby={describedByIds}
          onChange={handleChange}
          onKeyDown={handleKeyDown}
          onCopy={handleCopy}
          {...props}
        />
      </span>
      {error && (
        <span className="field__error" id={errorId}>
          {error}
        </span>
      )}
    </label>
  );
}

/** @deprecated Use Select primitives from @manovaspace/ui. */
export function SelectField({
  label,
  className = "",
  children,
  ...props
}: SelectHTMLAttributes<HTMLSelectElement> & {
  label: string;
}) {
  return (
    <label className={`field ${className}`}>
      <span className="field__label">{label}</span>
      <span className="field__control">
        <select {...props}>{children}</select>
      </span>
    </label>
  );
}

export function SearchField(props: InputHTMLAttributes<HTMLInputElement>) {
  return <TextField icon="search" className="search-field" {...props} />;
}

export function PageTitle({
  title,
  subtitle,
  leading,
}: {
  title: string;
  subtitle?: string;
  leading?: ReactNode;
}) {
  return (
    <header className="page-title">
      {leading}
      <div>
        <h1>{title}</h1>
        {subtitle && <p>{subtitle}</p>}
      </div>
    </header>
  );
}

// The kit Badge only has solid variants; Fryto status pills use soft success/warning tones.
export function ToneBadge({
  children,
  tone = "neutral",
}: {
  children: ReactNode;
  tone?: "neutral" | "success" | "warning" | "danger" | "default";
}) {
  return <span className={`badge badge--${tone}`}>{children}</span>;
}

// The kit EmptyState has no cloche mascot; this keeps the Fryto empty state.
export function ClocheEmptyState({
  title,
  description,
  action,
}: {
  title: string;
  description?: string;
  action?: ReactNode;
}) {
  return (
    <div className="empty-state">
      <ClocheMascot />
      <p>{title}</p>
      {description && <small>{description}</small>}
      {action}
    </div>
  );
}
