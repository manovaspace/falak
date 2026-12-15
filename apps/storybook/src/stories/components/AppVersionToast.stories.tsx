import { AppVersionToast } from "@manovaspace/versioning";
import type { Meta, StoryObj } from "@storybook/react-vite";

const meta: Meta<typeof AppVersionToast> = {
  title: "Components/AppVersionToast",
  component: AppVersionToast,
  parameters: {
    layout: "fullscreen",
  },
  decorators: [
    (Story) => (
      <div className="min-h-screen bg-background p-6 text-sm text-muted-foreground">
        <Story />
      </div>
    ),
  ],
  args: {
    open: true,
    packageVersion: "0.54.0",
    version: "0.55.0",
    pollIntervalMs: 0,
  },
};

export default meta;
type Story = StoryObj<typeof AppVersionToast>;

export const Persian: Story = {
  args: {
    locale: "fa",
  },
  globals: {
    locale: "fa",
  },
};

export const English: Story = {
  args: {
    locale: "en",
  },
  globals: {
    locale: "en",
  },
};
