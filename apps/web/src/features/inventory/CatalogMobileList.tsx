"use client";

import { Row, RowList } from "@manovaspace/ui";
import Link from "next/link";
import { ItemAvatar } from "../../components/ItemAvatar";
import { useI18n } from "../../lib/i18n";
import { localizedName } from "../../lib/localized-name";
import type { CatalogKind, Item, NamedEntity } from "../../lib/store";
import type { CatalogRow } from "./model/catalog";
import { StatusBadge } from "./StatusBadge";

export function CatalogMobileList({
  catalog,
  rows,
  entityHref,
  pushedDetail,
}: {
  catalog: CatalogKind;
  rows: CatalogRow[];
  entityHref: (id: string) => string;
  pushedDetail: { current: boolean };
}) {
  const { locale, t } = useI18n();
  const mobileRow = (
    id: string,
    leading: React.ReactNode,
    title: string,
    subtitle: string | null,
    active: boolean,
  ) => (
    <Row
      key={id}
      asChild
      chevron
      className="cursor-pointer"
      leading={leading}
      trailing={<StatusBadge active={active} />}
    >
      <Link
        href={entityHref(id)}
        scroll={false}
        // Marks the entry as pushed by this page so closing it pops the history entry.
        onClick={() => {
          pushedDetail.current = true;
        }}
      >
        <span className="min-w-0 flex-1">
          <span className="block truncate text-sm font-semibold text-foreground">
            {title}
          </span>
          {subtitle && (
            <span className="mt-0.5 block truncate text-xs text-muted-foreground">
              {subtitle}
            </span>
          )}
        </span>
      </Link>
    </Row>
  );

  return (
    <RowList variant="flush" className="[--page-gutter:0px]">
      {catalog === "items"
        ? (rows as Item[]).map((item) =>
            mobileRow(
              item.id,
              <ItemAvatar item={item} />,
              localizedName(item, locale),
              `${t(item.unit)} · ${t(item.condition)}`,
              item.active !== false,
            ),
          )
        : (rows as NamedEntity[]).map((entry) =>
            mobileRow(
              entry.id,
              <span className="block size-3 shrink-0 rounded-full bg-primary" />,
              localizedName(entry, locale),
              entry.type ? t(entry.type) : null,
              entry.active !== false,
            ),
          )}
    </RowList>
  );
}
