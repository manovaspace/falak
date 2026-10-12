"use client";

import {
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
  Input,
  Label,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
  Textarea,
} from "@manovaspace/ui";
import { type FormEvent, useCallback, useEffect, useState } from "react";
import { useAuth } from "@/components/auth/auth-provider";
import { DateTimePicker } from "@/components/date-time/date-time-picker";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";

type Category = { id: string; name_fa: string; name_en: string };
type Receipt = {
  id: string;
  title?: string;
  category_id: string;
  category_name_fa: string;
  category_name_en: string;
  entered_amount: string;
  amount_minor_units: string;
  quantity?: string;
  quantity_unit?: string;
  notes?: string;
  purchase_at: string;
  original_filename: string;
  media_type: string;
  file_size: number;
};
type ReceiptPage = {
  items: Receipt[];
  page: number;
  page_size: number;
  total: number;
};
type ReceiptFilters = {
  q: string;
  category_id: string;
  from: string;
  to: string;
};
const EMPTY_FILTERS: ReceiptFilters = {
  q: "",
  category_id: "",
  from: "",
  to: "",
};

const UNITS = ["kg", "g", "l", "ml", "count", "pack"];

export default function ReceiptsPage() {
  const { request, session } = useAuth();
  const { locale } = useLocale();
  const t = useT();
  const [categories, setCategories] = useState<Category[]>([]);
  const [receipts, setReceipts] = useState<Receipt[]>([]);
  const [filterForm, setFilterForm] = useState<ReceiptFilters>(EMPTY_FILTERS);
  const [filters, setFilters] = useState<ReceiptFilters>(EMPTY_FILTERS);
  const [page, setPage] = useState(1);
  const [total, setTotal] = useState(0);
  const [listBusy, setListBusy] = useState(false);
  const [categoryId, setCategoryId] = useState("");
  const [title, setTitle] = useState("");
  const [amount, setAmount] = useState("");
  const [quantity, setQuantity] = useState("");
  const [unit, setUnit] = useState("");
  const [notes, setNotes] = useState("");
  const [purchaseAt, setPurchaseAt] = useState(() => new Date().toISOString());
  const [file, setFile] = useState<File | null>(null);
  const [editing, setEditing] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const canExport = session?.permissions.includes("receipts.export") ?? false;

  const loadReceipts = useCallback(
    async (nextPage: number, append: boolean, selectedFilters = filters) => {
      setListBusy(true);
      const query = new URLSearchParams({
        page: String(nextPage),
        page_size: "50",
      });
      if (selectedFilters.q.trim()) query.set("q", selectedFilters.q.trim());
      if (selectedFilters.category_id)
        query.set("category_id", selectedFilters.category_id);
      if (selectedFilters.from) query.set("from", selectedFilters.from);
      if (selectedFilters.to) query.set("to", selectedFilters.to);
      try {
        const response = await request(`/receipts?${query.toString()}`);
        if (!response.ok) throw new Error("load");
        const result = (await response.json()) as ReceiptPage;
        setReceipts((current) =>
          append ? [...current, ...result.items] : result.items,
        );
        setTotal(result.total);
        setPage(result.page);
      } finally {
        setListBusy(false);
      }
    },
    [filters, request],
  );

  const loadCategories = useCallback(async () => {
    const categoryResponse = await request("/receipt-categories");
    if (!categoryResponse.ok) throw new Error("load");
    setCategories((await categoryResponse.json()) as Category[]);
  }, [request]);

  useEffect(() => {
    void loadCategories().catch(() => setError(t("receipts.loadFailed")));
  }, [loadCategories, t]);

  useEffect(() => {
    void loadReceipts(page, page > 1).catch(() =>
      setError(t("receipts.loadFailed")),
    );
  }, [loadReceipts, page, t]);

  function applyFilters(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");
    setFilters(filterForm);
    setReceipts([]);
    setPage(1);
  }

  function exportUrl() {
    const query = new URLSearchParams();
    if (filters.q.trim()) query.set("q", filters.q.trim());
    if (filters.category_id) query.set("category_id", filters.category_id);
    if (filters.from) query.set("from", filters.from);
    if (filters.to) query.set("to", filters.to);
    return `/receipts/export.csv${query.size ? `?${query.toString()}` : ""}`;
  }

  function resetForm() {
    setEditing(null);
    setTitle("");
    setAmount("");
    setQuantity("");
    setUnit("");
    setNotes("");
    setPurchaseAt(new Date().toISOString());
    setFile(null);
    const input = document.getElementById(
      "receipt-file",
    ) as HTMLInputElement | null;
    if (input) input.value = "";
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError("");
    setMessage("");
    try {
      let response: Response;
      if (editing) {
        response = await request(`/receipts/${editing}`, {
          method: "PUT",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            title,
            category_id: categoryId,
            amount,
            quantity,
            quantity_unit: unit,
            notes,
            purchase_at: purchaseAt,
          }),
        });
      } else {
        if (!file) throw new Error(t("receipts.fileRequired"));
        const form = new FormData();
        form.set("category_id", categoryId);
        form.set("amount", amount);
        form.set("purchase_at", purchaseAt);
        form.set("file", file);
        if (title.trim()) form.set("title", title.trim());
        if (quantity) form.set("quantity", quantity);
        if (unit) form.set("quantity_unit", unit);
        if (notes.trim()) form.set("notes", notes.trim());
        response = await request("/receipts", { method: "POST", body: form });
      }
      if (!response.ok) {
        const body = (await response.json().catch(() => null)) as {
          message?: string;
        } | null;
        throw new Error(body?.message || t("receipts.saveFailed"));
      }
      resetForm();
      setReceipts([]);
      await loadCategories();
      if (page !== 1) setPage(1);
      else await loadReceipts(1, false);
      setMessage(t("receipts.saved"));
    } catch (cause) {
      setError(
        cause instanceof Error ? cause.message : t("receipts.saveFailed"),
      );
    } finally {
      setBusy(false);
    }
  }

  function edit(receipt: Receipt) {
    setEditing(receipt.id);
    setCategoryId(receipt.category_id);
    setTitle(receipt.title ?? "");
    setAmount(receipt.entered_amount);
    setQuantity(receipt.quantity ?? "");
    setUnit(receipt.quantity_unit ?? "");
    setNotes(receipt.notes ?? "");
    setPurchaseAt(receipt.purchase_at);
    setFile(null);
    window.scrollTo({ top: 0, behavior: "smooth" });
  }

  async function download(path: string, filename: string) {
    const response = await request(path);
    if (!response.ok) {
      setError(t("receipts.downloadFailed"));
      return;
    }
    const blob = await response.blob();
    const url = URL.createObjectURL(blob);
    const anchor = document.createElement("a");
    anchor.href = url;
    anchor.download = filename;
    anchor.click();
    URL.revokeObjectURL(url);
  }

  const roleCanRead = session?.permissions.includes("receipts.read") ?? false;
  if (!roleCanRead)
    return (
      <AppShell>
        <Card>
          <CardHeader>
            <CardTitle>{t("receipts.title")}</CardTitle>
            <CardDescription>{t("receipts.noAccess")}</CardDescription>
          </CardHeader>
        </Card>
      </AppShell>
    );

  return (
    <AppShell>
      <div className="space-y-6">
        <div className="flex flex-wrap items-end justify-between gap-3">
          <div>
            <h1 className="text-2xl font-bold">{t("receipts.title")}</h1>
            <p className="mt-1 text-sm text-muted-foreground">
              {t("receipts.subtitle")}
            </p>
          </div>
          {canExport ? (
            <Button
              variant="outline"
              onClick={() => void download(exportUrl(), "fryto-receipts.csv")}
            >
              {t("receipts.export")}
            </Button>
          ) : null}
        </div>

        <Card>
          <CardContent className="pt-6">
            <form
              className="grid gap-3 md:grid-cols-2 xl:grid-cols-5"
              onSubmit={applyFilters}
            >
              <div className="grid gap-2 text-sm font-medium md:col-span-2 xl:col-span-1">
                <Label htmlFor="receipt-filter-query">
                  {t("receipts.search")}
                </Label>
                <Input
                  id="receipt-filter-query"
                  value={filterForm.q}
                  maxLength={200}
                  onChange={(event) =>
                    setFilterForm((current) => ({
                      ...current,
                      q: event.target.value,
                    }))
                  }
                />
              </div>
              <div className="grid gap-2 text-sm font-medium">
                <Label htmlFor="receipt-filter-category">
                  {t("receipts.category")}
                </Label>
                <Select
                  value={filterForm.category_id || "all"}
                  onValueChange={(value) =>
                    setFilterForm((current) => ({
                      ...current,
                      category_id: value === "all" ? "" : value,
                    }))
                  }
                >
                  <SelectTrigger id="receipt-filter-category">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="all">{t("common.all")}</SelectItem>
                    {categories.map((category) => (
                      <SelectItem key={category.id} value={category.id}>
                        {locale === "fa" ? category.name_fa : category.name_en}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="grid gap-2 text-sm font-medium">
                <Label htmlFor="receipt-filter-from">
                  {t("receipts.fromDate")}
                </Label>
                <Input
                  id="receipt-filter-from"
                  type="date"
                  value={filterForm.from}
                  onChange={(event) =>
                    setFilterForm((current) => ({
                      ...current,
                      from: event.target.value,
                    }))
                  }
                />
              </div>
              <div className="grid gap-2 text-sm font-medium">
                <Label htmlFor="receipt-filter-to">
                  {t("receipts.toDate")}
                </Label>
                <Input
                  id="receipt-filter-to"
                  type="date"
                  value={filterForm.to}
                  onChange={(event) =>
                    setFilterForm((current) => ({
                      ...current,
                      to: event.target.value,
                    }))
                  }
                />
              </div>
              <div className="flex items-end gap-2">
                <Button type="submit" disabled={listBusy}>
                  {t("receipts.applyFilters")}
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  disabled={listBusy}
                  onClick={() => {
                    setFilterForm(EMPTY_FILTERS);
                    setFilters(EMPTY_FILTERS);
                    setReceipts([]);
                    setPage(1);
                  }}
                >
                  {t("receipts.clearFilters")}
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>
              {editing ? t("receipts.edit") : t("receipts.add")}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <form className="grid gap-4 md:grid-cols-2" onSubmit={submit}>
              <div className="grid gap-2 text-sm font-medium">
                <Label htmlFor="receipt-title">
                  {t("receipts.titleField")}
                </Label>
                <Input
                  id="receipt-title"
                  value={title}
                  onChange={(event) => setTitle(event.target.value)}
                  maxLength={200}
                />
              </div>
              <div className="grid gap-2 text-sm font-medium">
                <Label htmlFor="receipt-category">
                  {t("receipts.category")}
                </Label>
                <Select
                  value={categoryId}
                  onValueChange={setCategoryId}
                  required
                >
                  <SelectTrigger id="receipt-category">
                    <SelectValue placeholder={t("receipts.selectCategory")} />
                  </SelectTrigger>
                  <SelectContent>
                    {categories.map((category) => (
                      <SelectItem key={category.id} value={category.id}>
                        {locale === "fa" ? category.name_fa : category.name_en}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
              <div className="grid gap-2 text-sm font-medium">
                <Label htmlFor="receipt-price">{t("receipts.price")}</Label>
                <div className="relative">
                  <Input
                    id="receipt-price"
                    inputMode="decimal"
                    required
                    value={amount}
                    onChange={(event) => setAmount(event.target.value)}
                    placeholder="0"
                  />
                  <span className="pointer-events-none absolute inset-y-0 end-3 flex items-center text-xs text-muted-foreground">
                    {t("receipts.toman")}
                  </span>
                </div>
                <span className="text-xs text-muted-foreground">
                  {t("receipts.rialNote")}
                </span>
              </div>
              <div className="grid grid-cols-[1fr_8rem] gap-2">
                <div className="grid gap-2 text-sm font-medium">
                  <Label htmlFor="receipt-quantity">
                    {t("receipts.quantity")}
                  </Label>
                  <Input
                    id="receipt-quantity"
                    inputMode="decimal"
                    value={quantity}
                    onChange={(event) => setQuantity(event.target.value)}
                    placeholder={t("receipts.optional")}
                  />
                </div>
                <div className="grid gap-2 text-sm font-medium">
                  <Label htmlFor="receipt-unit">{t("receipts.unit")}</Label>
                  <Select
                    value={unit || "none"}
                    onValueChange={(value) =>
                      setUnit(value === "none" ? "" : value)
                    }
                  >
                    <SelectTrigger id="receipt-unit">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="none">—</SelectItem>
                      {UNITS.map((value) => (
                        <SelectItem key={value} value={value}>
                          {t(`receipts.units.${value}` as "receipts.units.kg")}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
              </div>
              <div className="grid gap-2 text-sm font-medium">
                <span>{t("receipts.purchaseAt")}</span>
                <DateTimePicker
                  value={purchaseAt}
                  onValueChange={setPurchaseAt}
                  timeZone="Asia/Tehran"
                  dateLabel={t("receipts.date")}
                  timeLabel={t("receipts.time")}
                />
              </div>
              <div className="grid gap-2 text-sm font-medium">
                <Label htmlFor="receipt-file">{t("receipts.file")}</Label>
                <Input
                  id="receipt-file"
                  type="file"
                  accept="application/pdf,image/jpeg,image/png"
                  disabled={Boolean(editing)}
                  required={!editing}
                  onChange={(event) => setFile(event.target.files?.[0] ?? null)}
                />
                {editing ? (
                  <span className="text-xs text-muted-foreground">
                    {t("receipts.keepFile")}
                  </span>
                ) : null}
              </div>
              <div className="grid gap-2 text-sm font-medium md:col-span-2">
                <Label htmlFor="receipt-notes">{t("receipts.notes")}</Label>
                <Textarea
                  id="receipt-notes"
                  value={notes}
                  onChange={(event) => setNotes(event.target.value)}
                  rows={3}
                />
              </div>
              {error ? (
                <p
                  className="text-sm text-destructive md:col-span-2"
                  role="alert"
                >
                  {error}
                </p>
              ) : null}
              {message ? (
                <p
                  className="text-sm text-green-700 md:col-span-2"
                  role="status"
                >
                  {message}
                </p>
              ) : null}
              <div className="flex gap-2 md:col-span-2">
                <Button
                  type="submit"
                  disabled={busy || categories.length === 0}
                >
                  {busy
                    ? t("common.loading")
                    : editing
                      ? t("common.save")
                      : t("receipts.save")}
                </Button>
                {editing ? (
                  <Button type="button" variant="outline" onClick={resetForm}>
                    {t("common.cancel")}
                  </Button>
                ) : null}
              </div>
            </form>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>{t("receipts.list")}</CardTitle>
            <CardDescription>
              {t("receipts.listHint")} · {receipts.length} / {total}
            </CardDescription>
          </CardHeader>
          <CardContent className="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{t("receipts.titleField")}</TableHead>
                  <TableHead>{t("receipts.category")}</TableHead>
                  <TableHead>{t("receipts.price")}</TableHead>
                  <TableHead>{t("receipts.purchaseAt")}</TableHead>
                  <TableHead>{t("receipts.file")}</TableHead>
                  <TableHead>{t("common.edit")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {receipts.length ? (
                  receipts.map((receipt) => (
                    <TableRow key={receipt.id}>
                      <TableCell>{receipt.title || "—"}</TableCell>
                      <TableCell>
                        {locale === "fa"
                          ? receipt.category_name_fa
                          : receipt.category_name_en}
                      </TableCell>
                      <TableCell>
                        {new Intl.NumberFormat(
                          locale === "fa" ? "fa-IR" : "en-US",
                        ).format(Number(receipt.entered_amount))}{" "}
                        {t("receipts.toman")}
                      </TableCell>
                      <TableCell>
                        {new Intl.DateTimeFormat(
                          locale === "fa" ? "fa-IR-u-ca-persian" : "en-GB",
                          {
                            dateStyle: "medium",
                            timeStyle: "short",
                            timeZone: "Asia/Tehran",
                          },
                        ).format(new Date(receipt.purchase_at))}
                      </TableCell>
                      <TableCell>
                        <Button
                          variant="link"
                          className="h-auto p-0"
                          onClick={() =>
                            void download(
                              `/receipts/${receipt.id}/file`,
                              receipt.original_filename,
                            )
                          }
                        >
                          {receipt.original_filename}
                        </Button>
                      </TableCell>
                      <TableCell>
                        <Button
                          variant="outline"
                          size="sm"
                          onClick={() => edit(receipt)}
                        >
                          {t("common.edit")}
                        </Button>
                      </TableCell>
                    </TableRow>
                  ))
                ) : (
                  <TableRow>
                    <TableCell
                      colSpan={6}
                      className="py-8 text-center text-muted-foreground"
                    >
                      {t("receipts.empty")}
                    </TableCell>
                  </TableRow>
                )}
              </TableBody>
            </Table>
            {receipts.length < total ? (
              <div className="flex justify-center pt-4">
                <Button
                  variant="outline"
                  disabled={listBusy}
                  onClick={() => setPage(page + 1)}
                >
                  {listBusy ? t("common.loading") : t("receipts.loadMore")}
                </Button>
              </div>
            ) : null}
          </CardContent>
        </Card>
      </div>
    </AppShell>
  );
}
