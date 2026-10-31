"use client";

import {
  EntityDataTable,
  type EntityListQueryState,
  EntityMobileListBody,
} from "@manovaspace/ui";
import type { ReactNode } from "react";

/**
 * `EntityDataTable` swaps its table for cards at `md`. At 768 px the rail
 * leaves the content about 528 px wide, which squeezes multi-column ledgers
 * into overlapping cells, so this wrapper makes the same swap at `lg`.
 * Below `lg` the card list keeps the shared loading, empty and error states.
 */
export function AdaptiveEntityTable({
  colSpan,
  state,
  header,
  mobile,
  children,
}: {
  colSpan: number;
  state: EntityListQueryState;
  header: ReactNode;
  mobile: ReactNode;
  children: ReactNode;
}) {
  return (
    <>
      <div className="lg:hidden">
        <EntityMobileListBody state={state}>{mobile}</EntityMobileListBody>
      </div>
      <div className="hidden lg:block">
        <EntityDataTable
          colSpan={colSpan}
          state={state}
          header={header}
          tableClassName="table-fixed"
        >
          {children}
        </EntityDataTable>
      </div>
    </>
  );
}

export default AdaptiveEntityTable;
