import type { PartyPaymentDetailKind } from "@falak/core/api/generated";
import {
  Badge,
  Button,
  Checkbox,
  EmptyState,
  Field,
  FieldMessage,
  Input,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import {
  formatPartySensitiveValue,
  PARTY_PAYMENT_DETAIL_KIND_LABEL_KEYS,
  PARTY_PAYMENT_DETAIL_KINDS,
} from "../../../lib/party-rules";
import type { PartyDetailSheetState } from "./use-party-detail-sheet";

/** The party's payment details: read-only list, with add, replace and deactivate for managers. */
export function PartyPaymentDetailsSection({
  sheet,
}: {
  sheet: PartyDetailSheetState;
}) {
  const {
    t,
    localizeDigits,
    canManagePaymentDetails,
    canReadSensitive,
    detailEditor,
    openAddDetail,
    paymentDetails,
    openReplaceDetail,
    deactivatePaymentDetail,
    setConfirmDeactivateDetail,
    detailKind,
    setDetailKind,
    detailVal,
    setDetailVal,
    detailBankCode,
    setDetailBankCode,
    detailHolderName,
    setDetailHolderName,
    detailIsDefault,
    setDetailIsDefault,
    detailErrorKey,
    setDetailErrorKey,
    setDetailEditor,
    submitPaymentDetail,
    detailPending,
  } = sheet;
  return (
    <section className="flex flex-col gap-3 rounded-xl border border-border p-3">
      <div className="flex items-center justify-between gap-2">
        <h3 className="m-0 text-sm font-semibold text-foreground">
          {t("partyPaymentDetailsTitle")}
        </h3>
        {canManagePaymentDetails && detailEditor.mode === "closed" && (
          <Button
            type="button"
            variant="outline"
            size="touch"
            onClick={openAddDetail}
          >
            {t("partyAddPaymentDetail")}
          </Button>
        )}
      </div>

      <p className="m-0 text-xs text-muted-foreground">
        {t("partyPaymentDetailsReadOnlyHint")}
      </p>

      {paymentDetails.length === 0 ? (
        <EmptyState title={t("partyPaymentDetailsEmpty")} />
      ) : (
        <div className="flex flex-col gap-2">
          {paymentDetails.map((item) => (
            <div
              key={item.id}
              className="flex flex-col gap-2 rounded-lg bg-muted/40 p-2.5"
            >
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex flex-wrap items-center gap-1.5">
                  <span className="text-xs font-medium text-muted-foreground">
                    {t(PARTY_PAYMENT_DETAIL_KIND_LABEL_KEYS[item.kind])}
                  </span>
                  {item.is_default && (
                    <Badge variant="secondary">
                      {t("partyDetailDefaultBadge")}
                    </Badge>
                  )}
                  {!item.is_active && (
                    <Badge variant="secondary">{t("inactive")}</Badge>
                  )}
                </div>
                {canManagePaymentDetails && item.is_active && (
                  <div className="flex flex-wrap gap-1.5">
                    <Button
                      type="button"
                      variant="outline"
                      size="touch"
                      onClick={() => openReplaceDetail(item)}
                    >
                      {t("partyReplacePaymentDetail")}
                    </Button>
                    <Button
                      type="button"
                      variant="ghost"
                      size="touch"
                      disabled={deactivatePaymentDetail.isPending}
                      onClick={() => setConfirmDeactivateDetail(item)}
                    >
                      {t("partyDeactivatePaymentDetail")}
                    </Button>
                  </div>
                )}
              </div>
              <span
                dir="ltr"
                className="break-all text-sm font-semibold text-foreground tabular-nums"
              >
                {localizeDigits(
                  formatPartySensitiveValue(item.value, canReadSensitive),
                )}
              </span>
              {(item.holder_name || item.bank_code) && (
                <span className="text-xs text-muted-foreground">
                  {[item.holder_name, item.bank_code]
                    .filter(Boolean)
                    .join(" · ")}
                </span>
              )}
            </div>
          ))}
        </div>
      )}

      {canManagePaymentDetails && detailEditor.mode !== "closed" && (
        <div className="flex flex-col gap-3 rounded-lg border border-border p-3">
          <Field label={t("partyDetailKindLabel")} htmlFor="party-detail-kind">
            <Select
              value={detailKind}
              onValueChange={(value) =>
                setDetailKind(value as PartyPaymentDetailKind)
              }
            >
              <SelectTrigger
                id="party-detail-kind"
                size="touch"
                className="w-full"
              >
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {PARTY_PAYMENT_DETAIL_KINDS.map((k) => (
                  <SelectItem key={k} value={k}>
                    {t(PARTY_PAYMENT_DETAIL_KIND_LABEL_KEYS[k])}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>

          <Field
            label={t("partyDetailValueLabel")}
            htmlFor="party-detail-value"
            required
          >
            <Input
              id="party-detail-value"
              type="text"
              size="touch"
              dir="ltr"
              value={detailVal}
              onChange={(event) => setDetailVal(event.target.value)}
              required
            />
          </Field>

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <Field
              label={t("partyDetailHolderNameLabel")}
              htmlFor="party-detail-holder"
            >
              <Input
                id="party-detail-holder"
                type="text"
                size="touch"
                value={detailHolderName}
                onChange={(event) => setDetailHolderName(event.target.value)}
              />
            </Field>
            <Field
              label={t("partyDetailBankCodeLabel")}
              htmlFor="party-detail-bank-code"
            >
              <Input
                id="party-detail-bank-code"
                type="text"
                size="touch"
                dir="ltr"
                value={detailBankCode}
                onChange={(event) => setDetailBankCode(event.target.value)}
              />
            </Field>
          </div>

          <div className="flex items-center gap-3">
            <Checkbox
              id="party-detail-default"
              checked={detailIsDefault}
              onCheckedChange={(checked) =>
                setDetailIsDefault(checked === true)
              }
            />
            <label
              htmlFor="party-detail-default"
              className="cursor-pointer text-sm text-foreground"
            >
              {t("partyDetailIsDefaultLabel")}
            </label>
          </div>

          {detailErrorKey && (
            <FieldMessage variant="error" role="alert">
              {t(detailErrorKey)}
            </FieldMessage>
          )}

          <div className="flex flex-wrap gap-2">
            <Button
              type="button"
              variant="secondary"
              size="touch"
              onClick={() => {
                setDetailEditor({ mode: "closed" });
                setDetailErrorKey(null);
              }}
            >
              {t("cancel")}
            </Button>
            <Button
              type="button"
              size="touch"
              disabled={detailPending}
              onClick={() => void submitPaymentDetail()}
            >
              {t("save")}
            </Button>
          </div>
        </div>
      )}
    </section>
  );
}
