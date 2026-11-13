import { TokenProvider } from "@manovaspace/ui";
import { withThemeByClassName } from "@storybook/addon-themes";
import type { Preview } from "@storybook/react-vite";
import { QueryClientProvider } from "@tanstack/react-query";
import { queryClient } from "../src/lib/data/query-client";
import { I18nProvider } from "../src/lib/i18n";
import { tokens } from "../src/lib/tokens.generated";
import "../src/app/globals.css";

const preview: Preview = {
  parameters: {
    layout: "fullscreen",
    controls: {
      matchers: {
        color: /(background|color)$/i,
        date: /Date$/i,
      },
    },
    docs: { toc: true },
    viewport: {
      options: {
        mobile: {
          name: "Mobile 390",
          styles: { width: "390px", height: "844px" },
        },
        tablet: {
          name: "Tablet 768",
          styles: { width: "768px", height: "1024px" },
        },
        desktop: {
          name: "Desktop 1440",
          styles: { width: "1440px", height: "900px" },
        },
      },
    },
  },
  initialGlobals: {
    viewport: { value: "mobile", isRotated: false },
  },
  decorators: [
    (Story) => (
      <TokenProvider initialTokens={tokens}>
        <QueryClientProvider client={queryClient}>
          <I18nProvider>
            <div className="min-h-screen bg-background text-foreground p-4">
              <Story />
            </div>
          </I18nProvider>
        </QueryClientProvider>
      </TokenProvider>
    ),
    withThemeByClassName({
      themes: { light: "", dark: "dark" },
      defaultTheme: "light",
      parentSelector: "html",
    }),
  ],
};

export default preview;
