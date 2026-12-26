import type { DiscrepancyKind } from "@falak/core/api/generated";
import { type FilterSheetField, Input } from "@manovaspace/ui";
import type { AppListPageFilters } from "../../components/page/AppListPage";
import type { MessageKey } from "../../lib/i18n";
import { type FieldOption, singleField } from "../../lib/list/filter-fields";
import {
  type InboxDue,
  type InboxDuePreset,
  type InboxState,
  type InboxStatus,
  inboxDuePresets,
  inboxStatuses,
} from "./model/inbox-query";
import { discrepancyKinds, kindLabelKey } from "./model/kinds";
import { statusLabelKeys } from "./model/status-labels";

/** Module names with a label in the catalog; other modules show their raw slug. */
const moduleLabelKeys: Partial<Record<string, MessageKey>> = {
  inventory: "orgModuleInventory",
  finance: "orgModuleFinance",
  people: "orgModulePeople",
  sales: "salesModuleLabel",
  assets: "assetsModuleLabel",
};

const statusFilterKeys = {
  ...statusLabelKeys,
  all: "discrepancyStatusAll",
} as const;

const dueLabelKeys = {
  overdue: "discrepancyDueOverdue",
  due_today: "discrepancyDueToday",
  upcoming: "discrepancyDueUpcoming",
  all: "discrepancyDueAll",
} as const satisfies Record<InboxDuePreset, string>;

type KindFilter = DiscrepancyKind | "";

export type InboxFilterInput = {
  state: InboxState;
  t: (key: MessageKey) => string;
  localizeDigits: (digits: string) => string;
  /** Site ids with open items, in first-seen order. */
  siteIds: string[];
  siteName: (id: string | null | undefined) => string | null;
  moduleNames: string[];
  /** The site filter is offered only when items span more than one site. */
  multiSite: boolean;
  assigneeDraft: string;
  setAssigneeDraft: (value: string) => void;
  update: (patch: Partial<InboxState>) => void;
  lockedModule?: string;
};

/** The filter sheet fields and the active filter chips for the inbox. */
export function buildInboxFilters(input: InboxFilterInput): {
  fields: FilterSheetField[];
  chips: AppListPageFilters["chips"];
} {
  const {
    state,
    t,
    localizeDigits,
    siteIds,
    siteName,
    moduleNames,
    multiSite,
    assigneeDraft,
    setAssigneeDraft,
    update,
    lockedModule,
  } = input;

  const siteLabel = (id: string): string => {
    const name = siteName(id);
    if (name) return name;
    const index = siteIds.indexOf(id);
    return index === -1
      ? t("discrepancySite")
      : `${t("discrepancySite")} ${localizeDigits(String(index + 1))}`;
  };
  const moduleLabel = (module: string): string => {
    const key = moduleLabelKeys[module];
    return key ? t(key) : module;
  };
  const dueLabel = (due: InboxDue): string =>
    due === "overdue" ||
    due === "due_today" ||
    due === "upcoming" ||
    due === "all"
      ? t(dueLabelKeys[due])
      : due;

  const kindOptions: FieldOption<KindFilter>[] = [
    { value: "", label: t("discrepancyStatusAll") },
    ...discrepancyKinds.map((kind) => ({
      value: kind,
      label: t(kindLabelKey(kind)),
    })),
  ];
  const siteOptions: FieldOption<string>[] = [
    { value: "", label: t("discrepancySiteAll") },
    ...siteIds.map((id) => ({ value: id, label: siteLabel(id) })),
  ];
  const moduleOptions: FieldOption<string>[] = [
    { value: "", label: t("discrepancyStatusAll") },
    ...moduleNames.map((module) => ({
      value: module,
      label: moduleLabel(module),
    })),
  ];
  const dueOptions: FieldOption<InboxDue>[] = inboxDuePresets.map((due) => ({
    value: due,
    label: t(dueLabelKeys[due]),
  }));

  const fields: FilterSheetField[] = [
    singleField<InboxStatus>({
      id: "status",
      label: t("discrepancyFilterStatus"),
      options: inboxStatuses.map((status) => ({
        value: status,
        label: t(statusFilterKeys[status]),
      })),
      value: state.status,
      onChange: (status) => update({ status }),
    }),
    singleField<KindFilter>({
      id: "kind",
      label: t("discrepancyFilterKind"),
      options: kindOptions,
      value: state.kind ?? "",
      allValue: "",
      onChange: (kind) => update({ kind: kind === "" ? null : kind }),
    }),
    ...(lockedModule
      ? []
      : [
          singleField<string>({
            id: "module",
            label: t("discrepancyFilterModule"),
            options: moduleOptions,
            value: state.module ?? "",
            allValue: "",
            onChange: (module) => update({ module: module || null }),
          }),
        ]),
    ...(multiSite
      ? [
          singleField<string>({
            id: "site",
            label: t("discrepancyFilterSite"),
            options: siteOptions,
            value: state.siteId ?? "",
            allValue: "",
            onChange: (siteId) => update({ siteId: siteId || null }),
          }),
        ]
      : []),
    {
      kind: "page",
      id: "assignee",
      label: t("discrepancyFilterAssignee"),
      active: Boolean(state.assignee),
      summary: state.assignee ?? undefined,
      children: (
        <Input
          value={assigneeDraft}
          onChange={(event) => setAssigneeDraft(event.target.value)}
          placeholder={t("discrepancyFilterAssignee")}
          aria-label={t("discrepancyFilterAssignee")}
        />
      ),
    },
    singleField<InboxDue>({
      id: "due",
      label: t("discrepancyFilterDue"),
      options: dueOptions,
      value: state.due,
      allValue: "all",
      onChange: (due) => update({ due }),
    }),
  ];

  const chips: AppListPageFilters["chips"] = [];
  if (state.status !== "all") {
    chips.push({
      id: "status",
      label: t(statusFilterKeys[state.status]),
      onRemove: () => update({ status: "all" }),
    });
  }
  if (state.kind) {
    chips.push({
      id: "kind",
      label: t(kindLabelKey(state.kind)),
      onRemove: () => update({ kind: null }),
    });
  }
  if (!lockedModule && state.module) {
    chips.push({
      id: "module",
      label: moduleLabel(state.module),
      onRemove: () => update({ module: null }),
    });
  }
  if (state.siteId) {
    chips.push({
      id: "site",
      label: siteLabel(state.siteId),
      onRemove: () => update({ siteId: null }),
    });
  }
  if (state.assignee) {
    chips.push({
      id: "assignee",
      label: state.assignee,
      onRemove: () => {
        setAssigneeDraft("");
        update({ assignee: null });
      },
    });
  }
  if (state.due !== "all") {
    chips.push({
      id: "due",
      label: dueLabel(state.due),
      onRemove: () => update({ due: "all" }),
    });
  }

  return { fields, chips };
}
