"use client";

import {
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@manovaspace/ui";
import Link from "next/link";
import { useI18n } from "../../../lib/i18n";

export default function FinanceOverviewRoute() {
  const { t } = useI18n();

  return (
    <div className="mx-auto max-w-3xl">
      <Card>
        <CardHeader>
          <CardTitle>{t("receipts")}</CardTitle>
          <CardDescription>{t("moduleFinanceDescription")}</CardDescription>
        </CardHeader>
        <CardContent>
          <Button asChild variant="secondary" className="min-h-11">
            <Link href="/finance/receipts">{t("receipts")}</Link>
          </Button>
        </CardContent>
      </Card>
    </div>
  );
}
