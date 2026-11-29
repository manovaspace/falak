import { EntityPickerSheet } from "@falak/web/components/wizards/EntityPicker";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { useState } from "react";

const SAMPLE_OPTIONS = [
  {
    id: "acc-1",
    label: "علیرضا جعفرتاش — بانک ملت",
    description: "۶۱۰۴-۳۳۷۸-۱۲۳۴-۵۶۷۸",
    icon: "wallet" as const,
  },
  {
    id: "acc-2",
    label: "حساب جاری فرایتو — بانک سامان",
    description: "۶۲۱۹-۸۶۱۰-۹۸۷۶-۵۴۳۲",
    icon: "wallet" as const,
  },
  {
    id: "acc-3",
    label: "تنخواه آشپزخانه",
    description: "پرداخت نقدی روزانه",
    icon: "wallet" as const,
  },
];

function SinglePickerHarness() {
  const [query, setQuery] = useState("");
  const [selectedId, setSelectedId] = useState<string | null>("acc-1");
  const filtered = SAMPLE_OPTIONS.filter((o) =>
    query.trim() ? o.label.includes(query.trim()) : true,
  );
  return (
    <EntityPickerSheet
      open
      onClose={() => {}}
      title="انتخاب حساب"
      searchPlaceholder="جستجوی حساب…"
      query={query}
      onQueryChange={setQuery}
      options={filtered}
      selectedId={selectedId}
      onSelect={setSelectedId}
      noneOption={{ label: "بدون حساب" }}
      addLabel="افزودن حساب"
      onAdd={() => {}}
    />
  );
}

function MultiPickerHarness() {
  const [query, setQuery] = useState("");
  const [selectedIds, setSelectedIds] = useState<string[]>(["acc-1", "acc-2"]);
  const filtered = SAMPLE_OPTIONS.filter((o) =>
    query.trim() ? o.label.includes(query.trim()) : true,
  );
  return (
    <EntityPickerSheet
      open
      onClose={() => {}}
      title="انتخاب حساب‌ها"
      searchPlaceholder="جستجو…"
      query={query}
      onQueryChange={setQuery}
      options={filtered}
      multi={{
        selectedIds,
        onToggle: (id) =>
          setSelectedIds((prev) =>
            prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id],
          ),
        confirmLabel: `تایید (${selectedIds.length})`,
        onConfirm: () => {},
      }}
    />
  );
}

const meta: Meta<typeof EntityPickerSheet> = {
  title: "Components/EntityPicker",
  component: EntityPickerSheet,
  parameters: { layout: "fullscreen" },
};

export default meta;
type Story = StoryObj<typeof EntityPickerSheet>;

export const SingleSelect: Story = {
  render: () => <SinglePickerHarness />,
};

export const MultiSelect: Story = {
  render: () => <MultiPickerHarness />,
};
