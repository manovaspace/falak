// Generated from public/theme.json — run `bun run tokens`.
import type { OrbitTokensRaw } from "@manovaspace/tokens";

export const tokens = {
  "version": 1,
  "color": {
    "primary": {
      "50": "#fafafa",
      "100": "#f4f4f4",
      "200": "#e7e7e7",
      "300": "#d4d4d4",
      "400": "#9f9f9f",
      "500": "#727272",
      "600": "#545454",
      "700": "#404040",
      "800": "#292929",
      "900": "#0a0a0a",
      "950": "#070707"
    },
    "secondary": {
      "50": "#fafafa",
      "100": "#f4f4f4",
      "200": "#e7e7e7",
      "300": "#d4d4d4",
      "400": "#9f9f9f",
      "500": "#727272",
      "600": "#545454",
      "700": "#404040",
      "800": "#525252",
      "900": "#181818",
      "950": "#070707"
    },
    "action": {
      "50": "#dcfbff",
      "100": "#d6f5ff",
      "200": "#98e2ff",
      "300": "#86ceff",
      "400": "#5497ff",
      "500": "#2563eb",
      "600": "#0441c8",
      "700": "#0026af",
      "800": "#000090",
      "900": "#0a0079",
      "950": "#0f0055"
    },
    "tertiary": {
      "50": "#ddfaff",
      "100": "#d7f4ff",
      "200": "#9de0ff",
      "300": "#8bccff",
      "400": "#5995ff",
      "500": "#2e64ef",
      "600": "#1240c9",
      "700": "#1d4ed8",
      "800": "#050091",
      "900": "#0e007a",
      "950": "#100056"
    },
    "content": {
      "50": "#fafafa",
      "100": "#f4f4f4",
      "200": "#e5e5e5",
      "300": "#d4d4d4",
      "400": "#9f9f9f",
      "500": "#727272",
      "600": "#545454",
      "700": "#404040",
      "800": "#292929",
      "900": "#181818",
      "950": "#070707"
    },
    "supporting": {
      "50": "#ddfcff",
      "100": "#d7f6ff",
      "200": "#9ae6ff",
      "300": "#87d2ff",
      "400": "#549cff",
      "500": "#3b82f6",
      "600": "#004ab9",
      "700": "#0032a1",
      "800": "#000c82",
      "900": "#00006c",
      "950": "#07004b"
    }
  },
  "semantic": {
    "light": {
      "background": "#ffffff",
      "foreground": "{color.primary.900}",
      "card": "#ffffff",
      "card-foreground": "{color.primary.900}",
      "popover": "#ffffff",
      "popover-foreground": "{color.primary.900}",
      "primary": "{color.action.500}",
      "primary-foreground": "#ffffff",
      "secondary": "{color.primary.100}",
      "secondary-foreground": "{color.primary.900}",
      "muted": "{color.primary.100}",
      "muted-foreground": "{color.primary.600}",
      "accent": "{color.primary.100}",
      "accent-foreground": "{color.primary.900}",
      "destructive": "oklch(0.55 0.2 25)",
      "border": "{color.primary.200}",
      "input": "{color.primary.200}",
      "ring": "{color.action.500}",
      "chart-1": "{color.action.500}",
      "chart-2": "{color.supporting.500}",
      "chart-3": "{color.tertiary.700}",
      "chart-4": "{color.secondary.600}",
      "chart-5": "{color.primary.500}",
      "radius": "{radii.lg}",
      "sidebar": "{color.primary.50}",
      "sidebar-foreground": "{color.primary.900}",
      "sidebar-primary": "{color.action.500}",
      "sidebar-primary-foreground": "#ffffff",
      "sidebar-accent": "{color.primary.100}",
      "sidebar-accent-foreground": "{color.primary.900}",
      "sidebar-border": "{semantic.light.border}",
      "sidebar-ring": "{semantic.light.ring}",
      "surface-sunken": "{color.primary.50}",
      "status-success": "#059669",
      "status-success-foreground": "#ffffff",
      "status-warning": "#d97706",
      "status-warning-foreground": "#ffffff",
      "status-danger": "#dc2626",
      "status-danger-foreground": "#ffffff",
      "press": "scale(0.98)",
      "color-brand": "#0055ff",
      "color-brand-foreground": "#ffffff",
      "rounded-field": "var(--radius-lg)",
      "border-line-field": "1px",
      "bg-field": "var(--color-card)",
      "motion": "150ms",
      "ease-motion": "cubic-bezier(0.16, 1, 0.3, 1)"
    }
  },
  "spacing": {
    "0": "0",
    "1": "0.25rem",
    "2": "0.5rem",
    "3": "0.75rem",
    "4": "1rem",
    "5": "1.25rem",
    "6": "1.5rem",
    "8": "2rem",
    "10": "2.5rem",
    "12": "3rem",
    "16": "4rem"
  },
  "typography": {
    "fontFamily": {
      "sans": "var(--font-vazirmatn), system-ui, sans-serif",
      "prose": "var(--font-vazirmatn), system-ui, sans-serif",
      "latin": "var(--font-vazirmatn), system-ui, sans-serif",
      "arabic": "var(--font-vazirmatn), system-ui, sans-serif",
      "data": "var(--font-vazirmatn), system-ui, sans-serif",
      "mono": "ui-monospace, SFMono-Regular, Menlo, Consolas, monospace",
      "numeric": "var(--font-vazirmatn), system-ui, sans-serif"
    },
    "fontSize": {
      "display": "3rem",
      "heading": "1.875rem",
      "body": "1rem",
      "caption": "0.875rem"
    },
    "lineHeight": {
      "tight": "1.25",
      "normal": "1.5",
      "relaxed": "1.75"
    }
  },
  "radii": {
    "sm": "0.375rem",
    "md": "0.5rem",
    "lg": "0.75rem",
    "xl": "1rem",
    "2xl": "1.25rem",
    "full": "9999px"
  },
  "shadow": {
    "xs": "0 1px 2px oklch(0.22 0.02 250 / 0.04)",
    "sm": "0 1px 2px oklch(0.22 0.02 250 / 0.06)",
    "md": "0 4px 12px oklch(0.22 0.02 250 / 0.08)",
    "lg": "0 8px 24px oklch(0.22 0.02 250 / 0.1)",
    "brutal": "4px 4px 0 0 var(--foreground)",
    "brutal-lg": "6px 6px 0 0 var(--foreground)",
    "brutal-sm": "2px 2px 0 0 var(--foreground)",
    "control": "0 1px 2px 0 rgba(0, 0, 0, 0.05)",
    "press": "0 0 0 0 rgba(0, 0, 0, 0)",
    "field": "0 1px 2px 0 rgba(0, 0, 0, 0.04)"
  },
  "breakpoint": {
    "sm": "640px",
    "md": "768px",
    "lg": "1024px",
    "xl": "1280px",
    "2xl": "1536px"
  }
} as OrbitTokensRaw;
