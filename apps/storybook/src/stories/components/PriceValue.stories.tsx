import { PriceValue } from "@falak/web/components/PriceValue";
import { TransactionPaymentProgress } from "@falak/web/features/finance/transactions/TransactionPaymentProgress";
import { useI18n } from "@falak/web/lib/i18n";
import type { Meta, StoryObj } from "@storybook/react-vite";

function PriceAndProgressShowcase() {
  const { locale } = useI18n();
  return (
    <div className="mx-auto grid max-w-md gap-6 p-6">
      <div className="grid gap-1">
        <span className="text-xs text-muted-foreground">PriceValue</span>
        <div className="text-2xl font-bold text-foreground">
          <PriceValue amount={12_500_000} locale={locale} />{" "}
          <span className="text-sm font-normal text-muted-foreground">
            {locale === "fa" ? "تومان" : "Toman"}
          </span>
        </div>
      </div>
      <div className="grid gap-2">
        <span className="text-xs text-muted-foreground">
          Default progress (45%)
        </span>
        <TransactionPaymentProgress
          paid={4_500_000}
          total={10_000_000}
          locale={locale}
        />
      </div>
      <div className="grid gap-2">
        <span className="text-xs text-muted-foreground">
          Compact complete (100%)
        </span>
        <TransactionPaymentProgress
          paid={3_200_000}
          total={3_200_000}
          locale={locale}
          variant="compact"
        />
      </div>
    </div>
  );
}

const meta: Meta<typeof PriceValue> = {
  title: "Components/PriceValue",
  component: PriceValue,
  parameters: { layout: "padded" },
};

export default meta;
type Story = StoryObj<typeof PriceValue>;

export const AmountsAndProgress: Story = {
  render: () => <PriceAndProgressShowcase />,
};
