"use client";

import type { TipBalances } from "@falak/core/api/generated";

type TipBalancePerson = TipBalances["persons"][number];

import {
  Alert,
  AlertDescription,
  Button,
  EmptyState,
  Field,
  Row,
  RowList,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useMemo, useRef, useState } from "react";
import { useDialog } from "../../components/Dialog";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import NotAllowed from "../../components/NotAllowed";
import { PriceValue } from "../../components/PriceValue";
import { AppListPage } from "../../components/page/AppListPage";
import { useI18n } from "../../lib/i18n";
import { minorUnitsToToman } from "../../lib/payment-rules";
import { useCan } from "../../shared/capabilities";
import { useSiteOptions } from "../org";
import { useCreateTipPayout, useTipBalances } from "./api/tips";
import { tipsErrorMessageKey } from "./tips/model/tips-helpers";
import { SharedTipsSheet } from "./tips/SharedTipsSheet";

/**
 * Tip balances for one site: shared pool + per-person balances.
 * Cash payouts pay a person's whole balance via ConfirmDialog; shared pool
 * splits equal or by hours via SharedTipsSheet. No paid amounts are shown.
 */
export default function FinanceTipsPage() {
  const { locale, t, localizeDigits } = useI18n();
  const can = useCan();
  const { confirm } = useDialog();

  const canRead = can("sales.day_close.read");
  const canPay = can("sales.tips.payout");
  const canReadSites = can("structure.sites.read");

  const { sites } = useSiteOptions(canReadSites);
  const [siteChoice, setSiteChoice] = useState("");
  const siteId = siteChoice || sites[0]?.id || "";
  const [query, setQuery] = useState("");
  const [sharedOpen, setSharedOpen] = useState(false);
  const [cashError, setCashError] = useState<string | null>(null);
  const idempotencyRef = useRef<{ personId: string; key: string } | null>(null);

  const balances = useTipBalances(siteId, canRead);
  const payout = useCreateTipPayout();

  const persons = balances.data?.persons ?? [];
  const sharedMinor = balances.data?.shared_minor ?? 0;
  const normalizedQuery = query.trim().toLocaleLowerCase();

  const filtered = useMemo(
    () =>
      persons.filter((person) => {
        if (!normalizedQuery) return true;
        const name =
          (person.party_name ?? "").trim() || t("tipsNoNameFallback");
        return name.toLocaleLowerCase().includes(normalizedQuery);
      }),
    [persons, normalizedQuery, t],
  );

  if (!canRead) {
    return <NotAllowed />;
  }

  const handleChooseSite = (next: string) => {
    idempotencyRef.current = null;
    setCashError(null);
    setSiteChoice(next);
  };

  const handleCashPayout = async (person: TipBalancePerson) => {
    if (!siteId || person.amount_minor <= 0 || payout.isPending) return;
    const name = (person.party_name ?? "").trim() || t("tipsNoNameFallback");
    const amountToman = minorUnitsToToman(String(person.amount_minor));
    const ok = await confirm({
      title: t("tipsPayCash"),
      body: localizeDigits(
        t("tipsConfirmCash")
          .replace("{amount}", String(amountToman))
          .replace("{name}", name),
      ),
      confirmLabel: t("tipsPayCash"),
    });
    if (!ok) return;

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
    } catch (err) {
      setCashError(t(tipsErrorMessageKey(err)));
    }
  };

  const hasAnyBalance =
    sharedMinor > 0 || persons.some((p) => p.amount_minor > 0);
  const placeholder = t("tipsCount").replace(
    "{n}",
    localizeDigits(String(filtered.length)),
  );

  const selectedSiteName = sites.find((s) => s.id === siteId)?.name ?? siteId;

  return (
    <>
      <AppListPage
        aria-label={t("tipsTitle")}
        search={{
          id: "tips",
          placeholder,
          value: query,
          onValueChange: setQuery,
        }}
        addAction={
          canPay && sharedMinor > 0 && persons.length > 0
            ? {
                label: t("tipsPayShared"),
                icon: <Icon name="plus" className="size-5 shrink-0" />,
                onClick: () => setSharedOpen(true),
              }
            : undefined
        }
        filters={
          sites.length > 1
            ? {
                chips: [],
                activeCount: 0,
                sheet: {
                  onReset: () => handleChooseSite(sites[0]?.id ?? ""),
                  resetDisabled: siteId === (sites[0]?.id ?? ""),
                  fields: [
                    {
                      kind: "page",
                      id: "site",
                      label: t("tipsSite"),
                      summary: selectedSiteName,
                      active: false,
                      children: (
                        <Field
                          label={t("tipsSite")}
                          htmlFor="tips-site-select"
                          className="w-full max-w-64"
                        >
                          <Select
                            value={siteId}
                            onValueChange={handleChooseSite}
                          >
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
                      ),
                    },
                  ],
                },
              }
            : undefined
        }
      >
        <div className="mb-3 flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border bg-card p-3">
          <div className="flex flex-col gap-0.5">
            <span className="text-xs text-muted-foreground">
              {t("tipsShared")}
            </span>
            {sharedMinor > 0 ? (
              <PriceValue
                amount={minorUnitsToToman(String(sharedMinor))}
                locale={locale}
              />
            ) : (
              <span className="text-sm text-muted-foreground">
                {t("tipsEmptyShared")}
              </span>
            )}
          </div>
          {canPay && sharedMinor > 0 && persons.length > 0 && (
            <Button
              type="button"
              size="touch"
              variant="outline"
              onClick={() => setSharedOpen(true)}
            >
              {t("tipsPayShared")}
            </Button>
          )}
        </div>

        {cashError && (
          <Alert variant="destructive" className="mb-3">
            <AlertDescription>{cashError}</AlertDescription>
          </Alert>
        )}

        {balances.isLoading ? (
          <p className="py-4 text-sm text-muted-foreground">
            {t("commonLoading")}
          </p>
        ) : balances.isError ? (
          <InlineLoadError
            message={t("tipsLoadError")}
            onRetry={() => void balances.refetch()}
          />
        ) : !hasAnyBalance && persons.length === 0 ? (
          <EmptyState title={t("tipsEmptySite")} />
        ) : filtered.length === 0 ? (
          <EmptyState title={t("tipsEmptySite")} />
        ) : (
          <RowList variant="flush">
            {filtered.map((person) => {
              const name =
                (person.party_name ?? "").trim() || t("tipsNoNameFallback");
              return (
                <Row
                  key={person.party_id}
                  trailing={
                    <div className="flex items-center gap-2">
                      <PriceValue
                        amount={minorUnitsToToman(String(person.amount_minor))}
                        locale={locale}
                      />
                      {canPay && person.amount_minor > 0 && (
                        <Button
                          type="button"
                          size="touch"
                          variant="outline"
                          disabled={payout.isPending}
                          onClick={() => void handleCashPayout(person)}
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
      </AppListPage>

      <SharedTipsSheet
        open={sharedOpen}
        onClose={() => setSharedOpen(false)}
        siteId={siteId}
        sharedMinor={sharedMinor}
        persons={persons}
      />
    </>
  );
}
