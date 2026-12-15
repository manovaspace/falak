---
title: MCP governance — layout
flow_spec: docs/flows/org/mcp.md
routes: [/org/mcp]
status: current 2026-12-15
---

# MCP governance (`/org/mcp`)

Layout for [docs/flows/org/mcp.md](../../flows/org/mcp.md). Uses `AppShell`, `Card`, `Switch`, `AmountInput`, `SegmentedControl`, `RowList`/`Row`, `ConfirmDialog`, `InlineLoadError`, and `Skeleton`.

## Component tree

- `AppShell`
  - `McpGovernancePage` (`mx-auto max-w-6xl px-4 py-6 sm:px-6 lg:px-8`)
    - `McpWriteSettingsCard` (`Card`)
      - Header: title and saved-state `ToneBadge`
      - `Switch` for draft staging
      - `Field` + `AmountInput` for the Toman ceiling
      - Save `Button`
    - `McpConnectionsSection`
      - Connections `Card`
        - `McpEndpointCard`
        - `RowList` of `Row` connections: member name, client badge, connected time, revoke action
      - Audit `Card`
        - Header: title and `SegmentedControl` decision filter
        - `RowList` of `Row` audit entries: decision badge, tool, member, client, details, time
        - `Load more` `Button` when `next_cursor` exists
    - `ConfirmDialog` for revoke

## Layout at 390, 768 and 1440 px

### 390 px (phone)

```text
AppShell
├── MobileTopBar
└── McpGovernancePage (1 column)
    ├── Card: write settings (stacked fields)
    ├── Card: connections (endpoint, stacked rows, revoke)
    └── Card: audit (segmented filter, stacked rows, Load more)
```

### 768 px (tablet)

```text
AppShell
└── McpGovernancePage (1 column, wider cards)
    ├── Card: write settings (2-column fields)
    ├── Card: connections
    └── Card: audit
```

### 1440 px (desktop)

```text
AppShell
├── ShellHeader · ModuleNavbar
└── McpGovernancePage (max-w-6xl)
    ├── Card: write settings (2-column fields)
    ├── Card: connections
    └── Card: audit
```

## Permission gates

| Element | Gate | Denied behaviour |
| --- | --- | --- |
| Page | `iam.roles.read` or `iam.audit.read` | `NotAllowed` |
| Settings read | `iam.roles.read` | Hidden |
| Settings save | `iam.assignments.manage` | Read-only |
| Connections | `iam.roles.read` | Hidden |
| Revoke others | `iam.members.suspend` or `iam.assignments.manage` | Self only |
| Audit | `iam.audit.read` | Hidden |

## States

- Settings: held `Skeleton`, `InlineLoadError` with retry, saved badge.
- Connections: `Skeleton`, empty text, `InlineLoadError` with retry.
- Roster: loading label, `InlineLoadError` with retry.
- Audit: `Skeleton`, empty text, `InlineLoadError` with retry, `Load more` for cursor pages.
- Revoke: `ConfirmDialog`, localized success or error notice.

## Copy keys

`orgMcpSettingsTitle`, `orgMcpSettingsDescription`, `orgMcpWritesEnabledLabel`, `orgMcpWritesEnabledBadge`, `orgMcpWritesDisabledBadge`, `orgMcpMaxWriteAmountLabel`, `orgMcpMaxWriteAmountHint`, `orgMcpSettingsSave`, `orgMcpSettingsSaved`, `orgMcpSettingsSaveFailed`, `orgMcpSettingsInvalidAmount`, `orgMcpSettingsLoadFailed`, `orgMcpConnectionsTitle`, `orgMcpConnectionsEmpty`, `orgMcpConnectionsLoadFailed`, `orgMcpRosterLoadFailed`, `orgMcpAuditTitle`, `orgMcpAuditEmpty`, `orgMcpAuditLoadFailed`, `orgMcpAuditLoadMore`, `orgMcpAuditFilterAll`, `orgMcpAuditAllowed`, `orgMcpAuditDenied`, `orgMcpAuditUnmasked`, `orgMcpAuditEntity`, `orgMcpAuditAmount`, `orgMcpAuditOpenDraft`, `orgMcpAuditDenyRateLimited`, `orgMcpAuditDenyInternalError`, `orgMcpAuditDenyForbidden`, `mcpAssistantsRevoke`, `mcpAssistantsRevoked`, `mcpAssistantsRevokeFailed`.
