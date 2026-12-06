import BrandPreview from "@falak/web/features/org/branding/BrandPreview";
import {
  DEFAULT_BRAND_PRIMARY,
  deriveBrandingTheme,
} from "@falak/web/lib/branding/palette";
import type { Meta, StoryObj } from "@storybook/react-vite";

const meta: Meta<typeof BrandPreview> = {
  title: "Components/BrandPreview",
  component: BrandPreview,
  parameters: { layout: "padded" },
};

export default meta;
type Story = StoryObj<typeof BrandPreview>;

export const Default: Story = {
  args: {
    theme: deriveBrandingTheme(DEFAULT_BRAND_PRIMARY)!,
  },
};

export const Fryto: Story = {
  args: {
    theme: deriveBrandingTheme("#b82132")!,
  },
};
