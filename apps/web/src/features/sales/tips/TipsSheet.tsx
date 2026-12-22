"use client";

import type { TipBalances, TipPayout } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Button,
  EmptyState,
  Field,
  Row,
  RowList,
  SegmentedControl,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
  Skeleton,
  Stat,
} from "@manovaspace/ui";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import { useRef, useState } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { SKELETON_DELAY_MS } from "../../../components/loading/min-skeleton";
import { PriceValue } from "../../../components/PriceValue";
import ResponsiveSheet, { SheetFooterSlot } from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import { minorUnitsToToman } from "../../../lib/payment-rules";
import { useCan } from "../../../shared/capabilities";
import { useCreateTipPayout, useTipBalances } from "../api/tips";
import { TipsHistoryView } from "./TipsHistoryView";
import { TipsSharedView } from "./TipsSharedView";
import { tipsErrorMessageKey } from "./tips-helpers";

type TipBalancePerson = TipBalances["persons"][number];
type SiteOption = { id: string; name: string };
type SheetView =
  | { kind: "balances" }
  | { kind: "history" }
  | { kind: "shared" }
  | { kind: "confirm"; person: TipBalancePerson }
  | { kind: "result"; payout: TipPayout; names: Map<string, string> };

/**
 * Single multi-view sheet for a site's tip balances and payouts (`sales.tips.payout`).
 * Switches between balances, shared split, cash confirmation, and result views
 * without stacked sheets.
 */
export function TipsSheet({
  open,
  onClose,
  sites,
  defaultSiteId,
}: {
  open: boolean;
  onClose: () => void;
  sites: SiteOption[];
  defaultSiteId?: string;
}) {
  if (!open) return null;
  return (
    <TipsSheetBody
      onClose={onClose}
      sites={sites}
      defaultSiteId={defaultSiteId}
    />
  );
}

function TipsSheetBody({
  onClose,
  sites,
  defaultSiteId,
}: {
  onClose: () => void;
  sites: SiteOption[];
  defaultSiteId?: string;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const can = useCan();
  const canPay = can("sales.tips.payout");

  const [siteChoice, setSiteChoice] = useState(defaultSiteId ?? "");
  const siteId = siteChoice || sites[0]?.id || "";
  const selectedSiteName = sites.find((s) => s.id === siteId)?.name ?? siteId;

  const [view, setView] = useState<SheetView>({ kind: "balances" });
  const [cashError, setCashError] = useState<string | null>(null);
  const idempotencyRef = useRef<{ personId: string; key: string } | null>(null);

  const balances = useTipBalances(siteId, canPay);
  const payout = useCreateTipPayout();
  const showSkeleton = useDelayedLoading(balances.isLoading, SKELETON_DELAY_MS);

  const persons = (balances.data?.persons ?? []).filter(
    (p) => p.amount_minor > 0,
  );
  const sharedMinor = balances.data?.shared_minor ?? 0;

  const handleChooseSite = (next: string) => {
    idempotencyRef.current = null;
    setCashError(null);
    setSiteChoice(next);
    setView((prev) =>
      prev.kind === "history" ? { kind: "history" } : { kind: "balances" },
    );
  };

  const handleConfirmCash = async (person: TipBalancePerson) => {
    if (!siteId || person.amount_minor <= 0 || payout.isPending) return;
    if (
      !idempotencyRef.current ||
      idempotencyRef.current.personId !== person.party_id
    ) {
      idempotencyRef.current = {
        personId: person.party_id,
        key: crypto.randomUUID(),
      };
    }
    setCashError(null);
    try {
      await payout.mutateAsync({
        site_id: siteId,
        pool: "person",
        person_party_id: person.party_id,
        kind: "cash",
        idempotency_key: idempotencyRef.current.key,
      });
      idempotencyRef.current = null;
      setView({ kind: "balances" });
    } catch (err) {
      setCashError(t(tipsErrorMessageKey(err)));
    }
  };

  const title =
    view.kind === "shared"
      ? t("tipsPayShared")
      : view.kind === "confirm"
        ? t("tipsPayCash")
        : view.kind === "result"
          ? t("tipsResultTitle")
          : t("tipsTitle");

  const isTopTab = view.kind === "balances" || view.kind === "history";
  const onBack = isTopTab
    ? undefined
    : () => {
        setCashError(null);
        setView({ kind: "balances" });
      };

  return (
    <ResponsiveSheet
      open
      variant="full"
      title={title}
      subtitle={selectedSiteName || undefined}
      onBack={onBack}
      onClose={onClose}
      focusKey={view.kind}
    >
      {view.kind === "shared" && (
        <TipsSharedView
          siteId={siteId}
          sharedMinor={sharedMinor}
          persons={balances.data?.persons ?? []}
          onCancel={() => setView({ kind: "balances" })}
          onSuccess={(result, names) =>
            setView({ kind: "result", payout: result, names })
          }
        />
      )}

      {view.kind === "result" && (
        <div className="flex flex-col gap-3">
          <Alert>
            <AlertDescription>{t("tipsResultTitle")}</AlertDescription>
          </Alert>
          <ul className="divide-y divide-border rounded-lg border border-border">
            {view.payout.lines.map((line) => (
              <li
                key={line.recipient_party_id}
                className="flex items-center justify-between px-3 py-2 text-sm"
              >
                <span>
                  {view.names.get(line.recipient_party_id) ??
                    t("tipsNoNameFallback")}
                </span>
                <span className="inline-flex items-baseline gap-1">
                  <PriceValue
                    amount={minorUnitsToToman(String(line.amount_minor))}
                    locale={locale}
                  />
                  <span className="text-xs text-muted-foreground">
                    {t("toman")}
                  </span>
                </span>
              </li>
            ))}
          </ul>
          <SheetFooterSlot>
            <Button
              type="button"
              size="touch"
              onClick={() => setView({ kind: "balances" })}
            >
              {t("close")}
            </Button>
          </SheetFooterSlot>
        </div>
      )}

      {view.kind === "confirm" && (
        <div className="flex flex-col gap-4">
          {cashError && (
            <Alert variant="destructive">
              <AlertDescription>{cashError}</AlertDescription>
            </Alert>
          )}
          <p className="m-0 text-sm text-foreground">
            {localizeDigits(
              t("tipsConfirmCash")
                .replace(
                  "{amount}",
                  String(minorUnitsToToman(String(view.person.amount_minor))),
                )
                .replace(
                  "{name}",
                  (view.person.party_name ?? "").trim() ||
                    t("tipsNoNameFallback"),
                ),
            )}
          </p>
          <SheetFooterSlot>
            <Button
              type="button"
              size="touch"
              variant="outline"
              disabled={payout.isPending}
              onClick={() => {
                setCashError(null);
                setView({ kind: "balances" });
              }}
            >
              {t("cancel")}
            </Button>
            <Button
              type="button"
              size="touch"
              disabled={payout.isPending}
              onClick={() => void handleConfirmCash(view.person)}
            >
              {t("tipsPayCash")}
            </Button>
          </SheetFooterSlot>
        </div>
      )}

      {isTopTab && (
        <div className="flex flex-col gap-4">
          {sites.length > 1 && (
            <Field label={t("tipsSite")} htmlFor="tips-site-select">
              <Select value={siteId} onValueChange={handleChooseSite}>
                <SelectTrigger id="tips-site-select">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {sites.map((site) => (
                    <SelectItem key={site.id} value={site.id}>
                      {site.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </Field>
          )}

          {canPay && (
            <SegmentedControl
              aria-label={t("tipsTitle")}
              value={view.kind}
              onChange={(v) => {
                setCashError(null);
                setView(
                  v === "history" ? { kind: "history" } : { kind: "balances" },
                );
              }}
              options={[
                { value: "balances", label: t("tipsTabBalances") },
                { value: "history", label: t("tipsTabHistory") },
              ]}
            />
          )}

          {view.kind === "history" ? (
            <TipsHistoryView siteId={siteId} enabled={canPay} />
          ) : showSkeleton ? (
            <div className="flex flex-col gap-3">
              <Skeleton className="w-full" />
              <Skeleton className="w-full" />
              <Skeleton className="w-full" />
            </div>
          ) : balances.isError ? (
            <InlineLoadError
              message={t("tipsLoadError")}
              onRetry={() => void balances.refetch()}
            />
          ) : (
            <>
              <div className="flex flex-col gap-2">
                <Stat
                  label={t("tipsShared")}
                  value={
                    sharedMinor > 0 ? (
                      <span className="inline-flex items-baseline gap-1">
                        <PriceValue
                          amount={minorUnitsToToman(String(sharedMinor))}
                          locale={locale}
                        />
                        <span className="text-xs font-normal text-muted-foreground">
                          {t("toman")}
                        </span>
                      </span>
                    ) : (
                      <span className="text-sm font-normal text-muted-foreground">
                        {t("tipsEmptyShared")}
                      </span>
                    )
                  }
                />
                {canPay && sharedMinor > 0 && (
                  <Button
                    type="button"
                    size="touch"
                    variant="outline"
                    onClick={() => setView({ kind: "shared" })}
                  >
                    {t("tipsPayShared")}
                  </Button>
                )}
              </div>

              {persons.length === 0 ? (
                sharedMinor <= 0 && <EmptyState title={t("tipsEmptySite")} />
              ) : (
                <RowList variant="flush">
                  {persons.map((person) => {
                    const name =
                      (person.party_name ?? "").trim() ||
                      t("tipsNoNameFallback");
                    return (
                      <Row
                        key={person.party_id}
                        trailing={
                          <div className="flex items-center gap-2">
                            <span className="inline-flex items-baseline gap-1">
                              <PriceValue
                                amount={minorUnitsToToman(
                                  String(person.amount_minor),
                                )}
                                locale={locale}
                              />
                              <span className="text-xs text-muted-foreground">
                                {t("toman")}
                              </span>
                            </span>
                            {canPay && person.amount_minor > 0 && (
                              <Button
                                type="button"
                                size="touch"
                                variant="outline"
                                disabled={payout.isPending}
                                onClick={() => {
                                  setCashError(null);
                                  setView({ kind: "confirm", person });
                                }}
                              >
                                {t("tipsPayCash")}
                              </Button>
                            )}
                          </div>
                        }
                      >
                        {name}
                      </Row>
                    );
                  })}
                </RowList>
              )}
            </>
          )}
        </div>
      )}
    </ResponsiveSheet>
  );
}
