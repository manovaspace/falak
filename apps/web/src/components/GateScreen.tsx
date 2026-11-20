import type { ReactNode } from "react";

export type GateScreenProps = {
  /** The icon, drawn inside the 56px brand-tinted tile. */
  icon: ReactNode;
  title: ReactNode;
  /** Id for the heading, when the caller labels its landmark with it. */
  titleId?: string;
  /** One muted explanation line. */
  description?: ReactNode;
  /** Extra content between the copy and the actions, e.g. an organization list. */
  children?: ReactNode;
  /** At most two actions: a primary button and a secondary text button. */
  actions?: ReactNode;
};

/**
 * The one layout for a screen that replaces the page content: a centred icon
 * tile, a title, one muted line and at most two actions, full width on phones.
 * Callers own the landmark (`main` or `section`) and any full-height wrapper.
 */
export function GateScreen({
  icon,
  title,
  titleId,
  description,
  children,
  actions,
}: GateScreenProps) {
  return (
    <div className="mx-auto flex w-full max-w-sm flex-col items-center gap-4 text-center">
      <span className="flex size-14 items-center justify-center rounded-2xl bg-primary/10 text-primary">
        {icon}
      </span>
      <div className="w-full space-y-2">
        <h1
          id={titleId}
          className="text-lg font-semibold tracking-tight text-foreground"
        >
          {title}
        </h1>
        {description && (
          <div className="text-sm text-muted-foreground">{description}</div>
        )}
      </div>
      {children}
      {actions && <div className="flex w-full flex-col gap-2">{actions}</div>}
    </div>
  );
}

export default GateScreen;
