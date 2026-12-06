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
import { useRef, useState } from "react";
import { useWatch } from "react-hook-form";
import { FormSelect, useFormRootMessage } from "../../components/forms";
import { PriceValue } from "../../components/PriceValue";
import { PageTitle } from "../../components/ui";
import { usePermissions } from "../../lib/auth";
import { type MessageKey, useI18n } from "../../lib/i18n";
import { apiErrorMessageKey } from "../../shared/errors";
import { useZodForm } from "../../shared/forms";
import { useSiteOptions } from "../org";
import { useCreateTipPayout, useTipBalances } from "./api/tips";
import { minorUnitsToDisplayAmount } from "./model/money-accounts";
import {
  tipPayoutFormDefaults,
  tipPayoutFormSchema,
  toTipPayoutInput,
} from "./model/tip-payout-form";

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
  const { form, submit: handlePayoutSubmit } = useZodForm(tipPayoutFormSchema, {
    defaultValues: tipPayoutFormDefaults(),
    reValidateMode: "onSubmit",
  });
  const staffId = useWatch({ control: form.control, name: "staffId" }) ?? "";
  const failure = useFormRootMessage(form.control);
  const idempotencyKey = useRef("");

  const persons = balances.data?.persons ?? [];
  const payable = persons.filter((person) => person.amount_minor > 0);
  const selected = payable.find((person) => person.party_id === staffId);

  // A new site or person is a new payout, so the key from the last attempt is dropped.
  function chooseSite(id: string) {
    idempotencyKey.current = "";
    form.clearErrors("root");
    form.setValue("staffId", "");
    setSiteChoice(id);
  }

  function chooseStaff() {
    idempotencyKey.current = "";
    form.clearErrors("root");
  }

  const submit = handlePayoutSubmit(async (fields) => {
    const person = payable.find((entry) => entry.party_id === fields.staffId);
    if (!person || !siteId || payout.isPending) return;
    if (!idempotencyKey.current) idempotencyKey.current = crypto.randomUUID();
    form.clearErrors("root");
    try {
      await payout.mutateAsync(
        toTipPayoutInput({
          siteId,
          staffId: person.party_id,
          idempotencyKey: idempotencyKey.current,
        }),
      );
      idempotencyKey.current = "";
      form.reset(tipPayoutFormDefaults());
    } catch (error) {
      form.setError("root", {
        type: "server",
        message: apiErrorMessageKey(error),
      });
    }
  });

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
        <form
          onSubmit={(event) => {
            event.preventDefault();
            void submit(event);
          }}
          noValidate
          className="max-w-md space-y-4"
        >
          <h2 className="text-lg font-semibold">{t("payTipsAction")}</h2>
          {payable.length === 0 ? (
            <p className="text-muted-foreground">{t("tipPayNoBalance")}</p>
          ) : (
            <FormSelect
              control={form.control}
              name="staffId"
              label={t("tipStaff")}
              htmlFor="tips-staff"
              required
              onValueChange={chooseStaff}
            >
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
            </FormSelect>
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
              <AlertDescription>{t(failure as MessageKey)}</AlertDescription>
            </Alert>
          ) : null}
        </form>
      ) : null}
    </div>
  );
}
