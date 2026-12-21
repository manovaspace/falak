"use client";

import type {
  MoneyAccount,
  PaymentMethodAccount,
  SalesChannel,
  SalesPaymentMethod,
  Site,
} from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  Field,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useEffect, useState } from "react";
import { IconButton } from "../../../components/ui";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import { useSaveSiteMappings } from "../api/settings";

const NO_CHANNEL = "none";

type MappingRow = {
  key: string;
  channelId: string | null;
  paymentMethod: string;
  moneyAccountId: string;
};

let nextRowKey = 0;
function makeKey() {
  nextRowKey += 1;
  return `map-${nextRowKey}`;
}

export type SalesMappingsCardProps = {
  sites: Site[];
  siteId: string;
  onSelectSite: (id: string) => void;
  channels: SalesChannel[];
  paymentMethods: SalesPaymentMethod[];
  moneyAccounts: MoneyAccount[];
  mappings: PaymentMethodAccount[];
  canEdit: boolean;
};

/** Per-site mapping of payment methods (and optional channels) to money accounts. */
export default function SalesMappingsCard({
  sites,
  siteId,
  onSelectSite,
  channels,
  paymentMethods,
  moneyAccounts,
  mappings,
  canEdit,
}: SalesMappingsCardProps) {
  const { t, locale } = useI18n();
  const [rows, setRows] = useState<MappingRow[]>([]);
  const [notice, setNotice] = useState<MessageKey | null>(null);
  const [error, setError] = useState<MessageKey | null>(null);
  const save = useSaveSiteMappings();

  useEffect(() => {
    setRows(
      mappings.map((m) => ({
        key: m.id,
        channelId: m.channel_id ?? null,
        paymentMethod: m.payment_method,
        moneyAccountId: m.money_account_id,
      })),
    );
    setNotice(null);
    setError(null);
  }, [mappings]);

  const methodLabel = (key: string) => {
    const found = paymentMethods.find((m) => m.key === key);
    if (!found) return key;
    return locale === "fa" ? found.name_fa : found.name_en;
  };
  const channelLabel = (id: string | null) =>
    id === null
      ? t("dayCloseNoChannel")
      : (channels.find((c) => c.id === id)?.name ?? id);
  const accountLabel = (id: string) =>
    moneyAccounts.find((a) => a.id === id)?.label ??
    t("salesMappingPickAccount");

  const updateRow = (key: string, patch: Partial<MappingRow>) =>
    setRows((prev) =>
      prev.map((row) => (row.key === key ? { ...row, ...patch } : row)),
    );

  const addRow = () =>
    setRows((prev) => [
      ...prev,
      {
        key: makeKey(),
        channelId: null,
        paymentMethod: paymentMethods[0]?.key ?? "cash",
        moneyAccountId: moneyAccounts[0]?.id ?? "",
      },
    ]);

  const removeRow = (key: string) =>
    setRows((prev) => prev.filter((row) => row.key !== key));

  async function handleSave() {
    if (!siteId) return;
    setNotice(null);
    setError(null);
    const incomplete = rows.some((r) => !r.paymentMethod || !r.moneyAccountId);
    if (incomplete) {
      setError("salesMappingSaveFailed");
      return;
    }
    try {
      await save.mutateAsync({
        siteId,
        body: {
          mappings: rows.map((r) => ({
            payment_method: r.paymentMethod,
            channel_id: r.channelId,
            money_account_id: r.moneyAccountId,
          })),
        },
      });
      setNotice("salesMappingSaved");
    } catch {
      setError("salesMappingSaveFailed");
    }
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("salesMappingsSection")}</CardTitle>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
        <p className="text-sm text-muted-foreground">
          {t("salesMappingsHint")}
        </p>
        {notice && (
          <Alert>
            <AlertDescription>{t(notice)}</AlertDescription>
          </Alert>
        )}
        {error && (
          <Alert variant="destructive">
            <AlertDescription>{t(error)}</AlertDescription>
          </Alert>
        )}
        {sites.length > 1 && (
          <Field label={t("dayCloseSite")} htmlFor="sales-mapping-site">
            <Select value={siteId} onValueChange={onSelectSite}>
              <SelectTrigger id="sales-mapping-site" size="touch">
                <SelectValue>
                  {sites.find((s) => s.id === siteId)?.name ??
                    t("dayCloseSelectSite")}
                </SelectValue>
              </SelectTrigger>
              <SelectContent>
                {sites.map((s) => (
                  <SelectItem key={s.id} value={s.id}>
                    {s.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
        )}
        {rows.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            {t("salesMappingNone")}
          </p>
        ) : (
          <div className="flex flex-col gap-3">
            {rows.map((row) => (
              <div
                key={row.key}
                className="grid gap-2 rounded-xl border border-border p-3 md:grid-cols-4 md:items-end"
              >
                <Field
                  label={t("dayClosePaymentMethod")}
                  htmlFor={`map-method-${row.key}`}
                >
                  <Select
                    value={row.paymentMethod}
                    disabled={!canEdit}
                    onValueChange={(value) =>
                      updateRow(row.key, { paymentMethod: value })
                    }
                  >
                    <SelectTrigger id={`map-method-${row.key}`} size="touch">
                      <SelectValue>
                        {methodLabel(row.paymentMethod)}
                      </SelectValue>
                    </SelectTrigger>
                    <SelectContent>
                      {paymentMethods.map((m) => (
                        <SelectItem key={m.key} value={m.key}>
                          {locale === "fa" ? m.name_fa : m.name_en}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </Field>
                <Field
                  label={t("dayCloseChannel")}
                  htmlFor={`map-channel-${row.key}`}
                >
                  <Select
                    value={row.channelId ?? NO_CHANNEL}
                    disabled={!canEdit}
                    onValueChange={(value) =>
                      updateRow(row.key, {
                        channelId: value === NO_CHANNEL ? null : value,
                      })
                    }
                  >
                    <SelectTrigger id={`map-channel-${row.key}`} size="touch">
                      <SelectValue>{channelLabel(row.channelId)}</SelectValue>
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value={NO_CHANNEL}>
                        {t("dayCloseNoChannel")}
                      </SelectItem>
                      {channels
                        .filter((c) => c.is_active || c.id === row.channelId)
                        .map((c) => (
                          <SelectItem key={c.id} value={c.id}>
                            {c.name}
                          </SelectItem>
                        ))}
                    </SelectContent>
                  </Select>
                </Field>
                <Field
                  label={t("salesMappingAccount")}
                  htmlFor={`map-account-${row.key}`}
                >
                  <Select
                    value={row.moneyAccountId}
                    disabled={!canEdit}
                    onValueChange={(value) =>
                      updateRow(row.key, { moneyAccountId: value })
                    }
                  >
                    <SelectTrigger id={`map-account-${row.key}`} size="touch">
                      <SelectValue>
                        {accountLabel(row.moneyAccountId)}
                      </SelectValue>
                    </SelectTrigger>
                    <SelectContent>
                      {moneyAccounts.map((a) => (
                        <SelectItem key={a.id} value={a.id}>
                          {a.label}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </Field>
                {canEdit && (
                  <IconButton
                    type="button"
                    icon="waste"
                    label={t("salesMappingRemove")}
                    className="size-11 justify-self-end"
                    onClick={() => removeRow(row.key)}
                  />
                )}
              </div>
            ))}
          </div>
        )}
        {canEdit && (
          <div className="flex flex-wrap gap-2">
            <Button
              type="button"
              variant="secondary"
              size="touch"
              onClick={addRow}
              disabled={save.isPending}
            >
              {t("salesMappingAdd")}
            </Button>
            <Button
              type="button"
              size="touch"
              onClick={() => void handleSave()}
              disabled={save.isPending || !siteId}
            >
              {t("salesMappingSave")}
            </Button>
          </div>
        )}
      </CardContent>
    </Card>
  );
}
