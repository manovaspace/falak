"use client";

import {
  Badge,
  Button,
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
  DropdownMenuTrigger,
  FunnelIcon,
} from "@manovaspace/ui";
import { useI18n } from "../lib/i18n";
import {
  type ActionType,
  type ActivityFilter,
  ALL_FILTER_VALUE,
  type Store,
} from "../lib/store";

export const activityTypes: (ActionType | typeof ALL_FILTER_VALUE)[] = [
  ALL_FILTER_VALUE,
  "receive",
  "transfer",
  "waste",
  "consume",
  "adjust",
];

export type OperationsFilterMenuProps = {
  filter: ActivityFilter;
  onFilterChange: (patch: Partial<ActivityFilter>) => void;
  onReset: () => void;
  store: Store;
  className?: string;
  size?: "default" | "sm";
  hideTypes?: boolean;
};

export default function OperationsFilterMenu({
  filter,
  onFilterChange,
  onReset,
  store,
  className = "",
  size = "default",
  hideTypes = false,
}: OperationsFilterMenuProps) {
  const { locale, t, localizeDigits } = useI18n();

  const selectedItem =
    filter.itemIds.length > 0
      ? store.items.find((item) => item.id === filter.itemIds[0])
      : null;

  const selectedUser =
    filter.userId !== ALL_FILTER_VALUE
      ? store.users.find((user) => user.id === filter.userId)
      : null;

  const activeCount =
    (!hideTypes && filter.type !== ALL_FILTER_VALUE ? 1 : 0) +
    (filter.itemIds.length > 0 ? 1 : 0) +
    (filter.userId !== ALL_FILTER_VALUE ? 1 : 0);

  return (
    <div className={`inline-flex items-center ${className}`}>
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button
            type="button"
            variant="outline"
            className={`${
              size === "sm"
                ? "h-7.5 gap-1.5 px-2.5 text-xs rounded-md"
                : "h-9 gap-2 px-3 rounded-lg"
            } border-border bg-card text-foreground hover:bg-surface-sunken`}
            aria-label={t("filters")}
          >
            <FunnelIcon
              className={`${size === "sm" ? "size-3.5" : "size-4"} shrink-0 text-muted-foreground`}
              aria-hidden="true"
            />
            <span>{t("filters")}</span>
            {activeCount > 0 && (
              <Badge
                variant="secondary"
                className="px-1.5 py-0 text-[10px] h-4"
              >
                {localizeDigits(String(activeCount))}
              </Badge>
            )}
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent
          align="start"
          className="w-56 p-1 border border-border bg-card rounded-xl shadow-lg z-50"
        >
          {!hideTypes && (
            <>
              <DropdownMenuGroup>
                <DropdownMenuLabel className="px-2 py-1.5 text-xs font-semibold text-muted-foreground">
                  {t("filterByType")}
                </DropdownMenuLabel>
                <DropdownMenuRadioGroup
                  value={filter.type}
                  onValueChange={(val: string) =>
                    onFilterChange({
                      type: val as ActionType | typeof ALL_FILTER_VALUE,
                    })
                  }
                >
                  {activityTypes.map((type) => (
                    <DropdownMenuRadioItem
                      key={type}
                      value={type}
                      className="text-sm"
                    >
                      {type === ALL_FILTER_VALUE ? t("all") : t(type)}
                    </DropdownMenuRadioItem>
                  ))}
                </DropdownMenuRadioGroup>
              </DropdownMenuGroup>

              <DropdownMenuSeparator className="my-1 bg-border" />
            </>
          )}

          <DropdownMenuGroup>
            <DropdownMenuSub>
              <DropdownMenuSubTrigger className="text-sm px-2 py-1.5">
                <span>{t("filterByItem")}</span>
                {selectedItem && (
                  <span className="ms-auto text-xs text-muted-foreground truncate max-w-[6rem]">
                    {selectedItem.name[locale]}
                  </span>
                )}
              </DropdownMenuSubTrigger>
              <DropdownMenuSubContent className="max-h-60 overflow-y-auto w-52 p-1 border border-border bg-card rounded-xl shadow-lg">
                <DropdownMenuRadioGroup
                  value={filter.itemIds[0] ?? ALL_FILTER_VALUE}
                  onValueChange={(val: string) =>
                    onFilterChange({
                      itemIds: val === ALL_FILTER_VALUE ? [] : [val],
                    })
                  }
                >
                  <DropdownMenuRadioItem
                    value={ALL_FILTER_VALUE}
                    className="text-sm"
                  >
                    {t("allItems")}
                  </DropdownMenuRadioItem>
                  {store.items.map((item) => (
                    <DropdownMenuRadioItem
                      key={item.id}
                      value={item.id}
                      className="text-sm truncate"
                    >
                      {item.name[locale]}
                    </DropdownMenuRadioItem>
                  ))}
                </DropdownMenuRadioGroup>
              </DropdownMenuSubContent>
            </DropdownMenuSub>

            <DropdownMenuSub>
              <DropdownMenuSubTrigger className="text-sm px-2 py-1.5">
                <span>{t("filterByUser")}</span>
                {selectedUser && (
                  <span className="ms-auto text-xs text-muted-foreground truncate max-w-[6rem]">
                    {selectedUser.name[locale]}
                  </span>
                )}
              </DropdownMenuSubTrigger>
              <DropdownMenuSubContent className="max-h-60 overflow-y-auto w-52 p-1 border border-border bg-card rounded-xl shadow-lg">
                <DropdownMenuRadioGroup
                  value={filter.userId}
                  onValueChange={(val: string) =>
                    onFilterChange({ userId: val })
                  }
                >
                  <DropdownMenuRadioItem
                    value={ALL_FILTER_VALUE}
                    className="text-sm"
                  >
                    {t("allUsers")}
                  </DropdownMenuRadioItem>
                  {store.users.map((user) => (
                    <DropdownMenuRadioItem
                      key={user.id}
                      value={user.id}
                      className="text-sm truncate"
                    >
                      {user.name[locale]}
                    </DropdownMenuRadioItem>
                  ))}
                </DropdownMenuRadioGroup>
              </DropdownMenuSubContent>
            </DropdownMenuSub>
          </DropdownMenuGroup>

          {activeCount > 0 && (
            <>
              <DropdownMenuSeparator className="my-1 bg-border" />
              <DropdownMenuItem
                variant="destructive"
                onClick={onReset}
                className="text-sm text-destructive focus:bg-destructive/10 focus:text-destructive cursor-pointer"
              >
                {t("clearAllFilters")}
              </DropdownMenuItem>
            </>
          )}
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  );
}
