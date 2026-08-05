"use client";

import type { Item, Movement } from "@fryto/ops-core";
import { computeBalances } from "@fryto/ops-core";
import { useMemo, useState } from "react";

interface InventoryListProps {
  items: Item[];
  movements: Movement[];
  onOpenActionSheet: (itemId?: string) => void;
}

export function InventoryList({
  items,
  movements,
  onOpenActionSheet,
}: InventoryListProps) {
  const [search, setSearch] = useState("");
  const [selectedCategory, setSelectedCategory] = useState<string>("ALL");

  // Compute stock balance map per item
  const itemBalances = useMemo(() => {
    const map = new Map<string, number>();
    const balances = computeBalances({
      items,
      movements,
      locations: [],
      locationPars: [],
      schemaVersion: 3,
      meta: { seededAt: "" },
    });

    for (const item of items) {
      let total = 0;
      for (const [key, qty] of balances.entries()) {
        if (key.startsWith(`${item.id}:`)) {
          total += qty;
        }
      }
      // If balance key map was empty, sum movements directly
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

  // Extract unique categories
  const categories = useMemo(() => {
    const set = new Set<string>();
    for (const item of items) {
      if (item.categorySlug) set.add(item.categorySlug);
    }
    return Array.from(set);
  }, [items]);

  // Filtered items
  const filteredItems = useMemo(() => {
    return items.filter((item) => {
      const matchesSearch =
        item.name.toLowerCase().includes(search.toLowerCase()) ||
        item.id.toLowerCase().includes(search.toLowerCase());

      const matchesCat =
        selectedCategory === "ALL" || item.categorySlug === selectedCategory;

      return matchesSearch && matchesCat;
    });
  }, [items, search, selectedCategory]);

  return (
    <div className="space-y-4">
      {/* Search Bar & Instant Filter */}
      <div className="relative">
        <span className="absolute right-3.5 top-1/2 -translate-y-1/2 text-slate-400">
          🔍
        </span>
        <input
          type="text"
          placeholder="جستجوی کالا، کد SKU یا دسته‌بندی..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="w-full bg-white dark:bg-slate-800/90 border border-slate-200 dark:border-slate-700 rounded-xl pr-10 pl-9 py-2.5 text-xs sm:text-sm font-medium text-slate-900 dark:text-slate-100 placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-[#B82132] shadow-xs"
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

      {/* Category Filter Pills */}
      <div className="flex items-center gap-1.5 overflow-x-auto pb-1 no-scrollbar">
        <button
          type="button"
          onClick={() => setSelectedCategory("ALL")}
          className={`px-3 py-1.5 rounded-full text-xs font-bold whitespace-nowrap transition-all ${
            selectedCategory === "ALL"
              ? "bg-[#B82132] text-white shadow-xs"
              : "bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-200 dark:hover:bg-slate-700"
          }`}
        >
          همه کالاها ({items.length})
        </button>

        {categories.map((cat) => (
          <button
            key={cat}
            type="button"
            onClick={() => setSelectedCategory(cat)}
            className={`px-3 py-1.5 rounded-full text-xs font-bold whitespace-nowrap transition-all ${
              selectedCategory === cat
                ? "bg-[#B82132] text-white shadow-xs"
                : "bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 hover:bg-slate-200 dark:hover:bg-slate-700"
            }`}
          >
            {cat}
          </button>
        ))}
      </div>

      {/* SKU Cards Grid */}
      <div className="space-y-3">
        {filteredItems.length === 0 ? (
          <div className="p-8 text-center bg-white dark:bg-slate-800/40 rounded-2xl border border-dashed border-slate-200 dark:border-slate-700">
            <span className="text-3xl">📦</span>
            <p className="text-sm font-medium text-slate-500 dark:text-slate-400 mt-2">
              کالایی با این مشخصات یافت نشد.
            </p>
          </div>
        ) : (
          filteredItems.map((item) => {
            const balance = itemBalances.get(item.id) ?? 0;
            const minQty = item.minQty ?? 10;
            const warnQty = item.warnQty ?? minQty * 1.5;

            // Reorder Status Determination
            let status: "normal" | "low" | "negative" = "normal";
            if (balance < 0) {
              status = "negative";
            } else if (balance <= minQty) {
              status = "low";
            }

            // Progress percentage calculation
            const maxVal = Math.max(warnQty * 1.5, 50);
            const progress = Math.min(100, Math.max(0, (balance / maxVal) * 100));

            return (
              <div
                key={item.id}
                className="p-4 bg-white dark:bg-slate-800/90 rounded-2xl border border-slate-200 dark:border-slate-700/80 shadow-xs hover:shadow-md transition-all space-y-3"
              >
                <div className="flex items-start justify-between gap-2">
                  <div className="space-y-1">
                    <div className="flex items-center gap-2">
                      <h4 className="font-bold text-slate-900 dark:text-slate-100 text-sm sm:text-base">
                        {item.name}
                      </h4>
                      {/* Category Tag */}
                      <span className="text-[10px] font-semibold bg-slate-100 dark:bg-slate-700 text-slate-600 dark:text-slate-300 px-2 py-0.5 rounded-md">
                        {item.categorySlug}
                      </span>
                    </div>

                    <p className="text-xs text-slate-400">
                      کد SKU: <code className="font-mono text-slate-600 dark:text-slate-300">{item.id}</code>
                    </p>
                  </div>

                  {/* Reorder Alert Status Pill */}
                  {status === "negative" ? (
                    <span className="inline-flex items-center gap-1 bg-red-100 dark:bg-red-950/80 text-[#B82132] dark:text-red-400 text-xs font-bold px-2.5 py-1 rounded-full border border-red-200 dark:border-red-900">
                      <span className="w-1.5 h-1.5 rounded-full bg-[#B82132] animate-ping" />
                      موجودی منفی ({balance} {item.unit})
                    </span>
                  ) : status === "low" ? (
                    <span className="inline-flex items-center gap-1 bg-amber-100 dark:bg-amber-950/80 text-amber-700 dark:text-amber-400 text-xs font-bold px-2.5 py-1 rounded-full border border-amber-200 dark:border-amber-900">
                      <span>⚠️</span>
                      کمبود موجودی ({balance} {item.unit})
                    </span>
                  ) : (
                    <span className="inline-flex items-center gap-1 bg-emerald-100 dark:bg-emerald-950/80 text-emerald-700 dark:text-emerald-400 text-xs font-bold px-2.5 py-1 rounded-full border border-emerald-200 dark:border-emerald-900">
                      <span>✓</span>
                      سالم ({balance} {item.unit})
                    </span>
                  )}
                </div>

                {/* Progress Bar & Balance Info */}
                <div className="space-y-1">
                  <div className="flex justify-between text-xs font-semibold">
                    <span className="text-slate-500 dark:text-slate-400">
                      حد سفارش: {minQty} {item.unit}
                    </span>
                    <span
                      className={`font-bold ${
                        status === "negative"
                          ? "text-[#B82132]"
                          : status === "low"
                            ? "text-amber-600"
                            : "text-slate-800 dark:text-slate-200"
                      }`}
                    >
                      {balance} / {Math.round(maxVal)} {item.unit}
                    </span>
                  </div>

                  <div className="w-full h-2.5 bg-slate-100 dark:bg-slate-700/80 rounded-full overflow-hidden">
                    <div
                      className={`h-full rounded-full transition-all duration-300 ${
                        status === "negative"
                          ? "bg-[#B82132]"
                          : status === "low"
                            ? "bg-amber-500"
                            : "bg-emerald-500"
                      }`}
                      style={{ width: `${progress}%` }}
                    />
                  </div>
                </div>

                {/* Card Action footer */}
                <div className="flex items-center justify-between pt-1">
                  <span className="text-[11px] text-slate-400">
                    قیمت واحد: {item.unitCostToman ? `${item.unitCostToman.toLocaleString("fa-IR")} تومان` : "ثبت‌نشده"}
                  </span>
                  <button
                    type="button"
                    onClick={() => onOpenActionSheet(item.id)}
                    className="px-3 py-1.5 bg-[#B82132]/10 hover:bg-[#B82132] text-[#B82132] hover:text-white dark:bg-[#B82132]/20 text-xs font-bold rounded-xl transition-colors flex items-center gap-1.5"
                  >
                    <span>⚡</span>
                    <span>ثبت سریع حرکت</span>
                  </button>
                </div>
              </div>
            );
          })
        )}
      </div>
    </div>
  );
}
