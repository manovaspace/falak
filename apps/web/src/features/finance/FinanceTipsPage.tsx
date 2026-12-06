"use client";

import {
  Alert,
  AlertDescription,
  Button,
  Field,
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
} from "@manovaspace/ui";
import { type FormEvent, useRef, useState } from "react";
import { PriceValue } from "../../components/PriceValue";
import { PageTitle } from "../../components/ui";
import { usePermissions } from "../../lib/auth";
import { useSiteOptions } from "../../lib/data/iam";
import { minorUnitsToDisplayAmount } from "../../lib/data/money-accounts";
import { useCreateTipPayout, useTipBalances } from "../../lib/data/tips";
import { useI18n } from "../../lib/i18n";
import { apiErrorMessageKey } from "../../shared/errors";

/**
 * Tip balances of one site and a payout form. A cash payout to a person pays
 * their whole balance; the server computes the amount, so the form only picks
 * the person. The idempotency key is kept until a payout succeeds, so a retry
 * after a failure cannot pay twice.
 */
export default function FinanceTipsPage() {
  const { t, locale } = useI18n();
  const permissions = usePermissions();
  const canRead = permissions.has("sales.day_close.read");
  const canPay = permissions.has("sales.tips.payout");
  const canReadSites = permissions.has("structure.sites.read");
  const { sites } = useSiteOptions(canReadSites);
  const [siteChoice, setSiteChoice] = useState("");
  const siteId = siteChoice || sites[0]?.id || "";
  const balances = useTipBalances(siteId, canRead);
  const payout = useCreateTipPayout();
  const [staffId, setStaffId] = useState("");
  const [failure, setFailure] = useState<string | null>(null);
  const idempotencyKey = useRef("");

  const persons = balances.data?.persons ?? [];
  const payable = persons.filter((person) => person.amount_minor > 0);
  const selected = payable.find((person) => person.party_id === staffId);

  // A new site or person is a new payout, so the key from the last attempt is dropped.
  function chooseSite(id: string) {
    idempotencyKey.current = "";
    setFailure(null);
    setStaffId("");
    setSiteChoice(id);
  }

  function chooseStaff(id: string) {
    idempotencyKey.current = "";
    setFailure(null);
    setStaffId(id);
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selected || !siteId || payout.isPending) return;
    if (!idempotencyKey.current) idempotencyKey.current = crypto.randomUUID();
    setFailure(null);
    try {
      await payout.mutateAsync({
        site_id: siteId,
        pool: "person",
        person_party_id: selected.party_id,
        kind: "cash",
        idempotency_key: idempotencyKey.current,
      });
      idempotencyKey.current = "";
      setStaffId("");
    } catch (error) {
      setFailure(t(apiErrorMessageKey(error)));
    }
  }

  const toman = (minor: number) => minorUnitsToDisplayAmount(minor).amount;

  return (
    <div className="mx-auto w-full max-w-7xl space-y-8">
      <PageTitle title={t("financeTips")} />
      <Field label={t("tipSite")} htmlFor="tips-site">
        <Select value={siteId} onValueChange={chooseSite}>
          <SelectTrigger id="tips-site" size="touch" className="w-full">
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

      {canRead && balances.isPending && siteId ? (
        <p className="text-muted-foreground">{t("loading")}</p>
      ) : null}
      {canRead && balances.isError ? (
        <Alert variant="destructive" role="alert">
          <AlertDescription>{t("tipBalancesFailed")}</AlertDescription>
        </Alert>
      ) : null}
      {balances.data ? (
        <div className="space-y-3">
          <p>
            {t("tipSharedPool")}:{" "}
            <PriceValue
              amount={toman(balances.data.shared_minor)}
              locale={locale}
            />{" "}
            <span className="text-xs text-muted-foreground">{t("toman")}</span>
          </p>
          {persons.length === 0 ? (
            <p className="text-muted-foreground">{t("tipsEmpty")}</p>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{t("tipStaff")}</TableHead>
                  <TableHead>{t("tipBalance")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {persons.map((person) => (
                  <TableRow key={person.party_id}>
                    <TableCell>
                      {person.party_name || person.party_id}
                    </TableCell>
                    <TableCell>
                      <PriceValue
                        amount={toman(person.amount_minor)}
                        locale={locale}
                      />{" "}
                      <span className="text-xs text-muted-foreground">
                        {t("toman")}
                      </span>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </div>
      ) : null}

      {canPay ? (
        <form onSubmit={submit} className="max-w-md space-y-4">
          <h2 className="text-lg font-semibold">{t("payTipsAction")}</h2>
          {payable.length === 0 ? (
            <p className="text-muted-foreground">{t("tipPayNoBalance")}</p>
          ) : (
            <Field label={t("tipStaff")} htmlFor="tips-staff" required>
              <Select value={staffId} onValueChange={chooseStaff}>
                <SelectTrigger id="tips-staff" size="touch" className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {payable.map((person) => (
                    <SelectItem key={person.party_id} value={person.party_id}>
                      {person.party_name || person.party_id}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </Field>
          )}
          {selected ? (
            <p>
              {t("tipPayAmount")}:{" "}
              <PriceValue
                amount={toman(selected.amount_minor)}
                locale={locale}
              />{" "}
              <span className="text-xs text-muted-foreground">
                {t("toman")}
              </span>
            </p>
          ) : null}
          <Button
            type="submit"
            size="touch"
            disabled={!selected || !siteId || payout.isPending}
          >
            {t("payTipsAction")}
          </Button>
          {failure ? (
            <Alert variant="destructive" role="alert">
              <AlertDescription>{failure}</AlertDescription>
            </Alert>
          ) : null}
        </form>
      ) : null}
    </div>
  );
}
