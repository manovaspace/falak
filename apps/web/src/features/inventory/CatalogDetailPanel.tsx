"use client";

import { Button, EmptyState } from "@manovaspace/ui";
import { useDialog } from "../../components/Dialog";
import { InlineLoadError } from "../../components/InlineLoadError";
import { ItemAvatar } from "../../components/ItemAvatar";
import { BackButton, ToneBadge } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import { localizedName } from "../../lib/localized-name";
import type {
  CatalogActions,
  CatalogKind,
  Item,
  NamedEntity,
  Store,
} from "../../lib/store";
import { apiErrorMessageKey } from "../../shared/errors";
import { useCategories, useItem, useLocation } from "./api/lookups";
import { CategoryDetailCards } from "./catalog-detail/CategoryDetailCards";
import { ItemDetailCards } from "./catalog-detail/ItemDetailCards";
import { LocationDetailCards } from "./catalog-detail/LocationDetailCards";
import { ReasonDetailCards } from "./catalog-detail/ReasonDetailCards";

type EntityState = {
  status: "loading" | "ready" | "error" | "missing";
  entity?: Item | NamedEntity;
  retry(): void;
};

/**
 * The entry for `id`, read from its own endpoint: an item or location by id,
 * a category from the category list, a reason from the fixed list.
 */
function useCatalogEntity(
  kind: CatalogKind,
  id: string,
  store: Store,
): EntityState {
  const item = useItem(id, kind === "items");
  const location = useLocation(id, kind === "locations");
  const categories = useCategories(kind === "categories");

  if (kind === "items") {
    return { status: item.status, entity: item.data, retry: item.retry };
  }
  if (kind === "locations") {
    return {
      status: location.status,
      entity: location.data,
      retry: location.retry,
    };
  }
  if (kind === "categories") {
    if (categories.status !== "ready") {
      return { status: categories.status, retry: categories.retry };
    }
    const category = categories.data?.find((entry) => entry.id === id);
    return category
      ? { status: "ready", entity: category, retry: categories.retry }
      : { status: "missing", retry: categories.retry };
  }
  const reason = store.reasons.find((entry) => entry.id === id);
  return reason
    ? { status: "ready", entity: reason, retry: () => undefined }
    : { status: "missing", retry: () => undefined };
}

export default function CatalogDetailPanel({
  kind,
  id,
  store,
  catalog,
  onBack,
  onEdit,
}: {
  kind: CatalogKind;
  id: string;
  store: Store;
  catalog: CatalogActions;
  onBack: () => void;
  onEdit: (entity: Item | NamedEntity) => void;
}) {
  const { locale, t } = useI18n();
  const { confirm } = useDialog();
  const state = useCatalogEntity(kind, id, store);
  const entity = state.entity;

  if (state.status !== "ready" || !entity) {
    const missingTitle =
      kind === "items"
        ? t("itemNotFound")
        : kind === "locations"
          ? t("locationNotFound")
          : t("catalogEntryNotFound");
    return (
      <div className="pt-12 pb-8 max-[35rem]:pt-8">
        <div className="flex items-center gap-4 mb-6">
          <BackButton
            className="border-border bg-card"
            label={t("back")}
            onClick={onBack}
          />
        </div>
        {state.status === "loading" && (
          <p
            role="status"
            className="-mt-1.5 text-xs leading-relaxed text-muted-foreground"
          >
            {t("loading")}
          </p>
        )}
        {state.status === "error" && (
          <InlineLoadError
            message={t("catalogLoadFailed")}
            onRetry={state.retry}
          />
        )}
        {state.status === "missing" && <EmptyState title={missingTitle} />}
      </div>
    );
  }

  const isActive = entity.active !== false;
  // Waste reasons are a fixed list owned by the API; catalog writes need the
  // manage permission even if the route guard was bypassed.
  const readOnly = kind === "reasons" || !store.canManageCatalog;

  const handleToggleActive = async () => {
    if (isActive) {
      const ok = await confirm({
        title: t("deactivateConfirmTitle"),
        body: t("deactivateConfirmBody"),
        confirmLabel: t("deactivate"),
        tone: "warning",
      });
      if (!ok) return;
    }
    try {
      await catalog.setActive(kind, id, !isActive);
    } catch (error) {
      await confirm({
        title: t("actionFailedTitle"),
        body: t(apiErrorMessageKey(error)),
        confirmLabel: t("close"),
        cancelLabel: "",
        tone: "warning",
      });
    }
  };

  return (
    <div className="pt-12 pb-8 max-[35rem]:pt-8">
      <div className="flex items-center gap-4 mb-6">
        <BackButton
          className="border-border bg-card"
          label={t("back")}
          onClick={onBack}
        />
        {kind === "items" && <ItemAvatar item={entity as Item} />}
        <div>
          <h2 className="m-0 text-xl font-bold">
            {localizedName(entity, locale)}
          </h2>
          <div className="flex items-center gap-2 mt-1">
            <ToneBadge tone={isActive ? "success" : "neutral"}>
              {isActive ? t("active") : t("inactive")}
            </ToneBadge>
            <span className="text-xs text-muted-foreground">{t(kind)}</span>
          </div>
        </div>
      </div>

      {!readOnly && (
        <div className="flex gap-3 mb-6">
          <Button variant="secondary" onClick={() => onEdit(entity)}>
            {t("edit")}
          </Button>
          <Button variant="secondary" onClick={handleToggleActive}>
            {isActive ? t("deactivate") : t("activate")}
          </Button>
        </div>
      )}

      <div>
        {kind === "items" && (
          <ItemDetailCards item={entity as Item} store={store} />
        )}
        {kind === "locations" && (
          <LocationDetailCards
            location={entity as NamedEntity}
            store={store}
            locale={locale}
          />
        )}
        {kind === "categories" && (
          <CategoryDetailCards category={entity as NamedEntity} />
        )}
        {kind === "reasons" && (
          <ReasonDetailCards reason={entity as NamedEntity} locale={locale} />
        )}
      </div>
    </div>
  );
}
