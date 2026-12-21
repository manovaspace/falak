"use client";

import type { SalesChannel, SalesChannelKind } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Badge,
  Button,
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  Field,
  Input,
  Row,
  RowList,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useState } from "react";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import { useCreateSalesChannel, useUpdateSalesChannel } from "../api/settings";

const CHANNEL_KIND_KEYS: Record<SalesChannelKind, MessageKey> = {
  dine_in: "salesChannelKindDineIn",
  takeaway: "salesChannelKindTakeaway",
  own_delivery: "salesChannelKindOwnDelivery",
  marketplace: "salesChannelKindMarketplace",
  online: "salesChannelKindOnline",
};

const CHANNEL_KINDS = Object.keys(CHANNEL_KIND_KEYS) as SalesChannelKind[];

export type SalesChannelsCardProps = {
  channels: SalesChannel[];
  canManage: boolean;
};

/** Manages sales channels (list active/inactive, create, toggle active). */
export default function SalesChannelsCard({
  channels,
  canManage,
}: SalesChannelsCardProps) {
  const { t } = useI18n();
  const [name, setName] = useState("");
  const [kind, setKind] = useState<SalesChannelKind>("dine_in");
  const [notice, setNotice] = useState<MessageKey | null>(null);
  const [error, setError] = useState<MessageKey | null>(null);

  const create = useCreateSalesChannel();
  const update = useUpdateSalesChannel();
  const busy = create.isPending || update.isPending;

  async function handleAdd(event: React.FormEvent) {
    event.preventDefault();
    setNotice(null);
    setError(null);
    const trimmed = name.trim();
    if (!trimmed) {
      setError("salesChannelNameRequired");
      return;
    }
    try {
      await create.mutateAsync({ name: trimmed, kind });
      setName("");
      setNotice("salesChannelSaved");
    } catch {
      setError("salesChannelSaveFailed");
    }
  }

  async function toggleActive(channel: SalesChannel) {
    setNotice(null);
    setError(null);
    try {
      await update.mutateAsync({
        id: channel.id,
        body: { is_active: !channel.is_active },
      });
      setNotice("salesChannelSaved");
    } catch {
      setError("salesChannelSaveFailed");
    }
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t("salesChannelsSection")}</CardTitle>
      </CardHeader>
      <CardContent className="flex flex-col gap-4">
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
        {channels.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            {t("salesChannelEmpty")}
          </p>
        ) : (
          <RowList variant="inset">
            {channels.map((channel) => (
              <Row
                key={channel.id}
                className="flex flex-wrap items-center justify-between gap-2"
              >
                <div className="flex items-center gap-2">
                  <span className="font-medium">{channel.name}</span>
                  <Badge variant={channel.is_active ? "default" : "secondary"}>
                    {channel.is_active
                      ? t("salesChannelActive")
                      : t("salesChannelInactive")}
                  </Badge>
                </div>
                {canManage && (
                  <Button
                    type="button"
                    variant="secondary"
                    size="touch"
                    disabled={busy}
                    onClick={() => void toggleActive(channel)}
                  >
                    {channel.is_active
                      ? t("salesChannelDeactivate")
                      : t("salesChannelActivate")}
                  </Button>
                )}
              </Row>
            ))}
          </RowList>
        )}
        {canManage && (
          <form
            className="flex flex-col gap-3 sm:flex-row sm:items-end"
            onSubmit={(event) => void handleAdd(event)}
          >
            <Field
              label={t("salesChannelName")}
              htmlFor="sales-channel-new-name"
              className="flex-1"
            >
              <Input
                id="sales-channel-new-name"
                value={name}
                disabled={busy}
                onChange={(event) => {
                  setName(event.target.value);
                  setError(null);
                }}
                size="touch"
              />
            </Field>
            <Field
              label={t("salesChannelKind")}
              htmlFor="sales-channel-new-kind"
              className="sm:w-44"
            >
              <Select
                value={kind}
                disabled={busy}
                onValueChange={(value) => setKind(value as SalesChannelKind)}
              >
                <SelectTrigger id="sales-channel-new-kind" size="touch">
                  <SelectValue>{t(CHANNEL_KIND_KEYS[kind])}</SelectValue>
                </SelectTrigger>
                <SelectContent>
                  {CHANNEL_KINDS.map((k) => (
                    <SelectItem key={k} value={k}>
                      {t(CHANNEL_KIND_KEYS[k])}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </Field>
            <Button type="submit" size="touch" disabled={busy}>
              {t("salesChannelAdd")}
            </Button>
          </form>
        )}
      </CardContent>
    </Card>
  );
}
