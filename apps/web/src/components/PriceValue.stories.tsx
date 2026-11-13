import type { Meta, StoryObj } from "@storybook/react-vite";
import { PriceValue } from "./PriceValue";

const meta = {
  title: "Falak/Shared/PriceValue",
  component: PriceValue,
  args: { amount: 12_400_000, locale: "fa" },
} satisfies Meta<typeof PriceValue>;

export default meta;
type Story = StoryObj<typeof meta>;

export const Persian: Story = {};
export const English: Story = { args: { locale: "en" } };
export const Zero: Story = { args: { amount: 0 } };
