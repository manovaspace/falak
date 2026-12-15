"use client";

import {
  Badge,
  Button,
  DataValue,
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
  useDirection,
} from "@manovaspace/ui";
import { type ReactNode, useEffect, useRef, useState } from "react";
import type {
  ApiVersionMetadata,
  SystemVersionPlacement,
  WebVersionIdentity,
} from "../types";
import {
  buildSystemInfoClipboardJson,
  fetchApiVersion,
  formatBuildTime,
  formatVisibleVersion,
} from "../version-info";
import { resolveWebVersionIdentity } from "../web-version-identity";

export interface SystemVersionLabels {
  version: string;
  openDetails: string;
  dialogTitle: string;
  webFrontend: string;
  apiBackend: string;
  versionField: string;
  buildIdField: string;
  builtAtField: string;
  apiUnavailable: string;
  copySystemInfo: string;
  copied: string;
  copyFailed: string;
  close: string;
}

export interface SystemVersionProps {
  placement?: SystemVersionPlacement;
  apiEndpoint?: string;
  /** Fetch on mount by default; set true to fetch only while the details dialog is open. */
  fetchOnOpen?: boolean;
  packageVersion?: string;
  locale?: string;
  /** @deprecated Prefer `locale` for locale-aware digits. */
  persianDigits?: boolean;
  dir?: "ltr" | "rtl";
  labels?: Partial<SystemVersionLabels>;
  className?: string;
}

const defaultLabels: SystemVersionLabels = {
  version: "Version",
  openDetails: "View system version and build information",
  dialogTitle: "System version and build information",
  webFrontend: "Web frontend",
  apiBackend: "API backend",
  versionField: "Version:",
  buildIdField: "Build ID:",
  builtAtField: "Built at:",
  apiUnavailable: "The API is unavailable or starting up.",
  copySystemInfo: "Copy system information",
  copied: "Copied",
  copyFailed: "Could not copy system information",
  close: "Close",
};

function placementClassName(
  placement: SystemVersionPlacement,
  className?: string,
): string {
  const base = (() => {
    if (placement === "root") {
      return "fixed inset-x-0 bottom-0 z-30 border-t border-border bg-background/85 px-4 py-2 text-center backdrop-blur-sm supports-[backdrop-filter]:bg-background/70 motion-reduce:backdrop-blur-none";
    }
    if (placement === "rail") {
      return "shrink-0 border-t border-border px-3 py-2 flex justify-center";
    }
    if (placement === "mobile") {
      return "shrink-0 border-t border-border px-4 py-3 flex justify-center";
    }
    return "inline-flex items-center";
  })();

  return className ? `${base} ${className}` : base;
}

function SectionStatusDot({ available }: { available: boolean }) {
  return (
    <span
      aria-hidden="true"
      className={`h-2 w-2 shrink-0 rounded-full ${
        available ? "bg-status-success" : "bg-muted-foreground"
      }`}
    />
  );
}

function IdentityField({
  label,
  value,
  locale,
  title,
  variant = "numeric",
}: {
  label: ReactNode;
  value: string;
  locale: string;
  title?: string;
  variant?: "numeric" | "mono" | "text";
}) {
  if (variant === "mono") {
    return (
      <div className="flex items-center justify-between gap-4 py-2.5">
        <dt className="text-muted-foreground">{label}</dt>
        <dd
          title={title}
          dir="ltr"
          className="text-end font-mono text-xs font-medium text-foreground"
        >
          {value}
        </dd>
      </div>
    );
  }
  if (variant === "text") {
    return (
      <div className="flex items-center justify-between gap-4 py-2.5">
        <dt className="text-muted-foreground">{label}</dt>
        <dd
          title={title}
          dir="auto"
          className="text-end text-sm font-medium text-foreground"
        >
          {value}
        </dd>
      </div>
    );
  }
  return (
    <div className="flex items-center justify-between gap-4 py-2.5">
      <dt className="text-muted-foreground">{label}</dt>
      <dd
        title={title}
        dir="ltr"
        className="text-end font-data text-sm font-medium text-foreground tabular-nums"
      >
        <DataValue value={value} locale={locale} dir="ltr" />
      </dd>
    </div>
  );
}

export function SystemVersion({
  placement = "rail",
  apiEndpoint = "/api/v1/meta/version",
  fetchOnOpen = false,
  packageVersion = "0.0.0",
  locale = "en-US",
  persianDigits,
  dir: dirOverride,
  labels: labelOverrides,
  className,
}: SystemVersionProps) {
  const contextDir = useDirection();
  const dir = dirOverride ?? contextDir;
  const labels = { ...defaultLabels, ...labelOverrides };
  const [webIdentity] = useState<WebVersionIdentity>(() =>
    resolveWebVersionIdentity({ packageVersion }),
  );
  const [apiMeta, setApiMeta] = useState<ApiVersionMetadata>({
    status: "unavailable",
  });
  const [isOpen, setIsOpen] = useState(false);
  const [copyState, setCopyState] = useState<"idle" | "copied" | "failed">(
    "idle",
  );
  const copyResetTimer = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    if (fetchOnOpen && !isOpen) return;

    const controller = new AbortController();
    void fetchApiVersion(apiEndpoint, controller.signal).then((metadata) => {
      if (!controller.signal.aborted) setApiMeta(metadata);
    });

    return () => controller.abort();
  }, [apiEndpoint, fetchOnOpen, isOpen]);

  useEffect(
    () => () => {
      if (copyResetTimer.current) clearTimeout(copyResetTimer.current);
    },
    [],
  );

  const handleCopy = async () => {
    if (!navigator.clipboard?.writeText) {
      setCopyState("failed");
      return;
    }

    try {
      await navigator.clipboard.writeText(
        buildSystemInfoClipboardJson(webIdentity, apiMeta),
      );
      setCopyState("copied");
      if (copyResetTimer.current) clearTimeout(copyResetTimer.current);
      copyResetTimer.current = setTimeout(() => setCopyState("idle"), 2000);
    } catch {
      setCopyState("failed");
    }
  };

  const legacyVisibleVersion =
    persianDigits === undefined
      ? undefined
      : formatVisibleVersion(webIdentity.version, persianDigits);
  const visibleVersion = legacyVisibleVersion ?? webIdentity.version;

  const webBuiltAt = formatBuildTime(webIdentity.builtAt, locale);
  const apiBuiltAt =
    apiMeta.status === "available"
      ? formatBuildTime(apiMeta.identity.builtAt, locale)
      : "";

  return (
    <Dialog open={isOpen} onOpenChange={setIsOpen}>
      <div dir={dir} className={placementClassName(placement, className)}>
        <DialogTrigger asChild>
          <Button
            type="button"
            variant="ghost"
            size="sm"
            className="h-auto min-h-11 cursor-pointer rounded-md px-2.5 py-1.5 text-xs text-muted-foreground shadow-none transition-colors hover:bg-muted/50 hover:text-foreground"
            aria-label={
              webBuiltAt
                ? `${labels.version} ${visibleVersion}، ${webBuiltAt}، ${labels.openDetails}`
                : `${labels.version} ${visibleVersion}, ${labels.openDetails}`
            }
          >
            <span
              className={`flex flex-col gap-0.5 ${
                placement === "inline"
                  ? "items-start text-start"
                  : "items-center text-center"
              }`}
            >
              <span className="inline-flex items-center gap-1.5">
                <span className="font-sans text-[11px]">{labels.version}</span>
                {legacyVisibleVersion === undefined ? (
                  <DataValue
                    value={webIdentity.version}
                    locale={locale}
                    dir="ltr"
                    className="text-[11px] font-semibold tabular-nums text-foreground"
                  />
                ) : (
                  <span className="font-data text-[11px] font-semibold tabular-nums text-foreground">
                    {legacyVisibleVersion}
                  </span>
                )}
                <span
                  aria-hidden="true"
                  className="h-1.5 w-1.5 animate-pulse rounded-full bg-status-success"
                />
              </span>
              {webBuiltAt ? (
                <span className="text-[11px] leading-tight text-muted-foreground">
                  {webBuiltAt}
                </span>
              ) : null}
            </span>
          </Button>
        </DialogTrigger>
      </div>

      <DialogContent
        dir={dir}
        className="sm:max-w-md w-[calc(100vw-2rem)] max-h-[min(90vh,48rem)] gap-0 overflow-y-auto [&_[data-slot=dialog-close]]:hidden"
      >
        <DialogHeader className="flex items-center justify-between gap-3 border-b border-border px-4 pt-4 pb-3">
          <div className="flex min-w-0 flex-wrap items-center gap-2">
            <DialogTitle className="text-lg font-semibold leading-tight">
              {labels.dialogTitle}
            </DialogTitle>
            <Badge
              variant="outline"
              className="text-[11px] font-data uppercase tracking-wide"
            >
              {webIdentity.environment}
            </Badge>
          </div>
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="h-11 w-11 shrink-0"
            onClick={() => setIsOpen(false)}
            aria-label={labels.close}
          >
            <span aria-hidden="true">×</span>
          </Button>
        </DialogHeader>
        <DialogDescription className="sr-only">
          {labels.openDetails}
        </DialogDescription>

        <div className="flex flex-col gap-3 p-4 text-sm">
          <section
            className="rounded-xl border border-border bg-muted/30 p-4"
            dir="ltr"
            aria-label={labels.webFrontend}
          >
            <div className="flex items-center gap-2">
              <SectionStatusDot available />
              <h3 className="font-sans text-sm font-semibold text-foreground">
                {labels.webFrontend}
              </h3>
            </div>
            <dl className="mt-3 divide-y divide-border">
              <IdentityField
                label={labels.versionField}
                value={webIdentity.version}
                locale={locale}
              />
              <IdentityField
                label={labels.buildIdField}
                value={webIdentity.buildId}
                locale={locale}
                title={webIdentity.buildId}
                variant="mono"
              />
              <IdentityField
                label={labels.builtAtField}
                value={webBuiltAt || "—"}
                locale={locale}
                title={webIdentity.builtAt}
                variant="text"
              />
            </dl>
          </section>

          <section
            className="rounded-xl border border-border bg-muted/30 p-4"
            dir="ltr"
            aria-label={labels.apiBackend}
          >
            <div className="flex items-center gap-2">
              <SectionStatusDot available={apiMeta.status === "available"} />
              <h3 className="font-sans text-sm font-semibold text-foreground">
                {labels.apiBackend}
              </h3>
            </div>
            {apiMeta.status === "available" ? (
              <dl className="mt-3 divide-y divide-border">
                <IdentityField
                  label={labels.versionField}
                  value={apiMeta.identity.version}
                  locale={locale}
                />
                <IdentityField
                  label={labels.buildIdField}
                  value={apiMeta.identity.buildId}
                  locale={locale}
                  title={apiMeta.identity.buildId}
                  variant="mono"
                />
                <IdentityField
                  label={labels.builtAtField}
                  value={apiBuiltAt || "—"}
                  locale={locale}
                  title={apiMeta.identity.builtAt}
                  variant="text"
                />
              </dl>
            ) : (
              <p className="mt-3 text-sm text-muted-foreground">
                {labels.apiUnavailable}
              </p>
            )}
          </section>
        </div>

        <div className="grid grid-cols-2 gap-2 px-4 pb-4 pt-0 sm:flex sm:justify-end">
          <Button
            type="button"
            variant="outline"
            size="sm"
            className="min-h-11"
            onClick={handleCopy}
          >
            {copyState === "copied"
              ? labels.copied
              : copyState === "failed"
                ? labels.copyFailed
                : labels.copySystemInfo}
          </Button>
          <Button
            type="button"
            variant="default"
            size="sm"
            className="min-h-11"
            onClick={() => setIsOpen(false)}
          >
            {labels.close}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}
