"use client";

import type { ReactNode } from "react";
import { useI18n } from "../lib/i18n";
import Icon, { type IconName } from "./Icon";
import { Button, IconButton } from "./ui";

export function WizardShell({
  title,
  step,
  total,
  stepLabels,
  onBack,
  onClose,
  children,
}: {
  title: string;
  step: number;
  total: number;
  stepLabels?: string[];
  onBack: () => void;
  onClose: () => void;
  children: ReactNode;
}) {
  const { t } = useI18n();
  return (
    <div className="wizard-shell">
      <header className="wizard-header">
        <IconButton
          icon="back"
          label={t("back")}
          onClick={onBack}
          className="page-back"
        />
        <strong>{title}</strong>
        <IconButton icon="close" label={t("close")} onClick={onClose} />
      </header>
      {stepLabels ? (
        <StepProgress labels={stepLabels} step={step} />
      ) : (
        <div className="progress-track">
          <span style={{ width: `${((step + 1) / total) * 100}%` }} />
        </div>
      )}
      <main className="wizard-content">{children}</main>
    </div>
  );
}

export function StepProgress({
  labels,
  step,
}: {
  labels: string[];
  step: number;
}) {
  return (
    <ol className="step-progress">
      {labels.map((label, index) => (
        <li
          key={label}
          className={
            index < step ? "is-done" : index === step ? "is-current" : undefined
          }
          aria-current={index === step ? "step" : undefined}
        >
          <span className="step-progress__bar" />
          <span className="step-progress__label">{label}</span>
        </li>
      ))}
    </ol>
  );
}

export function WizardSection({
  title,
  subtitle,
  children,
}: {
  title: string;
  subtitle?: string;
  children: ReactNode;
}) {
  return (
    <section className="wizard-section">
      <header>
        <h1>{title}</h1>
        {subtitle && <p>{subtitle}</p>}
      </header>
      {children}
    </section>
  );
}

export function WizardFooter({ children }: { children: ReactNode }) {
  return (
    <footer className="wizard-footer">
      <div>{children}</div>
    </footer>
  );
}

export function SuccessPage({
  title,
  icon,
  onClose,
}: {
  title: string;
  icon: IconName;
  onClose: () => void;
}) {
  const { t } = useI18n();
  return (
    <main className="success-page">
      <div className="success-mark">
        <Icon name={icon} />
        <span>
          <Icon name="check" />
        </span>
      </div>
      <h1>{title}</h1>
      <p>{t("done")}</p>
      <Button onClick={onClose}>{t("returnHome")}</Button>
    </main>
  );
}
