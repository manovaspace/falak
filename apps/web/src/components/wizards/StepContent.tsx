"use client";

import type { ReactNode } from "react";
import type { IconName } from "../Icon";
import Icon from "../Icon";

/** A step's heading and body inside a ProgressiveDialog; the dialog owns the title. */
export function StepSection({
  title,
  subtitle,
  children,
}: {
  title?: string;
  subtitle?: string;
  children: ReactNode;
}) {
  return (
    <section className="flex flex-col gap-3">
      {(title || subtitle) && (
        <header className="flex flex-col gap-1">
          {title && (
            <h3 className="text-base font-semibold text-foreground">{title}</h3>
          )}
          {subtitle && (
            <p className="text-sm text-muted-foreground">{subtitle}</p>
          )}
        </header>
      )}
      {children}
    </section>
  );
}

/** The completion view shown inside the dialog after a successful submit. */
export function SuccessContent({
  icon,
  title,
  message,
  action,
}: {
  icon: IconName;
  title: string;
  message: string;
  action?: ReactNode;
}) {
  return (
    <div className="flex flex-col items-center gap-3 py-6 text-center">
      <div className="success-mark">
        <Icon name={icon} />
        <span>
          <Icon name="check" />
        </span>
      </div>
      <h3 className="text-lg font-semibold text-foreground">{title}</h3>
      <p className="text-sm text-muted-foreground">{message}</p>
      {action}
    </div>
  );
}
