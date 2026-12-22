import Icon from "@falak/web/components/Icon";
import { AppListPage } from "@falak/web/components/page/AppListPage";
import { TransactionRow } from "@falak/web/features/finance/transactions/TransactionRow";
import { singleField } from "@falak/web/lib/list/filter-fields";
import { RowList } from "@manovaspace/ui";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { useState } from "react";
import { MOCK_UI_TRANSACTIONS } from "../../mocks/fixtures";

function SampleListPage({ mode }: { mode: "ready" | "empty" | "loading" }) {
  const [query, setQuery] = useState("");
  const [sort, setSort] = useState("newest");
  const [status, setStatus] = useState("all");

  const items = mode === "ready" ? MOCK_UI_TRANSACTIONS : [];
  const filtered = items.filter((e) =>
    query.trim() ? (e.title ?? "").includes(query.trim()) : true,
  );

  return (
    <AppListPage
      title="خریدها"
      addAction={{
        label: "ثبت خرید جدید",
        icon: <Icon name="plus" />,
        onClick: () => {},
      }}
      search={{
        id: "storybook-transactions-search",
        value: query,
        onValueChange: setQuery,
        placeholder: `جستجو در ${filtered.length} خرید`,
      }}
      sort={{
        value: sort,
        onValueChange: setSort,
        options: [
          { value: "newest", label: "جدیدترین" },
          { value: "amount_desc", label: "بیشترین مبلغ" },
        ],
      }}
      filters={{
        chips:
          status !== "all"
            ? [
                {
                  id: "status",
                  label: "پرداخت‌نشده",
                  onRemove: () => setStatus("all"),
                },
              ]
            : [],
        activeCount: status !== "all" ? 1 : 0,
        resultCount: filtered.length,
        sheet: {
          fields: [
            singleField({
              id: "status",
              label: "وضعیت",
              value: status,
              allValue: "all",
              options: [
                { value: "all", label: "همه" },
                { value: "unpaid", label: "پرداخت‌نشده" },
              ],
              onChange: setStatus,
            }),
          ],
          onReset: () => setStatus("all"),
        },
      }}
    >
      {mode === "loading" ? (
        <div className="p-4 text-sm text-muted-foreground">
          در حال بارگذاری…
        </div>
      ) : filtered.length === 0 ? (
        <div className="p-8 text-center text-sm text-muted-foreground">
          هنوز خریدی ثبت نشده است.
        </div>
      ) : (
        <RowList variant="inset">
          {filtered.map((transaction) => (
            <TransactionRow
              key={transaction.id}
              transaction={transaction}
              onOpen={() => {}}
            />
          ))}
        </RowList>
      )}
    </AppListPage>
  );
}

const meta: Meta<typeof AppListPage> = {
  title: "Components/AppListPage",
  component: AppListPage,
  parameters: { layout: "fullscreen" },
};

export default meta;
type Story = StoryObj<typeof AppListPage>;

export const Ready: Story = {
  render: () => <SampleListPage mode="ready" />,
};

export const Empty: Story = {
  render: () => <SampleListPage mode="empty" />,
};

export const Loading: Story = {
  render: () => <SampleListPage mode="loading" />,
};
