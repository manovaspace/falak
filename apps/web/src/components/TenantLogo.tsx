import { tenantInitials } from "../lib/branding/document";

/**
 * The active tenant's logo. Falls back to the display-name initials, then to
 * the text "Falak" when the tenant has neither.
 */
export default function TenantLogo({
  logoUrl,
  displayName,
  className = "size-9",
}: {
  logoUrl?: string | null;
  displayName?: string | null;
  className?: string;
}) {
  if (logoUrl) {
    return (
      <img src={logoUrl} alt="" className={`object-contain ${className}`} />
    );
  }

  const initials = displayName ? tenantInitials(displayName) : "";
  if (initials) {
    return (
      <span
        aria-hidden="true"
        className={`inline-flex items-center justify-center rounded-lg bg-primary font-bold text-primary-foreground ${className}`}
      >
        {initials}
      </span>
    );
  }

  return <span className="text-sm font-bold text-foreground">Falak</span>;
}
