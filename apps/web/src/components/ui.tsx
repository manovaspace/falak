import type {
  ButtonHTMLAttributes,
  InputHTMLAttributes,
  ReactNode,
  SelectHTMLAttributes,
} from "react";
import Icon, { type IconName } from "./Icon";

export function Button({
  children,
  variant = "primary",
  icon,
  className = "",
  ...props
}: ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: "primary" | "secondary" | "ghost" | "danger";
  icon?: IconName;
}) {
  return (
    <button className={`button button--${variant} ${className}`} {...props}>
      {icon && <Icon name={icon} />}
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
  tone?: "neutral" | "success" | "warning" | "danger";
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
