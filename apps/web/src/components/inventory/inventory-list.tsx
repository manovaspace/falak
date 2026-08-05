"use client";

import type { Item, Movement } from "@fryto/ops-core";
import { computeBalances, formatUnitFa } from "@fryto/ops-core";
import { useMemo, useState } from "react";

interface InventoryListProps {
  items: Item[];
  movements: Movement[];
  onOpenActionSheet: (itemId?: string) => void;
}

const CATEGORY_FA_MAP: Record<string, string> = {
  protein: "مواد پروتئینی",
  produce: "میوه و سبزیجات",
  seafood: "آبزیان و شیلات",
  dairy_eggs: "لبنیات و تخم‌مرغ",
  bakery: "نان و غلات",
  dry_goods: "خواربار خشک",
  oils_fats: "روغن و چربی‌ها",
  sauces_condiments: "سس‌ها و چاشنی‌ها",
  disposables: "ملزومات یکبارمصرف",
  cleaning_chemicals: "مواد شوینده و بهداشتی",
  spices: "ادویه‌جات",
  beverages: "نوشیدنی‌ها",
  packaging: "بسته‌بندی",
  smallwares: "ابزار کوچک آشپزخانه",
  equipment: "تجهیزات صنعتی",
  uniforms: "لباس کار و پوشاک",
  office: "ملزومات اداری",
  other: "سایر متفرقه",
};

export function InventoryList({
  items,
  movements,
  onOpenActionSheet,
}: InventoryListProps) {
  const [search, setSearch] = useState("");
  const [selectedCategory, setSelectedCategory] = useState<string>("ALL");

  const itemBalances = useMemo(() => {
    const map = new Map<string, number>();
    const balances = computeBalances({
      items,
      movements,
      locations: [],
      locationPars: [],
      schemaVersion: 4,
      meta: { seededAt: "" },
    });

    for (const item of items) {
      let total = 0;
      for (const [key, qty] of balances.entries()) {
        if (key.startsWith(`${item.id}:`)) {
          total += qty;
        }
      }
      if (total === 0 && movements.length > 0) {
        for (const m of movements) {
          if (m.itemId === item.id) {
            if (m.type === "receive" || m.type === "adjust") total += m.qty;
            else if (m.type === "issue" || m.type === "waste") total -= m.qty;
          }
        }
      }
      map.set(item.id, total);
    }
    return map;
  }, [items, movements]);

  const categories = useMemo(() => {
    const set = new Set<string>();
    for (const item of items) {
      if (item.categorySlug) set.add(item.categorySlug);
    }
    return Array.from(set);
  }, [items]);

  const filteredItems = useMemo(() => {
    return items.filter((item) => {
      const catLabel = CATEGORY_FA_MAP[item.categorySlug] || item.categorySlug;
      const matchesSearch =
        item.name.toLowerCase().includes(search.toLowerCase()) ||
        catLabel.toLowerCase().includes(search.toLowerCase());

      const matchesCat =
        selectedCategory === "ALL" || item.categorySlug === selectedCategory;

      return matchesSearch && matchesCat;
    });
  }, [items, search, selectedCategory]);

  return (
    <div className="space-y-3">
      {/* Search Input */}
      <div className="relative">
        <span className="absolute right-3.5 top-1/2 -translate-y-1/2 text-slate-400 text-sm">
          🔍
        </span>
        <input
          type="text"
          placeholder="جستجوی کالا..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="w-full bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-2xl pr-10 pl-9 py-2.5 text-xs sm:text-sm font-medium text-slate-900 dark:text-slate-100 placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-[#B82132] shadow-xs"
        />
        {search && (
          <button
            type="button"
            onClick={() => setSearch("")}
            className="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400 text-xs hover:text-slate-600"
          >
            ✕
          </button>
        )}
      </div>

      {/* Category Pills */}
      <div className="flex items-center gap-1.5 overflow-x-auto pb-1 no-scrollbar">
        <button
          type="button"
          onClick={() => setSelectedCategory("ALL")}
          className={`px-3 py-1.5 rounded-full text-xs font-bold whitespace-nowrap transition-all ${
            selectedCategory === "ALL"
              ? "bg-[#B82132] text-white shadow-xs"
              : "bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-100"
          }`}
        >
          همه ({items.length})
        </button>

        {categories.map((cat) => (
          <button
            key={cat}
            type="button"
            onClick={() => setSelectedCategory(cat)}
            className={`px-3 py-1.5 rounded-full text-xs font-bold whitespace-nowrap transition-all ${
              selectedCategory === cat
                ? "bg-[#B82132] text-white shadow-xs"
                : "bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-100"
            }`}
          >
            {CATEGORY_FA_MAP[cat] || cat}
          </button>
        ))}
      </div>

      {/* Streamlined Cards */}
      <div className="space-y-2.5">
        {filteredItems.length === 0 ? (
          <div className="p-8 text-center bg-white dark:bg-slate-900 rounded-2xl border border-dashed border-slate-200 dark:border-slate-800">
            <span className="text-3xl">📦</span>
            <p className="text-xs font-medium text-slate-500 mt-2">
              کالایی یافت نشد.
            </p>
          </div>
        ) : (
          filteredItems.map((item) => {
            const balance = itemBalances.get(item.id) ?? 0;
            const minQty = item.minQty ?? 10;
            const maxVal = Math.max(minQty * 2, 50);
            const progress = Math.min(100, Math.max(0, (balance / maxVal) * 100));

            let borderClass = "border-r-4 border-r-emerald-500";
            let statusTextClass = "text-slate-900 dark:text-slate-100";
            if (balance < 0) {
              borderClass = "border-r-4 border-r-[#B82132]";
              statusTextClass = "text-[#B82132]";
            } else if (balance <= minQty) {
              borderClass = "border-r-4 border-r-amber-500";
              statusTextClass = "text-amber-600 dark:text-amber-400";
            }

            return (
              <div
                key={item.id}
                onClick={() => onOpenActionSheet(item.id)}
                className={`p-3.5 bg-white dark:bg-slate-900 rounded-2xl border border-slate-200/80 dark:border-slate-800 shadow-xs hover:shadow-md transition-all active:scale-[0.98] cursor-pointer space-y-2.5 ${borderClass}`}
              >
                {/* Main Row: Title & Big Stock */}
                <div className="flex items-center justify-between gap-2">
                  <h4 className="font-bold text-slate-900 dark:text-slate-100 text-sm sm:text-base">
                    {item.name}
                  </h4>
                  <div className="text-right">
                    <span className={`text-base sm:text-lg font-bold font-mono ${statusTextClass}`}>
                      {balance}
                    </span>
                    <span className="text-xs text-slate-500 mr-1 font-medium">
                      {formatUnitFa(item.unit)}
                    </span>
                  </div>
                </div>

                {/* Sub-row: Category, Price & Stock Bar */}
                <div className="flex items-center justify-between text-xs text-slate-400 pt-0.5">
                  <div className="flex items-center gap-2">
                    <span className="font-semibold text-slate-600 dark:text-slate-300">
                      {CATEGORY_FA_MAP[item.categorySlug] || item.categorySlug}
                    </span>
                    <span>•</span>
                    <span>
                      {item.unitCostToman
                        ? `${item.unitCostToman.toLocaleString("fa-IR")} تومان`
                        : "قیمت ثبت‌نشده"}
                    </span>
                  </div>

                  <span className="text-[11px]">
                    حد سفارش: {minQty} {formatUnitFa(item.unit)}
                  </span>
                </div>

                {/* Micro Progress Bar */}
                <div className="w-full h-1.5 bg-slate-100 dark:bg-slate-800 rounded-full overflow-hidden">
                  <div
                    className={`h-full rounded-full transition-all duration-300 ${
                      balance < 0
                        ? "bg-[#B82132]"
                        : balance <= minQty
                          ? "bg-amber-500"
                          : "bg-emerald-500"
                    }`}
                    style={{ width: `${progress}%` }}
                  />
                </div>
              </div>
            );
          })
        )}
      </div>
    </div>
  );
}
