"use client";

import type { PlCategoryRow, PlSection } from "@falak/core/api/generated";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
  Row,
  RowList,
} from "@manovaspace/ui";
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from "@manovaspace/ui/experimental";
import { useState } from "react";
import Icon from "../../../components/Icon";
import { useI18n } from "../../../lib/i18n";
import { formatReportAmount } from "./model/format";

export function CategorySectionCard({
  title,
  total,
  rows,
  unitLabel,
  defaultOpen = true,
  footer,
}: {
  title: string;
  total: string;
  rows: readonly PlCategoryRow[];
  unitLabel: string;
  defaultOpen?: boolean;
  footer?: React.ReactNode;
}) {
  const { locale, localizeDigits } = useI18n();
  const [open, setOpen] = useState(defaultOpen);

  return (
    <Card>
      <Collapsible open={open} onOpenChange={setOpen}>
        <CardHeader>
          <CollapsibleTrigger className="flex w-full items-center justify-between gap-2">
            <CardTitle>
              <span className="text-base">{title}</span>
            </CardTitle>
            <span className="flex items-center gap-2 text-sm font-semibold tabular-nums">
              {formatReportAmount(total, locale, localizeDigits, unitLabel)}
              <Icon
                name="chevron"
                className={`transition-transform ${open ? "rotate-90" : ""}`}
              />
            </span>
          </CollapsibleTrigger>
        </CardHeader>
        <CollapsibleContent>
          <CardContent>
            {rows.length > 0 && (
              <RowList variant="flush">
                {rows.map((row) => (
                  <Row
                    key={row.category_id}
                    trailing={
                      <span className="tabular-nums">
                        {formatReportAmount(
                          row.amount,
                          locale,
                          localizeDigits,
                          unitLabel,
                        )}
                      </span>
                    }
                  >
                    {locale === "fa"
                      ? row.category_name_fa
                      : row.category_name_en}
                  </Row>
                ))}
              </RowList>
            )}
            {footer}
          </CardContent>
        </CollapsibleContent>
      </Collapsible>
    </Card>
  );
}

export function renderStandardSection(
  title: string,
  section: PlSection,
  unitLabel: string,
) {
  return (
    <CategorySectionCard
      title={title}
      total={section.total}
      rows={section.rows}
      unitLabel={unitLabel}
    />
  );
}
