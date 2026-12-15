"use client";

import { McpConnectionsSection } from "./McpConnectionsSection";

/** Organization MCP governance: write settings, connected assistants, and audit log. */
export function McpGovernancePage() {
  return (
    <div className="mx-auto max-w-6xl px-4 py-6 sm:px-6 lg:px-8">
      <McpConnectionsSection />
    </div>
  );
}
