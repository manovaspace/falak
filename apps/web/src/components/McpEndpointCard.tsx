"use client";

import { Button, FieldMessage } from "@manovaspace/ui";
import { useEffect, useState } from "react";
import { useI18n } from "../lib/i18n";
import { defaultMcpResource } from "../lib/oauth-authorize";

/** Displays the environment-aware MCP endpoint URL with a one-click copy action. */
export function McpEndpointCard() {
  const { t } = useI18n();
  const [copyState, setCopyState] = useState<"idle" | "copied" | "failed">(
    "idle",
  );
  const [endpointUrl, setEndpointUrl] = useState(() => defaultMcpResource());

  useEffect(() => {
    setEndpointUrl(defaultMcpResource(window.location.origin));
  }, []);

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(endpointUrl);
      setCopyState("copied");
    } catch {
      setCopyState("failed");
    }
  };

  return (
    <div className="grid gap-2 rounded-lg border border-border bg-muted/40 p-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <span className="text-xs font-medium text-foreground">
          {t("mcpEndpointLabel")}
        </span>
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={() => void handleCopy()}
        >
          {copyState === "copied"
            ? t("mcpEndpointCopied")
            : t("mcpEndpointCopy")}
        </Button>
      </div>
      <code
        dir="ltr"
        className="block overflow-x-auto rounded-md border border-border bg-background px-2.5 py-2 font-data text-xs text-foreground select-all"
      >
        {endpointUrl}
      </code>
      <p className="m-0 text-xs text-muted-foreground">
        {t("mcpEndpointHint")}
      </p>
      {copyState === "failed" && (
        <FieldMessage variant="error">
          {t("mcpEndpointCopyFailed")}
        </FieldMessage>
      )}
    </div>
  );
}
