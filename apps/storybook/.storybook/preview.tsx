import { client } from "@falak/core/api/generated/client";
import { DialogProvider } from "@falak/web/components/Dialog";
import { resetForTests } from "@falak/web/lib/auth-client";
import { clearBrandingImages } from "@falak/web/lib/branding/images";
import { clearCachedBranding } from "@falak/web/lib/branding/theme";
import { I18nProvider, type Locale } from "@falak/web/lib/i18n";
import { ShellTitleProvider } from "@falak/web/lib/shell-title";
import { brandTokens } from "@falak/web/lib/tokens.generated";
import { KitLocaleBridge } from "@falak/web/shared/kit-locale";
import { queryClient } from "@falak/web/shared/query-client";
import { DirectionProvider, TokenProvider } from "@manovaspace/ui";
import { withThemeByClassName } from "@storybook/addon-themes";
import type { Preview } from "@storybook/react-vite";
import { QueryClientProvider } from "@tanstack/react-query";
import {
  type FalakMockOptions,
  installFalakApiMock,
} from "../src/mocks/fetch-mock";
import type { BrandPreset } from "../src/mocks/fixtures";
import {
  resetStorybookRouter,
  type StorybookRouterState,
} from "../src/shims/next-navigation";

import "../src/styles.css";

// Storybook stories should surface mocked error states immediately without retry backoff.
queryClient.setDefaultOptions({
  ...queryClient.getDefaultOptions(),
  queries: {
    ...queryClient.getDefaultOptions().queries,
    retry: false,
  },
});

declare module "@storybook/react-vite" {
  interface Parameters {
    falakMock?: FalakMockOptions;
    falakRouter?: Partial<StorybookRouterState>;
    falakStandaloneLayout?: boolean;
  }
}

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
    a11y: { test: "error" },
    viewport: {
      options: {
        phone: {
          name: "Phone 390",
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
  globalTypes: {
    locale: {
      name: "Locale",
      description: "Language and reading direction",
      defaultValue: "fa",
      toolbar: {
        icon: "globe",
        items: [
          { value: "fa", title: "فارسی (RTL)" },
          { value: "en", title: "English (LTR)" },
        ],
        dynamicTitle: true,
      },
    },
    brand: {
      name: "Brand",
      description: "Tenant branding preset",
      defaultValue: "default",
      toolbar: {
        icon: "paintbrush",
        items: [
          { value: "default", title: "Platform (#2563eb)" },
          { value: "fryto", title: "Fryto (#B82132)" },
        ],
        dynamicTitle: true,
      },
    },
  },
  decorators: [
    (Story, context) => {
      const locale = (context.globals.locale ?? "fa") as Locale;
      const brand = (context.globals.brand ?? "default") as BrandPreset;
      const dir = locale === "fa" ? "rtl" : "ltr";

      try {
        localStorage.setItem("falak-locale", locale);
      } catch {}
      if (typeof document !== "undefined") {
        document.documentElement.lang = locale;
        document.documentElement.dir = dir;
      }

      resetForTests();
      client.setConfig({ baseUrl: "" });
      queryClient.clear();
      clearBrandingImages();
      clearCachedBranding();
      resetStorybookRouter(context.parameters.falakRouter);
      installFalakApiMock({
        brand,
        ...context.parameters.falakMock,
      });

      const key = `${context.id}-${locale}-${brand}`;

      return (
        <div
          key={key}
          dir={dir}
          className="min-h-screen bg-background text-foreground"
        >
          <TokenProvider brandTokens={brandTokens}>
            <DirectionProvider direction={dir}>
              <QueryClientProvider client={queryClient}>
                {context.parameters.falakStandaloneLayout ? (
                  <Story />
                ) : (
                  <I18nProvider>
                    <KitLocaleBridge>
                      <DialogProvider>
                        <ShellTitleProvider>
                          <Story />
                        </ShellTitleProvider>
                      </DialogProvider>
                    </KitLocaleBridge>
                  </I18nProvider>
                )}
              </QueryClientProvider>
            </DirectionProvider>
          </TokenProvider>
        </div>
      );
    },
    withThemeByClassName({
      themes: { light: "", dark: "dark" },
      defaultTheme: "light",
      parentSelector: "html",
    }),
  ],
};

export default preview;
