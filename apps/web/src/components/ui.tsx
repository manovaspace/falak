import type {
  ButtonHTMLAttributes,
  InputHTMLAttributes,
  ReactNode,
  SelectHTMLAttributes,
} from "react";
import { useOptionalI18n } from "../lib/i18n";
import {
  formatIranPhoneDisplay,
  formatIranPhoneSpacing,
  toLatinNumerals,
  toPersianNumerals,
} from "../lib/numerals";
import Icon, { type IconName } from "./Icon";
import { LoadingSpinner } from "./loading/LoadingSpinner";

export function Button({
  children,
  variant = "primary",
  size,
  icon,
  loading = false,
  disabled,
  className = "",
  ...props
}: ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: "primary" | "secondary" | "ghost" | "danger" | "outline";
  size?: "default" | "sm" | "lg" | "icon";
  icon?: IconName;
  /** Shows a spinner in place of the icon and holds the button disabled while a request runs. */
  loading?: boolean;
}) {
  const sizeClass = size === "sm" ? "button--sm text-xs py-1 px-2.5" : "";
  const onFill = variant === "primary" || variant === "danger";
  return (
    <button
      className={`button button--${variant} ${sizeClass} ${className}`.trim()}
      disabled={disabled || loading}
      aria-busy={loading || undefined}
      {...props}
    >
      {loading ? (
        <LoadingSpinner size="sm" tone={onFill ? "inverse" : "brand"} />
      ) : (
        icon && <Icon name={icon} />
      )}
      <span>{children}</span>
    </button>
  );
}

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
    <button
      className={`icon-button ${className}`}
      aria-label={label}
      title={label}
      {...props}
    >
      <Icon name={icon} />
    </button>
  );
}

export function TextField({
  label,
  icon,
  error,
  className = "",
  ...props
}: InputHTMLAttributes<HTMLInputElement> & {
  label?: string;
  icon?: IconName;
  error?: string;
}) {
  return (
    <label className={`field ${className}`}>
      {label && <span className="field__label">{label}</span>}
      <span className="field__control">
        {icon && <Icon name={icon} />}
        <input {...props} />
      </span>
      {error && <span className="field__error">{error}</span>}
    </label>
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
  ...props
}: Omit<InputHTMLAttributes<HTMLInputElement>, "value" | "onChange"> & {
  label?: string;
  value: string;
  onChange: (value: string) => void;
  error?: string;
  locale?: "fa" | "en";
}) {
  const i18n = useOptionalI18n();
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
          onChange={handleChange}
          onKeyDown={handleKeyDown}
          onCopy={handleCopy}
          {...props}
        />
      </span>
      {error && <span className="field__error">{error}</span>}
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

export function Badge({
  children,
  tone = "neutral",
}: {
  children: ReactNode;
  tone?: "neutral" | "success" | "warning" | "danger" | "default";
}) {
  return <span className={`badge badge--${tone}`}>{children}</span>;
}

export function EmptyState({
  icon = "search",
  title,
}: {
  icon?: IconName;
  title: string;
}) {
  return (
    <div className="empty-state">
      <Icon name={icon} />
      <p>{title}</p>
    </div>
  );
}
