"use client";

import {
  DecimalInput,
  EntityBrowser,
  EntityDataTable,
  EntityFilterBar,
  type EntityFilterChip,
  type EntityListQueryState,
  EntityPagination,
  Label,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { type ReactNode, useCallback, useEffect, useState } from "react";
import AlertsSheet from "../components/AlertsSheet";
import CatalogDetailPanel from "../components/CatalogDetailPanel";
import CatalogEntryDialog, {
  catalogTitleKeys,
} from "../components/CatalogEntryDialog";
import DatePicker from "../components/DatePicker";
import { DialogProvider, useDialog } from "../components/Dialog";
import Icon, { type IconName } from "../components/Icon";
import MainNav, { type MainTab } from "../components/MainNav";
import MenuSheet from "../components/MenuSheet";
import OperationsSheet from "../components/OperationsSheet";
import ReportsPage from "../components/ReportsPage";
import SearchableSelect from "../components/SearchableSelect";
import {
  Badge,
  Button,
  EmptyState,
  IconButton,
  PageTitle,
  PhoneField,
  SearchField,
  TextField,
} from "../components/ui";
import {
  type DateRange,
  getTodayDateString,
  isTransactionInDateRange,
  updateDateRangeFrom,
  updateDateRangeTo,
} from "../lib/date-filter";
import { useFeatureFlag } from "../lib/flags";
import { I18nProvider, type Locale, useI18n } from "../lib/i18n";
import { toLatinNumerals } from "../lib/numerals";
import {
  actionMeta,
  operationTitles,
  quickOperations,
} from "../lib/operations";
import {
  type ActionType,
  type ActivityFilter,
  ALL_FILTER_VALUE,
  addCatalogEntry,
  type CatalogKind,
  defaultActivityFilter,
  filterTransactions,
  type InventoryFilter,
  type Item,
  type ItemMovement,
  itemBalance,
  itemMovements,
  type Message,
  type MovementLine,
  markMessageRead,
  matchesInventoryFilter,
  type NamedEntity,
  type StockStatus,
  type Store,
  stockAlerts,
  stockStatus,
  type Transaction,
  todayTransactionCounts,
  type User,
  updateCategory,
  updateItem,
  updateLocation,
  updateReason,
  updateUser,
  useStore,
} from "../lib/store";

type Page =
  | "home"
  | "inventory"
  | "activity"
  | "settings"
  | "profile"
  | "catalog"
  | "team"
  | "reports";

function localized(entity: { name: Record<Locale, string> }, locale: Locale) {
  return entity.name[locale];
}

const catalogSearchKeys = {
  items: "searchItems",
  locations: "searchLocations",
  categories: "searchCategories",
  reasons: "searchReasons",
} as const;

function formatNumber(value: number, locale: Locale) {
  return new Intl.NumberFormat(locale === "fa" ? "fa-IR" : "en-US", {
    maximumFractionDigits: 2,
  }).format(value);
}

function formatDate(date: string, locale: Locale) {
  return new Intl.DateTimeFormat(locale === "fa" ? "fa-IR" : "en-US", {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(new Date(date));
}

export default function App() {
  return (
    <I18nProvider>
      <DialogProvider>
        <FrytoApp />
      </DialogProvider>
    </I18nProvider>
  );
}

function FrytoApp() {
  const data = useStore();
  const [sessionId, setSessionId] = useState<string | null>(null);
  const [mounted, setMounted] = useState(false);

  useEffect(() => {
    setMounted(true);
    try {
      const saved = localStorage.getItem("fryto-session");
      if (saved) setSessionId(saved);
    } catch {}
  }, []);

  const [page, setPage] = useState<Page>("home");
  const [selectedTransactionId, setSelectedTransactionId] = useState<
    string | null
  >(null);
  const [activeAction, setActiveAction] = useState<ActionType | null>(null);
  const [inventoryFilter, setInventoryFilter] =
    useState<InventoryFilter>("all");
  // Changing this remounts the inventory page so each visit starts at its list.
  const [inventoryVisit, setInventoryVisit] = useState(0);
  const [activityFilter, setActivityFilter] = useState<ActivityFilter>(
    defaultActivityFilter,
  );
  const [activityDateRange, setActivityDateRange] = useState<DateRange>(() => ({
    from: "",
    to: undefined,
  }));
  const selectedTransaction = data.store.transactions.find(
    (transaction) => transaction.id === selectedTransactionId,
  );
  const user = data.store.users.find(
    (candidate) => candidate.id === sessionId && candidate.active,
  );

  const login = (phone: string, pin: string) => {
    const match = data.store.users.find(
      (candidate) =>
        candidate.phone === phone && candidate.pin === pin && candidate.active,
    );
    if (!match) return false;
    localStorage.setItem("fryto-session", match.id);
    setSessionId(match.id);
    return true;
  };

  const navigate = (next: Page, filter: InventoryFilter = "all") => {
    setSelectedTransactionId(null);
    setInventoryFilter(filter);
    if (next === "inventory") setInventoryVisit((visit) => visit + 1);
    setPage(next);
  };

  const logout = () => {
    localStorage.removeItem("fryto-session");
    setSessionId(null);
    navigate("home");
  };

  if (!mounted) return null;
  if (!user) return <LoginPage onLogin={login} />;

  if (activeAction) {
    return activeAction === "adjust" ? (
      <AdjustWizard
        store={data.store}
        user={user}
        onSubmit={data.setActualBalance}
        onClose={() => setActiveAction(null)}
      />
    ) : (
      <MovementWizard
        type={activeAction}
        store={data.store}
        user={user}
        onSubmit={data.addTransaction}
        onClose={() => setActiveAction(null)}
      />
    );
  }

  return (
    <AppShell
      page={page}
      setPage={navigate}
      user={user}
      store={data.store}
      onOpenInventory={(filter) => navigate("inventory", filter)}
      onAction={setActiveAction}
    >
      {selectedTransaction ? (
        <TransactionPage
          store={data.store}
          transaction={selectedTransaction}
          onBack={() => setSelectedTransactionId(null)}
        />
      ) : (
        <>
          {page === "home" && (
            <HomePage
              store={data.store}
              user={user}
              onAction={setActiveAction}
              onViewActivity={() => navigate("activity")}
              onOpenTransaction={setSelectedTransactionId}
            />
          )}
          {page === "inventory" && (
            <InventoryPage
              key={inventoryVisit}
              store={data.store}
              update={data.update}
              filter={inventoryFilter}
              onFilterChange={setInventoryFilter}
            />
          )}
          {page === "activity" && (
            <ActivityPage
              store={data.store}
              filter={activityFilter}
              onFilterChange={setActivityFilter}
              dateRange={activityDateRange}
              onDateRangeChange={setActivityDateRange}
              onBack={() => navigate("home")}
              onNavigateReports={() => navigate("reports")}
              onOpenTransaction={setSelectedTransactionId}
            />
          )}
          {page === "reports" && (
            <ReportsPage
              store={data.store}
              onBack={() => navigate("activity")}
              onOpenTransaction={setSelectedTransactionId}
            />
          )}
          {page === "settings" && <SettingsPage />}
          {page === "catalog" && user.role === "admin" && (
            <CatalogPage store={data.store} update={data.update} />
          )}
          {page === "team" && user.role === "admin" && (
            <TeamPage
              store={data.store}
              update={data.update}
              user={user}
              onOpenTransaction={setSelectedTransactionId}
            />
          )}
          {page === "profile" && (
            <ProfilePage
              user={user}
              messages={data.store.messages.filter(
                (message) => message.userId === user.id,
              )}
              onReadMessage={(messageId) =>
                data.update((current) => markMessageRead(current, messageId))
              }
              onBack={() => navigate("home")}
              onLogout={logout}
            />
          )}
        </>
      )}
    </AppShell>
  );
}

function LoginPage({
  onLogin,
}: {
  onLogin: (phone: string, pin: string) => boolean;
}) {
  const { locale, setLocale, t } = useI18n();
  const [phone, setPhone] = useState("");
  const [pin, setPin] = useState("");
  const [error, setError] = useState("");
  const showQuickLogin = useFeatureFlag("quickLogin");

  const submit = (event: React.FormEvent) => {
    event.preventDefault();
    if (!onLogin(phone.replace(/\s/g, ""), pin)) setError(t("invalidLogin"));
  };

  const handleQuickLogin = (quickPhone: string, quickPin: string) => {
    setPhone(quickPhone);
    setPin(quickPin);
    setError("");
    if (!onLogin(quickPhone, quickPin)) {
      setError(t("invalidLogin"));
    }
  };

  return (
    <main className="login-page">
      <div className="login-decoration login-decoration--one" />
      <div className="login-decoration login-decoration--two" />
      <div className="login-panel">
        <div className="brand brand--login">
          <span className="brand__mark">
            <Icon name="box" />
          </span>
          <span>{t("appName")}</span>
        </div>
        <div className="login-copy">
          <h1>{t("loginTitle")}</h1>
          <p>{t("loginSubtitle")}</p>
        </div>
        <form onSubmit={submit} className="login-form">
          <PhoneField
            label={t("phone")}
            value={phone}
            onChange={(val) => {
              setPhone(val);
              setError("");
            }}
          />
          <TextField
            label={t("pin")}
            type="password"
            inputMode="numeric"
            autoComplete="current-password"
            maxLength={4}
            value={pin}
            onChange={(event) => {
              setPin(toLatinNumerals(event.target.value).replace(/\D/g, ""));
              setError("");
            }}
            placeholder="••••"
            dir="ltr"
            error={error}
          />
          <Button type="submit" className="button--wide">
            {t("login")}
          </Button>
        </form>

        {showQuickLogin && (
          <div className="dev-login-actions">
            <div className="dev-login-divider">
              <span>{t("devQuickLogin")}</span>
            </div>
            <div className="dev-login-buttons">
              <Button
                type="button"
                variant="secondary"
                className="button--wide"
                onClick={() => handleQuickLogin("09120000001", "1111")}
              >
                {t("loginAsAdmin")}
              </Button>
              <Button
                type="button"
                variant="secondary"
                className="button--wide"
                onClick={() => handleQuickLogin("09120000002", "1111")}
              >
                {t("loginAsStaff")}
              </Button>
            </div>
          </div>
        )}

        <button
          type="button"
          className="language-switch"
          onClick={() => setLocale(locale === "fa" ? "en" : "fa")}
        >
          <Icon name="language" />
          {locale === "fa" ? "English" : "فارسی"}
        </button>
      </div>
      <aside className="login-story">
        <div className="story-visual">
          <div className="story-box story-box--large">
            <Icon name="box" />
          </div>
          <div className="story-route">
            <span />
            <span />
            <span />
          </div>
          <div className="story-box story-box--small">
            <Icon name="check" />
          </div>
        </div>
        <h2>{t("appTagline")}</h2>
        <p>
          {locale === "fa"
            ? "ورود، انتقال و مصرف کالاها؛ همه در یک جریان روشن."
            : "Receive, move, and use stock in one clear flow."}
        </p>
      </aside>
    </main>
  );
}

function AppShell({
  page,
  setPage,
  user,
  store,
  onOpenInventory,
  onAction,
  children,
}: {
  page: Page;
  setPage: (page: Page) => void;
  user: User;
  store: Store;
  onOpenInventory: (filter: InventoryFilter) => void;
  onAction: (action: ActionType) => void;
  children: ReactNode;
}) {
  const { locale, t } = useI18n();
  const [operationsOpen, setOperationsOpen] = useState(false);
  const [menuOpen, setMenuOpen] = useState(false);
  const [alertsOpen, setAlertsOpen] = useState(false);
  const closeOperations = useCallback(() => setOperationsOpen(false), []);
  const closeAlerts = useCallback(() => setAlertsOpen(false), []);
  const alerts = stockAlerts(store);
  const alertCount = alerts.out.length + alerts.low.length;
  const mainTab: MainTab | null =
    page === "home" || page === "inventory" || page === "activity"
      ? page
      : null;

  return (
    <div className="app-shell">
      <header className="topbar">
        <div className="topbar__side topbar__side--start">
          <button
            type="button"
            className="icon-button topbar-bell"
            aria-label={t("alerts")}
            title={t("alerts")}
            aria-haspopup="dialog"
            aria-expanded={alertsOpen}
            onClick={() => setAlertsOpen(true)}
          >
            <Icon name="bell" />
            {alertCount > 0 && (
              <span className="topbar-bell__count">
                {formatNumber(alertCount, locale)}
              </span>
            )}
          </button>
        </div>
        <div className="brand">
          <span>{t("appName")}</span>
        </div>
        <div className="topbar__side topbar__side--end">
          <IconButton
            icon="menu"
            label={t("menu")}
            aria-haspopup="dialog"
            aria-expanded={menuOpen}
            onClick={() => setMenuOpen(true)}
          />
        </div>
      </header>
      <main className="app-content">{children}</main>
      <MainNav
        activeTab={mainTab}
        operationsOpen={operationsOpen}
        onNavigate={setPage}
        onOpenOperations={() => setOperationsOpen(true)}
        onOpenAdjust={() => onAction("adjust")}
      />
      {operationsOpen && (
        <OperationsSheet
          actions={quickOperations}
          onSelect={(action) => {
            setOperationsOpen(false);
            onAction(action);
          }}
          onClose={closeOperations}
        />
      )}
      <MenuSheet
        open={menuOpen}
        onOpenChange={setMenuOpen}
        user={user}
        onSelect={setPage}
      />
      {alertsOpen && (
        <AlertsSheet
          store={store}
          onOpenInventory={(filter) => {
            setAlertsOpen(false);
            onOpenInventory(filter);
          }}
          onClose={closeAlerts}
        />
      )}
    </div>
  );
}

function HomePage({
  store,
  user,
  onAction,
  onViewActivity,
  onOpenTransaction,
}: {
  store: Store;
  user: User;
  onAction: (action: ActionType) => void;
  onViewActivity: () => void;
  onOpenTransaction: (id: string) => void;
}) {
  const { t, locale } = useI18n();
  const todayCounts = todayTransactionCounts(store);
  const operations: Exclude<ActionType, "adjust">[] = [
    "receive",
    "transfer",
    "consume",
    "waste",
  ];

  return (
    <div className="page home-page">
      <section className="action-grid" aria-label={t("operations")}>
        {operations.map((action) => {
          const meta = actionMeta[action];
          return (
            <button
              type="button"
              key={action}
              className={`action-card action-card--${meta.tone}`}
              onClick={() => onAction(action)}
            >
              <span className="action-card__icon">
                <Icon name={meta.icon} />
              </span>
              <span className="action-card__copy">
                <strong>{t(operationTitles[action])}</strong>
                <small>{t(`${action}Hint` as "receiveHint")}</small>
                <span className="action-card__count">
                  <span className="action-card__count-value">
                    {formatNumber(todayCounts[action], locale)}
                  </span>
                  <span className="action-card__count-label">
                    {t("todayEntries")}
                  </span>
                </span>
              </span>
              <Icon name="chevron" className="action-card__arrow" />
            </button>
          );
        })}
      </section>
      <section className="section-block">
        {user.role === "admin" && (
          <button
            type="button"
            className="adjust-strip"
            onClick={() => onAction("adjust")}
          >
            <span className="adjust-strip__icon">
              <Icon name="adjust" />
            </span>
            <span className="adjust-strip__copy">
              <strong>{t("adjust")}</strong>
              <small>{t("adjustHint")}</small>
            </span>
            <Icon name="chevron" className="adjust-strip__arrow" />
          </button>
        )}
        <div className="section-heading">
          <h2>{t("recentActivity")}</h2>
          <button type="button" onClick={onViewActivity}>
            {t("viewAll")}
          </button>
        </div>
        <div className="activity-list">
          {store.transactions.slice(0, 3).map((transaction) => (
            <ActivityRow
              key={transaction.id}
              transaction={transaction}
              store={store}
              onOpen={() => onOpenTransaction(transaction.id)}
            />
          ))}
        </div>
      </section>
    </div>
  );
}

type InventoryTab = "items" | "locations";

type InventoryView =
  | { kind: "list" }
  | { kind: "item"; itemId: string }
  | { kind: "location"; locationId: string };

const RECENT_MOVEMENT_LIMIT = 10;

function InventoryPage({
  store,
  update,
  filter,
  onFilterChange,
}: {
  store: Store;
  update: (updater: (store: Store) => Store) => void;
  filter: InventoryFilter;
  onFilterChange: (filter: InventoryFilter) => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const [tab, setTab] = useState<InventoryTab>("items");
  const [view, setView] = useState<InventoryView>({ kind: "list" });
  const [query, setQuery] = useState("");
  const [addingItem, setAddingItem] = useState(false);

  const backToList = () => setView({ kind: "list" });

  if (view.kind === "item") {
    return (
      <ItemDetailPage
        store={store}
        item={store.items.find((entry) => entry.id === view.itemId)!}
        onBack={backToList}
      />
    );
  }

  if (view.kind === "location") {
    return (
      <LocationDetailPage
        store={store}
        location={
          store.locations.find((entry) => entry.id === view.locationId)!
        }
        onBack={backToList}
      />
    );
  }

  const normalizedQuery = query.toLowerCase();
  const filters: { id: InventoryFilter; label: string }[] = [
    { id: "all", label: t("all") },
    { id: "low", label: t("lowStock") },
    { id: "out", label: t("outOfStock") },
  ];
  const matchingQueryItems = store.items.filter((item) =>
    localized(item, locale).toLowerCase().includes(normalizedQuery),
  );
  const filterCounts: Record<InventoryFilter, number> = {
    all: matchingQueryItems.length,
    low: matchingQueryItems.filter((item) =>
      matchesInventoryFilter(store, item, "low"),
    ).length,
    out: matchingQueryItems.filter((item) =>
      matchesInventoryFilter(store, item, "out"),
    ).length,
  };
  const items = matchingQueryItems.filter((item) =>
    matchesInventoryFilter(store, item, filter),
  );
  const locations = store.locations.filter((location) =>
    localized(location, locale).toLowerCase().includes(normalizedQuery),
  );

  return (
    <div className="page">
      <PageTitle
        title={t("inventory")}
        subtitle={tab === "items" ? t("allStock") : undefined}
      />
      <div className="segmented-control inventory-tabs">
        <button
          type="button"
          className={tab === "locations" ? "is-active" : ""}
          aria-pressed={tab === "locations"}
          onClick={() => setTab("locations")}
        >
          {t("locations")}
        </button>
        <button
          type="button"
          className={tab === "items" ? "is-active" : ""}
          aria-pressed={tab === "items"}
          onClick={() => setTab("items")}
        >
          {t("items")}
        </button>
      </div>
      <div className="toolbar inventory-toolbar">
        <SearchField
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder={t(tab === "items" ? "searchItems" : "searchLocations")}
        />
        {tab === "items" && (
          <IconButton
            className="toolbar-add"
            icon="plus"
            label={t("addItem")}
            onClick={() => setAddingItem(true)}
          />
        )}
      </div>
      {tab === "items" ? (
        <>
          <div
            className="filter-row inventory-filters"
            aria-label={t("status")}
          >
            {filters.map((entry) => {
              const count = filterCounts[entry.id];
              const countTone =
                entry.id !== "all" && count > 0
                  ? `filter-pill__count--${entry.id}`
                  : "";
              return (
                <button
                  type="button"
                  key={entry.id}
                  className={
                    filter === entry.id
                      ? "filter-pill is-active"
                      : "filter-pill"
                  }
                  aria-pressed={filter === entry.id}
                  onClick={() => onFilterChange(entry.id)}
                >
                  <span>{entry.label}</span>
                  <span className={`filter-pill__count ${countTone}`}>
                    {localizeDigits(String(count))}
                  </span>
                </button>
              );
            })}
          </div>
          <div className="entity-list inventory-list">
            {!items.length && <EmptyState icon="box" title={t("noResults")} />}
            {items.map((item) => (
              <button
                type="button"
                key={item.id}
                className="entity-card"
                onClick={() => setView({ kind: "item", itemId: item.id })}
              >
                <ItemAvatar item={item} />
                <span className="entity-card__copy">
                  <strong>{localized(item, locale)}</strong>
                  <small>
                    {localized(
                      store.categories.find(
                        (category) => category.id === item.categoryId,
                      )!,
                      locale,
                    )}
                  </small>
                </span>
                <span className="balance-value">
                  <strong>
                    {formatNumber(itemBalance(store, item.id), locale)}
                  </strong>
                  <small>{t(item.unit)}</small>
                </span>
                <StockStatusBadge status={stockStatus(store, item)} />
                <Icon name="chevron" />
              </button>
            ))}
          </div>
        </>
      ) : (
        <div className="entity-list location-list">
          {!locations.length && (
            <EmptyState icon="location" title={t("noResults")} />
          )}
          {locations.map((location) => {
            const itemCount = store.items.filter(
              (item) => itemBalance(store, item.id, location.id) !== 0,
            ).length;
            return (
              <button
                type="button"
                key={location.id}
                className="entity-card"
                onClick={() =>
                  setView({ kind: "location", locationId: location.id })
                }
              >
                <span className="location-row__icon">
                  <Icon name="location" />
                </span>
                <span className="entity-card__copy">
                  <strong>{localized(location, locale)}</strong>
                  <small>
                    {formatNumber(itemCount, locale)} {t("items")}
                  </small>
                </span>
                <Icon name="chevron" />
              </button>
            );
          })}
        </div>
      )}
      {addingItem && (
        <CatalogEntryDialog
          kind="items"
          store={store}
          onClose={() => setAddingItem(false)}
          onSave={(entry) => {
            update((current) => addCatalogEntry(current, entry));
            setAddingItem(false);
          }}
        />
      )}
    </div>
  );
}

function StockStatusBadge({ status }: { status: StockStatus }) {
  const { t } = useI18n();
  const tones = { ok: "success", low: "warning", out: "danger" } as const;
  const labels = { ok: "inStock", low: "lowStock", out: "outOfStock" } as const;
  return <Badge tone={tones[status]}>{t(labels[status])}</Badge>;
}

function ItemDetailPage({
  store,
  item,
  onBack,
}: {
  store: Store;
  item: Item;
  onBack: () => void;
}) {
  const { locale, t } = useI18n();
  const category = store.categories.find(
    (entry) => entry.id === item.categoryId,
  )!;
  const movements = itemMovements(store, item.id).slice(
    0,
    RECENT_MOVEMENT_LIMIT,
  );

  return (
    <div className="page">
      <PageTitle
        title={localized(item, locale)}
        subtitle={localized(category, locale)}
        leading={
          <IconButton
            className="page-back"
            icon="back"
            label={t("back")}
            onClick={onBack}
          />
        }
      />
      <section className="detail-summary">
        <ItemAvatar item={item} />
        <dl className="detail-summary__facts">
          <div>
            <dt>{t("totalStock")}</dt>
            <dd>
              {formatNumber(itemBalance(store, item.id), locale)} {t(item.unit)}
            </dd>
          </div>
          <div>
            <dt>{t("minimumStock")}</dt>
            <dd>
              {item.minStock === undefined
                ? t("notSet")
                : `${formatNumber(item.minStock, locale)} ${t(item.unit)}`}
            </dd>
          </div>
          <div>
            <dt>{t("status")}</dt>
            <dd>
              <StockStatusBadge status={stockStatus(store, item)} />
            </dd>
          </div>
        </dl>
      </section>
      <section className="section-block">
        <div className="section-heading">
          <h2>{t("stockByLocation")}</h2>
        </div>
        <div className="management-list">
          {store.locations.map((location) => (
            <article className="management-row" key={location.id}>
              <span className="list-dot" />
              <span>
                <strong>{localized(location, locale)}</strong>
              </span>
              <span className="balance-value">
                <strong>
                  {formatNumber(
                    itemBalance(store, item.id, location.id),
                    locale,
                  )}
                </strong>
                <small>{t(item.unit)}</small>
              </span>
            </article>
          ))}
        </div>
      </section>
      <section className="section-block">
        <div className="section-heading">
          <h2>{t("recentActivity")}</h2>
        </div>
        {movements.length ? (
          <div className="activity-list">
            {movements.map((movement, index) => (
              <ItemMovementRow
                key={`${movement.transaction.id}-${index}`}
                store={store}
                item={item}
                movement={movement}
              />
            ))}
          </div>
        ) : (
          <EmptyState icon="history" title={t("noActivity")} />
        )}
      </section>
    </div>
  );
}

function ItemMovementRow({
  store,
  item,
  movement,
}: {
  store: Store;
  item: Item;
  movement: ItemMovement;
}) {
  const { locale, t } = useI18n();
  const { transaction, line } = movement;
  const meta = actionMeta[transaction.type];
  // A transfer leaves one location and enters another, so it has no sign.
  const sign = line.to && !line.from ? "+" : line.from && !line.to ? "−" : "";
  const placeOf = (label: string, locationId?: string) => {
    const location = store.locations.find((entry) => entry.id === locationId);
    return location ? `${label}: ${localized(location, locale)}` : null;
  };
  const places = [
    placeOf(t("source"), line.from),
    placeOf(t("destination"), line.to),
  ]
    .filter(Boolean)
    .join(" · ");

  return (
    <article className="activity-row">
      <span className={`activity-row__icon action-card--${meta.tone}`}>
        <Icon name={meta.icon} />
      </span>
      <span className="activity-row__copy">
        <strong>{t(transaction.type)}</strong>
        <small>
          {formatDate(transaction.createdAt, locale)}
          {places && ` · ${places}`}
        </small>
      </span>
      <span className="balance-value">
        <strong>
          {sign}
          {formatNumber(line.quantity, locale)}
        </strong>
        <small>{t(item.unit)}</small>
      </span>
    </article>
  );
}

function LocationDetailPage({
  store,
  location,
  onBack,
}: {
  store: Store;
  location: NamedEntity;
  onBack: () => void;
}) {
  const { locale, t } = useI18n();
  const rows = store.items
    .map((item) => ({
      item,
      balance: itemBalance(store, item.id, location.id),
    }))
    .filter((row) => row.balance !== 0);

  return (
    <div className="page">
      <PageTitle
        title={localized(location, locale)}
        subtitle={`${formatNumber(rows.length, locale)} ${t("items")}`}
        leading={
          <IconButton
            className="page-back"
            icon="back"
            label={t("back")}
            onClick={onBack}
          />
        }
      />
      {rows.length ? (
        <div className="management-list">
          {rows.map(({ item, balance }) => (
            <article className="management-row" key={item.id}>
              <ItemAvatar item={item} />
              <span>
                <strong>{localized(item, locale)}</strong>
                <small>
                  {localized(
                    store.categories.find(
                      (category) => category.id === item.categoryId,
                    )!,
                    locale,
                  )}
                </small>
              </span>
              <span className="balance-value">
                <strong>{formatNumber(balance, locale)}</strong>
                <small>{t(item.unit)}</small>
              </span>
            </article>
          ))}
        </div>
      ) : (
        <EmptyState icon="box" title={t("noStockInLocation")} />
      )}
    </div>
  );
}

const actionToneMap: Record<
  ActionType,
  "success" | "warning" | "danger" | "neutral"
> = {
  receive: "success",
  transfer: "neutral",
  waste: "danger",
  consume: "warning",
  adjust: "neutral",
};

function TransactionMovementSummary({
  transaction,
  store,
}: {
  transaction: Transaction;
  store: Store;
}) {
  const { locale } = useI18n();
  const [firstLine] = transaction.lines;
  if (!firstLine) return <span>—</span>;

  const fromLoc = firstLine.from
    ? store.locations.find((l) => l.id === firstLine.from)
    : undefined;
  const toLoc = firstLine.to
    ? store.locations.find((l) => l.id === firstLine.to)
    : undefined;
  const reason = firstLine.reasonId
    ? store.reasons.find((r) => r.id === firstLine.reasonId)
    : undefined;

  if (transaction.type === "transfer" && fromLoc && toLoc) {
    return (
      <span className="font-mono text-xs">
        {localized(fromLoc, locale)} → {localized(toLoc, locale)}
      </span>
    );
  }

  if (transaction.type === "receive" && toLoc) {
    return <span>{localized(toLoc, locale)}</span>;
  }

  if (fromLoc) {
    return (
      <span>
        {localized(fromLoc, locale)}
        {reason ? ` (${localized(reason, locale)})` : ""}
      </span>
    );
  }

  return reason ? <span>{localized(reason, locale)}</span> : <span>—</span>;
}

function ActivityPage({
  store,
  filter,
  onFilterChange,
  dateRange,
  onDateRangeChange,
  onBack,
  onNavigateReports,
  onOpenTransaction,
}: {
  store: Store;
  filter: ActivityFilter;
  onFilterChange: (filter: ActivityFilter) => void;
  dateRange: DateRange;
  onDateRangeChange: (range: DateRange) => void;
  onBack: () => void;
  onNavigateReports?: () => void;
  onOpenTransaction: (id: string) => void;
}) {
  const { locale, t } = useI18n();
  const [page, setPage] = useState(1);
  const PAGE_SIZE = 15;

  const handleFromChange = (newFrom: string) => {
    const updated = updateDateRangeFrom(dateRange, newFrom);
    onDateRangeChange(updated);
    setPage(1);
  };

  const handleToChange = (newTo: string) => {
    const updated = updateDateRangeTo(dateRange, newTo);
    onDateRangeChange(updated);
    setPage(1);
  };

  const handleClearTo = () => {
    onDateRangeChange({ from: dateRange.from, to: undefined });
    setPage(1);
  };

  const handleFilterPatch = (patch: Partial<ActivityFilter>) => {
    onFilterChange({ ...filter, ...patch });
    setPage(1);
  };

  const handleResetAll = () => {
    onFilterChange(defaultActivityFilter);
    onDateRangeChange({ from: "", to: undefined });
    setPage(1);
  };

  // 1. Filter by ActivityFilter (type, itemId, userId, categoryId)
  const matchedTransactions = filterTransactions(
    store.transactions,
    filter,
    store,
  );

  // 2. Filter by DateRange (from, to)
  // When dateRange.from is empty (the default visible state), default results to today
  const effectiveDateRange: DateRange =
    dateRange.from && dateRange.from.trim() !== ""
      ? dateRange
      : { from: getTodayDateString(), to: getTodayDateString() };

  const inRangeTransactions = matchedTransactions.filter((tx) =>
    isTransactionInDateRange(tx.createdAt, effectiveDateRange),
  );

  // 3. Sort by date descending (most recent first)
  const sortedTransactions = [...inRangeTransactions].sort((a, b) => {
    const timeA = new Date(a.createdAt).getTime();
    const timeB = new Date(b.createdAt).getTime();
    return timeB - timeA;
  });

  // 4. Pagination
  const totalPages = Math.max(
    1,
    Math.ceil(sortedTransactions.length / PAGE_SIZE),
  );
  const safePage = Math.min(Math.max(1, page), totalPages);
  const startIndex = (safePage - 1) * PAGE_SIZE;
  const paginatedTransactions = sortedTransactions.slice(
    startIndex,
    startIndex + PAGE_SIZE,
  );

  const selectedItem =
    filter.itemId !== ALL_FILTER_VALUE
      ? store.items.find((item) => item.id === filter.itemId)
      : null;

  const selectedUser =
    filter.userId !== ALL_FILTER_VALUE
      ? store.users.find((user) => user.id === filter.userId)
      : null;

  const selectedCategory =
    filter.categoryId && filter.categoryId !== ALL_FILTER_VALUE
      ? store.categories.find((c) => c.id === filter.categoryId)
      : null;

  const hasActiveFilters =
    filter.type !== ALL_FILTER_VALUE ||
    filter.itemId !== ALL_FILTER_VALUE ||
    filter.userId !== ALL_FILTER_VALUE ||
    Boolean(filter.categoryId && filter.categoryId !== ALL_FILTER_VALUE) ||
    Boolean(dateRange.from && dateRange.from.trim() !== "");

  const queryState: EntityListQueryState = {
    isLoading: false,
    isError: false,
    isEmpty: sortedTransactions.length === 0,
    hasActiveFilters,
    loadErrorMessage: "",
    emptyMessage: t("noActivity"),
    emptyFilteredMessage: t("noOperationsFound"),
    clearFiltersLabel: t("clearAllFilters"),
    onClearFilters: handleResetAll,
  };

  const tableHeader = (
    <TableHeader>
      <TableRow className="border-b border-border bg-surface-sunken/40">
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground w-40">
          {t("date")}
        </TableHead>
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground w-28">
          {t("filterByType")}
        </TableHead>
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground">
          {t("summary")}
        </TableHead>
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground">
          {t("movement")}
        </TableHead>
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground w-36">
          {t("operator")}
        </TableHead>
        <TableHead className="py-3 px-4 text-xs font-semibold text-muted-foreground w-24 text-end">
          {t("status")}
        </TableHead>
      </TableRow>
    </TableHeader>
  );

  const mobileList = (
    <div className="divide-y divide-border">
      {paginatedTransactions.map((tx) => (
        <ActivityRow
          key={tx.id}
          transaction={tx}
          store={store}
          detailed
          onOpen={() => onOpenTransaction(tx.id)}
        />
      ))}
    </div>
  );

  const filterChips: EntityFilterChip[] = [];

  if (filter.type !== ALL_FILTER_VALUE) {
    filterChips.push({
      key: "type",
      label: `${t("filterByType")}: ${t(filter.type)}`,
      onRemove: () => handleFilterPatch({ type: ALL_FILTER_VALUE }),
    });
  }

  if (selectedCategory) {
    filterChips.push({
      key: "category",
      label: `${t("categories")}: ${selectedCategory.name[locale]}`,
      onRemove: () => handleFilterPatch({ categoryId: ALL_FILTER_VALUE }),
    });
  }

  if (selectedItem) {
    filterChips.push({
      key: "item",
      label: `${t("filterByItem")}: ${selectedItem.name[locale]}`,
      onRemove: () => handleFilterPatch({ itemId: ALL_FILTER_VALUE }),
    });
  }

  if (selectedUser) {
    filterChips.push({
      key: "user",
      label: `${t("filterByUser")}: ${localized(selectedUser, locale)}`,
      onRemove: () => handleFilterPatch({ userId: ALL_FILTER_VALUE }),
    });
  }

  if (dateRange.from && dateRange.from.trim() !== "") {
    filterChips.push({
      key: "date",
      label: `${t("date")}: ${dateRange.from}${dateRange.to && dateRange.to !== dateRange.from ? ` تا ${dateRange.to}` : ""}`,
      onRemove: () => onDateRangeChange({ from: "", to: undefined }),
    });
  }

  return (
    <div className="page !pt-1 !pb-4">
      <EntityBrowser
        className="space-y-2 !py-0 sm:!py-1 max-w-6xl [&>div:first-child]:mb-0 [&>div:first-child]:flex-row [&>div:first-child]:items-center [&>div:first-child]:justify-between [&>div:first-child]:gap-2 [&>div:first-child_h2]:text-base [&>div:first-child_h2]:sm:text-lg [&>div:first-child_h2]:font-bold [&>div:first-child_h2]:inline-flex [&>div:first-child_h2]:items-baseline [&>div:first-child_h2]:gap-2 [&>div:first-child_p]:inline-block [&>div:first-child_p]:mt-0 [&>div:first-child_p]:text-xs [&>div:first-child_.shrink-0]:pt-0"
        title={t("history")}
        description={`${formatNumber(sortedTransactions.length, locale)} ${t("transactions")}`}
        primaryAction={
          <div className="flex items-center gap-1.5">
            {onNavigateReports && (
              <Button
                variant="secondary"
                className="h-7.5 px-2.5 text-xs"
                icon="chart"
                onClick={onNavigateReports}
              >
                {t("reports")}
              </Button>
            )}
            <IconButton
              className="page-back size-8"
              icon="back"
              label={t("back")}
              onClick={onBack}
            />
          </div>
        }
        toolbar={
          <EntityFilterBar
            chips={filterChips}
            clearAllLabel={t("clearAllFilters")}
            onClearAll={handleResetAll}
            removeChipLabel={t("clearFilter")}
            filtersLabel={t("filters")}
            filtersSheetTitle={t("filters")}
            showResultsLabel={t("showResults")}
            className="text-xs"
          >
            {/* 1. Operation Type Dropdown */}
            <div className="flex flex-col gap-1 w-full sm:w-auto">
              <Label className="text-xs font-semibold text-muted-foreground block h-4 leading-4">
                {t("filterByType")}
              </Label>
              <Select
                value={filter.type}
                onValueChange={(val: string) =>
                  handleFilterPatch({
                    type: val as ActionType | typeof ALL_FILTER_VALUE,
                  })
                }
              >
                <SelectTrigger
                  size="sm"
                  className="w-full sm:w-36 h-8 text-xs rounded-lg border-border bg-card"
                >
                  <SelectValue placeholder={t("filterByType")} />
                </SelectTrigger>
                <SelectContent className="rounded-xl border border-border bg-card shadow-lg z-50">
                  <SelectItem value={ALL_FILTER_VALUE} className="text-xs">
                    {locale === "fa" ? "همه عملیات‌ها" : "All operations"}
                  </SelectItem>
                  <SelectItem value="receive" className="text-xs">
                    {t("receive")}
                  </SelectItem>
                  <SelectItem value="transfer" className="text-xs">
                    {t("transfer")}
                  </SelectItem>
                  <SelectItem value="waste" className="text-xs">
                    {t("waste")}
                  </SelectItem>
                  <SelectItem value="consume" className="text-xs">
                    {t("consume")}
                  </SelectItem>
                  <SelectItem value="adjust" className="text-xs">
                    {t("adjust")}
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>

            {/* 2. Category Dropdown */}
            <div className="flex flex-col gap-1 w-full sm:w-auto">
              <Label className="text-xs font-semibold text-muted-foreground block h-4 leading-4">
                {t("categories")}
              </Label>
              <Select
                value={filter.categoryId || ALL_FILTER_VALUE}
                onValueChange={(val: string) =>
                  handleFilterPatch({ categoryId: val })
                }
              >
                <SelectTrigger
                  size="sm"
                  className="w-full sm:w-36 h-8 text-xs rounded-lg border-border bg-card"
                >
                  <SelectValue placeholder={t("categories")} />
                </SelectTrigger>
                <SelectContent className="rounded-xl border border-border bg-card shadow-lg z-50 max-h-60">
                  <SelectItem value={ALL_FILTER_VALUE} className="text-xs">
                    {locale === "fa" ? "همه دسته‌بندی‌ها" : "All categories"}
                  </SelectItem>
                  {store.categories.map((c) => (
                    <SelectItem key={c.id} value={c.id} className="text-xs">
                      {c.name[locale]}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            {/* 3. Searchable Item Dropdown with search bar */}
            <div className="flex flex-col gap-1 w-full sm:w-auto">
              <Label className="text-xs font-semibold text-muted-foreground block h-4 leading-4">
                {t("items")}
              </Label>
              <SearchableSelect
                value={filter.itemId}
                onValueChange={(val: string) =>
                  handleFilterPatch({ itemId: val })
                }
                placeholder={t("filterByItem")}
                searchPlaceholder={
                  locale === "fa" ? "جستجوی کالا..." : "Search items..."
                }
                emptyMessage={
                  locale === "fa"
                    ? "کالایی با این نام یافت نشد"
                    : "No items found"
                }
                options={[
                  {
                    value: ALL_FILTER_VALUE,
                    label: locale === "fa" ? "همه کالاها" : "All items",
                  },
                  ...store.items
                    .filter(
                      (item) =>
                        !filter.categoryId ||
                        filter.categoryId === ALL_FILTER_VALUE ||
                        item.categoryId === filter.categoryId,
                    )
                    .map((item) => {
                      const category = store.categories.find(
                        (c) => c.id === item.categoryId,
                      );
                      return {
                        value: item.id,
                        label: item.name[locale],
                        sublabel: category?.name[locale],
                      };
                    }),
                ]}
                triggerClassName="w-full sm:w-44"
              />
            </div>

            {/* 4. Operator Dropdown */}
            <div className="flex flex-col gap-1 w-full sm:w-auto">
              <Label className="text-xs font-semibold text-muted-foreground block h-4 leading-4">
                {t("operator")}
              </Label>
              <Select
                value={filter.userId}
                onValueChange={(val: string) =>
                  handleFilterPatch({ userId: val })
                }
              >
                <SelectTrigger
                  size="sm"
                  className="w-full sm:w-36 h-8 text-xs rounded-lg border-border bg-card"
                >
                  <SelectValue placeholder={t("filterByUser")} />
                </SelectTrigger>
                <SelectContent className="rounded-xl border border-border bg-card shadow-lg z-50 max-h-60">
                  <SelectItem value={ALL_FILTER_VALUE} className="text-xs">
                    {locale === "fa" ? "همه کاربران" : "All users"}
                  </SelectItem>
                  {store.users.map((u) => (
                    <SelectItem key={u.id} value={u.id} className="text-xs">
                      {localized(u, locale)}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>

            {/* 5. DatePickers (From & To) */}
            <div className="flex flex-col gap-1 w-full sm:w-auto">
              <Label className="text-xs font-semibold text-muted-foreground block h-4 leading-4">
                {t("date")}
              </Label>
              <div className="flex items-center gap-1 w-full sm:w-auto h-8">
                <DatePicker
                  size="sm"
                  placeholder={t("fromDate")}
                  value={dateRange.from}
                  onValueChange={handleFromChange}
                  clearable
                  onClear={() => onDateRangeChange({ from: "", to: undefined })}
                  className="w-full sm:w-auto"
                />
                <span className="text-xs text-muted-foreground shrink-0">
                  تا
                </span>
                <DatePicker
                  size="sm"
                  placeholder={t("toDate")}
                  value={dateRange.to}
                  onValueChange={handleToChange}
                  clearable
                  onClear={handleClearTo}
                  minDate={dateRange.from}
                  className="w-full sm:w-auto"
                />
              </div>
            </div>
          </EntityFilterBar>
        }
        footer={
          totalPages > 1 ? (
            <div className="pt-2">
              <EntityPagination
                page={safePage}
                totalPages={totalPages}
                prevLabel={locale === "fa" ? "قبلی" : "Previous"}
                nextLabel={locale === "fa" ? "بعدی" : "Next"}
                pageOf={({ page: p, total: tot }) =>
                  locale === "fa"
                    ? `صفحه ${p} از ${tot}`
                    : `Page ${p} of ${tot}`
                }
                onPageChange={setPage}
                locale={locale === "fa" ? "fa-IR" : "en-US"}
              />
            </div>
          ) : null
        }
      >
        <EntityDataTable
          colSpan={6}
          state={queryState}
          header={tableHeader}
          mobile={mobileList}
        >
          {paginatedTransactions.map((tx) => {
            const user = store.users.find((u) => u.id === tx.userId);
            return (
              <TableRow
                key={tx.id}
                className="cursor-pointer border-b border-border hover:bg-surface-sunken/60 transition-colors"
                onClick={() => onOpenTransaction(tx.id)}
              >
                <TableCell className="py-3 px-4 text-xs font-mono text-muted-foreground whitespace-nowrap">
                  {formatDate(tx.createdAt, locale)}
                </TableCell>
                <TableCell className="py-3 px-4">
                  <Badge tone={actionToneMap[tx.type]}>{t(tx.type)}</Badge>
                </TableCell>
                <TableCell className="py-3 px-4 text-xs font-medium">
                  <ActivityItemSummary transaction={tx} store={store} />
                </TableCell>
                <TableCell className="py-3 px-4 text-xs text-muted-foreground">
                  <TransactionMovementSummary transaction={tx} store={store} />
                </TableCell>
                <TableCell className="py-3 px-4 text-xs text-muted-foreground whitespace-nowrap">
                  {user ? localized(user, locale) : "—"}
                </TableCell>
                <TableCell className="py-3 px-4 text-end whitespace-nowrap">
                  {tx.flagged && <Badge tone="warning">{t("flagged")}</Badge>}
                </TableCell>
              </TableRow>
            );
          })}
        </EntityDataTable>
      </EntityBrowser>
    </div>
  );
}

function ActivityRow({
  transaction,
  store,
  onOpen,
  detailed = false,
}: {
  transaction: Transaction;
  store: Store;
  onOpen: () => void;
  detailed?: boolean;
}) {
  const { locale, t } = useI18n();
  const meta = actionMeta[transaction.type];
  const user = store.users.find((entry) => entry.id === transaction.userId);
  return (
    <button type="button" className="activity-row" onClick={onOpen}>
      <span className={`activity-row__icon action-card--${meta.tone}`}>
        <Icon name={meta.icon} />
      </span>
      <span className="activity-row__copy">
        <strong>{t(transaction.type)}</strong>
        {detailed && (
          <ActivityItemSummary transaction={transaction} store={store} />
        )}
        <small>
          {user ? localized(user, locale) : "—"} ·{" "}
          {formatDate(transaction.createdAt, locale)}
        </small>
      </span>
      {detailed && transaction.flagged && (
        <Badge tone="warning">{t("flagged")}</Badge>
      )}
      <Icon name="chevron" className="activity-row__arrow" />
    </button>
  );
}

function ActivityItemSummary({
  transaction,
  store,
}: {
  transaction: Transaction;
  store: Store;
}) {
  const { locale, t } = useI18n();
  const [firstLine] = transaction.lines;
  const item = firstLine
    ? store.items.find((entry) => entry.id === firstLine.itemId)
    : undefined;
  if (!firstLine || !item) return null;
  const extraLines = transaction.lines.length - 1;

  return (
    <small>
      {localized(item, locale)} {formatNumber(firstLine.quantity, locale)}{" "}
      {t(item.unit)}
      {extraLines > 0 && ` +${formatNumber(extraLines, locale)}`}
    </small>
  );
}

function ProfilePage({
  user,
  messages,
  onReadMessage,
  onBack,
  onLogout,
}: {
  user: User;
  messages: Message[];
  onReadMessage: (messageId: string) => void;
  onBack: () => void;
  onLogout: () => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const [openMessageId, setOpenMessageId] = useState<string | null>(null);
  const sortedMessages = [...messages].sort((a, b) =>
    b.createdAt.localeCompare(a.createdAt),
  );
  const unreadCount = messages.filter((message) => !message.read).length;

  const toggleMessage = (message: Message) => {
    setOpenMessageId(openMessageId === message.id ? null : message.id);
    if (!message.read) onReadMessage(message.id);
  };

  return (
    <div className="page">
      <PageTitle
        title={t("profile")}
        leading={
          <IconButton
            className="page-back"
            icon="back"
            label={t("back")}
            onClick={onBack}
          />
        }
      />
      <section className="profile-card">
        <span className="avatar profile-card__avatar">
          {localized(user, locale).slice(0, 1)}
        </span>
        <dl className="profile-card__facts">
          <div>
            <dt>{t("name")}</dt>
            <dd>{localized(user, locale)}</dd>
          </div>
          <div>
            <dt>{t("phone")}</dt>
            <dd dir="ltr">{localizeDigits(user.phone)}</dd>
          </div>
          <div>
            <dt>{t("role")}</dt>
            <dd>{t(user.role)}</dd>
          </div>
          <div>
            <dt>{t("status")}</dt>
            <dd>
              <Badge tone={user.active ? "success" : "neutral"}>
                {user.active ? t("active") : "—"}
              </Badge>
            </dd>
          </div>
        </dl>
      </section>
      <section className="section-block" aria-labelledby="messages-heading">
        <div className="section-heading">
          <h2 id="messages-heading">{t("messages")}</h2>
          {unreadCount > 0 && (
            <span
              className="unread-badge"
              aria-label={`${formatNumber(unreadCount, locale)} ${t("unreadMessages")}`}
            >
              {formatNumber(unreadCount, locale)}
            </span>
          )}
        </div>
        <div className="activity-list">
          {sortedMessages.length ? (
            sortedMessages.map((message) => (
              <article className="message-item" key={message.id}>
                <button
                  type="button"
                  className="activity-row"
                  aria-expanded={openMessageId === message.id}
                  onClick={() => toggleMessage(message)}
                >
                  <span className="activity-row__icon action-card--blue">
                    <Icon name="message" />
                  </span>
                  <span className="activity-row__copy">
                    <strong>{message.title[locale]}</strong>
                    <small>{formatDate(message.createdAt, locale)}</small>
                  </span>
                  {!message.read && (
                    <span
                      className="unread-dot"
                      role="img"
                      aria-label={t("newMessage")}
                    />
                  )}
                  <Icon
                    name="chevron"
                    className={
                      openMessageId === message.id
                        ? "activity-row__arrow is-open"
                        : "activity-row__arrow"
                    }
                  />
                </button>
                {openMessageId === message.id && (
                  <p className="message-item__body">{message.body[locale]}</p>
                )}
              </article>
            ))
          ) : (
            <EmptyState icon="message" title={t("noMessages")} />
          )}
        </div>
      </section>
      <Button variant="secondary" className="button--wide" onClick={onLogout}>
        {t("logout")}
      </Button>
    </div>
  );
}

function TransactionPage({
  store,
  transaction,
  onBack,
}: {
  store: Store;
  transaction: Transaction;
  onBack: () => void;
}) {
  const { locale, t } = useI18n();
  const meta = actionMeta[transaction.type];
  const user = store.users.find((entry) => entry.id === transaction.userId);

  const nameOf = (entity?: { name: Record<Locale, string> }) =>
    entity ? localized(entity, locale) : "—";

  return (
    <div className="page">
      <PageTitle
        title={t(transaction.type)}
        subtitle={formatDate(transaction.createdAt, locale)}
        leading={
          <IconButton
            className="page-back"
            icon="back"
            label={t("back")}
            onClick={onBack}
          />
        }
      />
      <section className="detail-summary">
        <span className={`activity-row__icon action-card--${meta.tone}`}>
          <Icon name={meta.icon} />
        </span>
        <dl className="detail-summary__facts">
          <div>
            <dt>{t("performedBy")}</dt>
            <dd>{nameOf(user)}</dd>
          </div>
          <div>
            <dt>{t("itemCount")}</dt>
            <dd>{formatNumber(transaction.lines.length, locale)}</dd>
          </div>
        </dl>
        {transaction.flagged && <Badge tone="warning">{t("flagged")}</Badge>}
      </section>
      <div className="transaction-lines">
        {transaction.lines.map((line, index) => {
          const item = store.items.find((entry) => entry.id === line.itemId);
          const reason = store.reasons.find(
            (entry) => entry.id === line.reasonId,
          );
          return (
            <article className="transaction-line" key={index}>
              <div className="transaction-line__head">
                {item && <ItemAvatar item={item} />}
                <strong>{nameOf(item)}</strong>
                <span className="transaction-line__quantity">
                  <strong>{formatNumber(line.quantity, locale)}</strong>
                  <small>{item && t(item.unit)}</small>
                </span>
              </div>
              <dl className="transaction-line__details">
                {line.from && (
                  <div>
                    <dt>{t("source")}</dt>
                    <dd>
                      {nameOf(
                        store.locations.find((entry) => entry.id === line.from),
                      )}
                    </dd>
                  </div>
                )}
                {line.to && (
                  <div>
                    <dt>{t("destination")}</dt>
                    <dd>
                      {nameOf(
                        store.locations.find((entry) => entry.id === line.to),
                      )}
                    </dd>
                  </div>
                )}
                {reason && (
                  <div>
                    <dt>{t("reason")}</dt>
                    <dd>{nameOf(reason)}</dd>
                  </div>
                )}
                {line.description && (
                  <div>
                    <dt>{t("notes")}</dt>
                    <dd>{line.description}</dd>
                  </div>
                )}
              </dl>
            </article>
          );
        })}
      </div>
    </div>
  );
}

function SettingsPage() {
  const { locale, setLocale, t } = useI18n();

  return (
    <div className="page">
      <PageTitle title={t("settings")} />
      <section className="settings-group" aria-labelledby="language-heading">
        <h2 id="language-heading" className="settings-group__title">
          {t("language")}
        </h2>
        <div className="segmented-control">
          <button
            type="button"
            className={locale === "fa" ? "is-active" : ""}
            onClick={() => setLocale("fa")}
          >
            فارسی
          </button>
          <button
            type="button"
            className={locale === "en" ? "is-active" : ""}
            onClick={() => setLocale("en")}
          >
            English
          </button>
        </div>
      </section>
    </div>
  );
}

function CatalogPage({
  store,
  update,
}: {
  store: Store;
  update: (updater: (store: Store) => Store) => void;
}) {
  const { locale, t } = useI18n();
  const [catalog, setCatalog] = useState<CatalogKind>("items");
  const [catalogQuery, setCatalogQuery] = useState("");
  const [statusFilter, setStatusFilter] = useState<
    "all" | "active" | "inactive"
  >("active");
  const [selectedEntityId, setSelectedEntityId] = useState<string | null>(null);
  const [addingEntry, setAddingEntry] = useState(false);
  const [editingEntry, setEditingEntry] = useState<{
    kind: CatalogKind;
    value: Item | NamedEntity;
  } | null>(null);

  const normalizedCatalogQuery = catalogQuery.trim().toLowerCase();
  const matchesCatalogQuery = (entity: { name: Record<Locale, string> }) =>
    localized(entity, locale).toLowerCase().includes(normalizedCatalogQuery);

  const matchesStatus = (entity: { active?: boolean }) => {
    if (statusFilter === "all") return true;
    const isActive = entity.active !== false;
    return statusFilter === "active" ? isActive : !isActive;
  };

  const visibleItems = store.items.filter(
    (item) => matchesCatalogQuery(item) && matchesStatus(item),
  );
  const catalogEntries: NamedEntity[] =
    catalog === "items" ? [] : store[catalog];
  const visibleEntries = catalogEntries.filter(
    (entry) => matchesCatalogQuery(entry) && matchesStatus(entry),
  );
  const hasCatalogResults =
    catalog === "items" ? visibleItems.length > 0 : visibleEntries.length > 0;

  const editDialog = editingEntry && (
    <CatalogEntryDialog
      kind={editingEntry.kind}
      store={store}
      initialValue={editingEntry.value}
      onClose={() => setEditingEntry(null)}
      onSave={(entry) => {
        if (entry.kind === "items") {
          update((current) => updateItem(current, entry.value));
        } else if (entry.kind === "categories") {
          update((current) => updateCategory(current, entry.value));
        } else if (entry.kind === "locations") {
          update((current) => updateLocation(current, entry.value));
        } else if (entry.kind === "reasons") {
          update((current) => updateReason(current, entry.value));
        }
        setEditingEntry(null);
      }}
    />
  );

  const selectedEntity = selectedEntityId
    ? catalog === "items"
      ? store.items.find((i) => i.id === selectedEntityId)
      : (store[catalog] as NamedEntity[]).find((e) => e.id === selectedEntityId)
    : null;

  if (selectedEntityId && selectedEntity) {
    return (
      <>
        <CatalogDetailPanel
          kind={catalog}
          id={selectedEntityId}
          store={store}
          update={update}
          onBack={() => setSelectedEntityId(null)}
          onEdit={() => {
            setEditingEntry({ kind: catalog, value: selectedEntity });
          }}
        />
        {editDialog}
      </>
    );
  }

  return (
    <div className="page">
      <PageTitle title={t("catalog")} />
      <div className="filter-row">
        {(["items", "locations", "categories", "reasons"] as const).map(
          (entry) => (
            <button
              type="button"
              key={entry}
              className={
                catalog === entry ? "filter-pill is-active" : "filter-pill"
              }
              onClick={() => {
                setCatalog(entry);
                setCatalogQuery("");
                setSelectedEntityId(null);
              }}
            >
              {t(entry)}
            </button>
          ),
        )}
      </div>
      <div className="filter-row filter-row--secondary">
        {(["active", "inactive", "all"] as const).map((filter) => (
          <button
            type="button"
            key={filter}
            className={
              statusFilter === filter ? "filter-pill is-active" : "filter-pill"
            }
            onClick={() => setStatusFilter(filter)}
          >
            {t(
              filter === "all"
                ? "allStatuses"
                : filter === "active"
                  ? "activeOnly"
                  : "inactiveOnly",
            )}
          </button>
        ))}
      </div>
      <div className="toolbar catalog-toolbar">
        <SearchField
          value={catalogQuery}
          onChange={(event) => setCatalogQuery(event.target.value)}
          placeholder={t(catalogSearchKeys[catalog])}
        />
        <IconButton
          className="toolbar-add"
          icon="plus"
          label={t(catalogTitleKeys[catalog])}
          onClick={() => setAddingEntry(true)}
        />
      </div>
      <div className="management-list">
        {!hasCatalogResults && <EmptyState icon="box" title={t("noResults")} />}
        {catalog === "items" &&
          visibleItems.map((item) => (
            <button
              type="button"
              key={item.id}
              className="management-row management-row--action"
              onClick={() => setSelectedEntityId(item.id)}
            >
              <ItemAvatar item={item} />
              <span>
                <strong>{localized(item, locale)}</strong>
                <small>
                  {t(item.unit)} · {t(item.condition)}
                </small>
              </span>
              <Badge tone={item.active !== false ? "success" : "neutral"}>
                {item.active !== false ? t("active") : t("inactive")}
              </Badge>
              <Icon name="chevron" />
            </button>
          ))}
        {catalog !== "items" &&
          visibleEntries.map((entry) => (
            <button
              type="button"
              key={entry.id}
              className="management-row management-row--action"
              onClick={() => setSelectedEntityId(entry.id)}
            >
              <span className="list-dot" />
              <span>
                <strong>{localized(entry, locale)}</strong>
                {entry.type && <small>{t(entry.type)}</small>}
              </span>
              <Badge tone={entry.active !== false ? "success" : "neutral"}>
                {entry.active !== false ? t("active") : t("inactive")}
              </Badge>
              <Icon name="chevron" />
            </button>
          ))}
      </div>
      {addingEntry && (
        <CatalogEntryDialog
          kind={catalog}
          store={store}
          onClose={() => setAddingEntry(false)}
          onSave={(entry) => {
            update((current) => addCatalogEntry(current, entry));
            setAddingEntry(false);
          }}
        />
      )}
      {editDialog}
    </div>
  );
}

function TeamPage({
  store,
  update,
  user,
  onOpenTransaction,
}: {
  store: Store;
  update: (updater: (store: Store) => Store) => void;
  user: User;
  onOpenTransaction: (id: string) => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const [selectedUserId, setSelectedUserId] = useState<string | null>(null);
  const selectedUser = store.users.find((entry) => entry.id === selectedUserId);

  return (
    <div className="page">
      <PageTitle title={t("team")} />
      {selectedUser ? (
        <UserDetailPanel
          key={selectedUser.id}
          store={store}
          target={selectedUser}
          currentUser={user}
          update={update}
          onBack={() => setSelectedUserId(null)}
          onOpenTransaction={onOpenTransaction}
        />
      ) : (
        <div className="management-list">
          {store.users.map((entry) => (
            <button
              type="button"
              key={entry.id}
              className="management-row management-row--action"
              onClick={() => setSelectedUserId(entry.id)}
            >
              <span className="avatar">
                {localized(entry, locale).slice(0, 1)}
              </span>
              <span>
                <strong>{localized(entry, locale)}</strong>
                <small dir="ltr">{localizeDigits(entry.phone)}</small>
              </span>
              <Badge tone={entry.active ? "success" : "neutral"}>
                {entry.active ? t("active") : "—"}
              </Badge>
              <Icon name="chevron" />
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

function UserDetailPanel({
  store,
  target,
  currentUser,
  update,
  onBack,
  onOpenTransaction,
}: {
  store: Store;
  target: User;
  currentUser: User;
  update: (updater: (store: Store) => Store) => void;
  onBack: () => void;
  onOpenTransaction: (id: string) => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const [role, setRole] = useState<User["role"]>(target.role);
  const [phone, setPhone] = useState(target.phone);
  const [error, setError] = useState("");

  const isSelf = target.id === currentUser.id;
  const isLastActiveAdmin =
    target.role === "admin" &&
    target.active &&
    store.users.filter((entry) => entry.role === "admin" && entry.active)
      .length <= 1;
  const locked = isSelf || isLastActiveAdmin;
  const lockNote = isSelf
    ? t("ownAccountLocked")
    : isLastActiveAdmin
      ? t("lastAdminLocked")
      : null;
  const phoneChanged = phone !== target.phone;
  const roleChanged = role !== target.role;
  const recentTransactions = store.transactions
    .filter((transaction) => transaction.userId === target.id)
    .slice(0, 5);

  const save = () => {
    if (!/^09\d{9}$/.test(phone)) {
      setError(t("invalidPhone"));
      return;
    }
    if (
      store.users.some(
        (entry) => entry.id !== target.id && entry.phone === phone,
      )
    ) {
      setError(t("phoneTaken"));
      return;
    }
    update((current) => updateUser(current, target.id, { role, phone }));
  };

  return (
    <div className="user-detail">
      <div className="user-detail__header">
        <IconButton
          icon="back"
          label={t("back")}
          onClick={onBack}
          className="page-back"
        />
        <span>
          <strong>{localized(target, locale)}</strong>
          <small>
            {t(target.role)} · {localizeDigits(target.phone)}
          </small>
        </span>
      </div>
      <section className="user-detail-card">
        <div className="flex flex-col gap-1 w-full min-w-0">
          <Label className="text-xs font-semibold text-foreground">
            {t("role")}
          </Label>
          <Select
            value={role}
            onValueChange={(val: string) => setRole(val as User["role"])}
            disabled={locked}
          >
            <SelectTrigger className="w-full h-10 text-sm rounded-lg border-border bg-card text-foreground">
              <SelectValue />
            </SelectTrigger>
            <SelectContent className="rounded-xl border border-border bg-card shadow-lg z-50">
              <SelectItem value="staff" className="text-sm">
                {t("staff")}
              </SelectItem>
              <SelectItem value="admin" className="text-sm">
                {t("admin")}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>
        <PhoneField
          label={t("phone")}
          value={phone}
          error={error}
          onChange={(val) => {
            setPhone(val);
            setError("");
          }}
        />
        {lockNote && <p className="settings-note">{lockNote}</p>}
        <Button
          className="button--wide"
          disabled={!phoneChanged && !roleChanged}
          onClick={save}
        >
          {t("save")}
        </Button>
        <Button
          variant="secondary"
          className="button--wide"
          disabled={locked}
          onClick={() =>
            update((current) =>
              updateUser(current, target.id, { active: !target.active }),
            )
          }
        >
          {target.active ? t("deactivate") : t("activate")}
        </Button>
      </section>
      <section className="section-block" aria-labelledby="recent-changes">
        <div className="section-heading">
          <h2 id="recent-changes">{t("recentChanges")}</h2>
        </div>
        <div className="activity-list">
          {recentTransactions.length ? (
            recentTransactions.map((transaction) => (
              <ActivityRow
                key={transaction.id}
                transaction={transaction}
                store={store}
                onOpen={() => onOpenTransaction(transaction.id)}
              />
            ))
          ) : (
            <EmptyState icon="history" title={t("noUserChanges")} />
          )}
        </div>
      </section>
    </div>
  );
}

function createDraftLine(): DraftLine {
  return { quantity: "", destination: "", reason: "", description: "" };
}

type DraftLine = {
  quantity: string;
  destination: string;
  reason: string;
  description: string;
};

function MovementWizard({
  type,
  store,
  user,
  onSubmit,
  onClose,
}: {
  type: Exclude<ActionType, "adjust">;
  store: Store;
  user: User;
  onSubmit: (transaction: Transaction) => void;
  onClose: () => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const dialog = useDialog();
  const needsSource = type !== "receive";
  const needsReason = type === "waste" || type === "consume";
  type StepKey = "source" | "items" | "details" | "review";
  const steps: StepKey[] = needsSource
    ? ["source", "items", "details", "review"]
    : ["items", "details", "review"];
  const stepTitles: Record<StepKey, string> = {
    source: t("source"),
    items: t("items"),
    details: t(needsReason ? "setUsage" : "setDetails"),
    review: t("review"),
  };
  const [step, setStep] = useState(0);
  const [source, setSource] = useState("");
  const [selected, setSelected] = useState<string[]>([]);
  const [drafts, setDrafts] = useState<Record<string, DraftLine[]>>({});
  const [query, setQuery] = useState("");
  const [complete, setComplete] = useState(false);

  const current = steps[step];
  const availableItems = store.items.filter((item) => {
    const matches = localized(item, locale)
      .toLowerCase()
      .includes(query.toLowerCase());
    return (
      matches && (!needsSource || itemBalance(store, item.id, source) !== 0)
    );
  });

  const toggleItem = (itemId: string) => {
    if (selected.includes(itemId)) {
      setSelected(selected.filter((id) => id !== itemId));
      setDrafts((currentDrafts) => {
        const next = { ...currentDrafts };
        delete next[itemId];
        return next;
      });
      return;
    }
    setSelected([...selected, itemId]);
    setDrafts((currentDrafts) => ({
      ...currentDrafts,
      [itemId]: [createDraftLine()],
    }));
  };

  const updateLine = (
    itemId: string,
    index: number,
    patch: Partial<DraftLine>,
  ) => {
    setDrafts((currentDrafts) => ({
      ...currentDrafts,
      [itemId]: (currentDrafts[itemId] ?? []).map((line, lineIndex) =>
        lineIndex === index ? { ...line, ...patch } : line,
      ),
    }));
  };

  const addAllocation = (itemId: string) => {
    setDrafts((currentDrafts) => ({
      ...currentDrafts,
      [itemId]: [...(currentDrafts[itemId] ?? []), createDraftLine()],
    }));
  };

  const removeAllocation = (itemId: string, index: number) => {
    setDrafts((currentDrafts) => ({
      ...currentDrafts,
      [itemId]: (currentDrafts[itemId] ?? []).filter(
        (_, lineIndex) => lineIndex !== index,
      ),
    }));
  };

  const detailsValid = selected.every((itemId) =>
    drafts[itemId]?.every((line) => {
      if (!(Number(line.quantity) > 0)) return false;
      if (type === "receive" || type === "transfer")
        return Boolean(line.destination) && line.destination !== source;
      if (needsReason) {
        const reason = store.reasons.find((entry) => entry.id === line.reason);
        return (
          Boolean(line.reason) &&
          (!reason?.isOther || Boolean(line.description.trim()))
        );
      }
      return true;
    }),
  );

  const canContinue =
    (current === "items" && selected.length > 0) ||
    (current === "details" && detailsValid);

  // Going back discards what was entered on the step being left, so the
  // next visit starts clean instead of mixing old choices with new ones.
  const goBack = () => {
    if (current === "items") {
      setSource("");
      setSelected([]);
      setDrafts({});
      setQuery("");
    } else if (current === "details") {
      setDrafts(
        Object.fromEntries(
          selected.map((itemId) => [itemId, [createDraftLine()]]),
        ),
      );
    }
    setStep(step - 1);
  };

  const attemptClose = async () => {
    if (step === 0 && !selected.length && !source) return onClose();
    const accepted = await dialog.confirm({
      title: t("exitTitle"),
      body: t("exitBody"),
      confirmLabel: t("exit"),
      tone: "danger",
    });
    if (accepted) onClose();
  };

  const submit = async () => {
    const lines: MovementLine[] = selected.flatMap((itemId) =>
      (drafts[itemId] ?? []).map((line) => ({
        itemId,
        quantity: Number(line.quantity),
        from: needsSource ? source : undefined,
        to:
          type === "receive" || type === "transfer"
            ? line.destination
            : undefined,
        reasonId: needsReason ? line.reason : undefined,
        description: line.description || undefined,
      })),
    );
    const insufficient =
      needsSource &&
      selected.some((itemId) => {
        const requested = lines
          .filter((line) => line.itemId === itemId)
          .reduce((sum, line) => sum + line.quantity, 0);
        return requested > itemBalance(store, itemId, source);
      });
    if (insufficient) {
      const proceed = await dialog.confirm({
        title: t("insufficientTitle"),
        body: t("insufficientBody"),
        confirmLabel: t("continueAnyway"),
        tone: "warning",
      });
      if (!proceed) return;
    }
    onSubmit({
      id: crypto.randomUUID(),
      type,
      userId: user.id,
      createdAt: new Date().toISOString(),
      lines,
      flagged: insufficient,
    });
    setComplete(true);
  };

  if (complete) {
    return (
      <SuccessPage
        title={t(`${type}Success` as "receiveSuccess")}
        icon={actionMeta[type].icon}
        onClose={onClose}
      />
    );
  }

  return (
    <WizardShell
      title={t(type)}
      step={step}
      total={steps.length}
      stepLabels={steps.map((key) => stepTitles[key])}
      onBack={step ? goBack : attemptClose}
      onClose={attemptClose}
    >
      {current === "source" && (
        <WizardSection
          title={t("chooseSource")}
          subtitle={
            type === "transfer"
              ? t("transferHint")
              : type === "waste"
                ? t("wasteHint")
                : t("consumeHint")
          }
        >
          <LocationSelector
            store={store}
            value={source}
            onChange={(locationId) => {
              setSource(locationId);
              setStep((currentStep) => currentStep + 1);
            }}
          />
        </WizardSection>
      )}
      {current === "items" && (
        <WizardSection
          title={t("chooseItems")}
          subtitle={
            source
              ? localized(
                  store.locations.find((entry) => entry.id === source)!,
                  locale,
                )
              : t(`${type}Hint` as "receiveHint")
          }
        >
          <SearchField
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder={t("searchItems")}
            autoFocus
          />
          <div className="entity-list selection-list">
            {availableItems.map((item) => (
              <ItemSelectCard
                key={item.id}
                item={item}
                store={store}
                source={source}
                selected={selected.includes(item.id)}
                onClick={() => toggleItem(item.id)}
              />
            ))}
            {!availableItems.length && <EmptyState title={t("noResults")} />}
          </div>
        </WizardSection>
      )}
      {current === "details" && (
        <WizardSection
          title={needsReason ? t("setUsage") : t("setDetails")}
          subtitle={`${formatNumber(selected.length, locale)} ${t("selected")}`}
        >
          <div className="draft-list">
            {selected.map((itemId) => {
              const item = store.items.find((entry) => entry.id === itemId)!;
              return (
                <div className="draft-group" key={itemId}>
                  <article className="draft-card">
                    <div className="draft-card__header">
                      <strong className="draft-card__title">
                        {localized(item, locale)}
                      </strong>
                      {source && (
                        <span className="draft-card__balance">
                          <small>{t("balance")}</small>
                          <strong>
                            {formatNumber(
                              itemBalance(store, item.id, source),
                              locale,
                            )}{" "}
                            {t(item.unit)}
                          </strong>
                        </span>
                      )}
                      <ItemAvatar item={item} />
                    </div>
                  </article>
                  <section className="split-card">
                    {(drafts[itemId] ?? []).map((line, index) => {
                      const selectedReason = store.reasons.find(
                        (reason) => reason.id === line.reason,
                      );
                      return (
                        <div className="allocation-row" key={index}>
                          <div className="flex flex-col gap-1 w-full min-w-0">
                            <Label className="text-xs font-semibold text-foreground">
                              {t("quantity")}
                            </Label>
                            <DecimalInput
                              value={line.quantity}
                              onValueChange={(val: string) =>
                                updateLine(itemId, index, { quantity: val })
                              }
                              unitLabel={item ? t(item.unit) : undefined}
                              locale={locale === "fa" ? "fa-IR" : "en-US"}
                              placeholder={localizeDigits("0")}
                              className="h-10 text-sm rounded-lg border-border bg-card text-foreground"
                            />
                          </div>
                          {(type === "receive" || type === "transfer") && (
                            <div className="flex flex-col gap-1 w-full min-w-0">
                              <Label className="text-xs font-semibold text-foreground">
                                {t("destination")}
                              </Label>
                              <Select
                                value={line.destination || undefined}
                                onValueChange={(val: string) =>
                                  updateLine(itemId, index, {
                                    destination: val,
                                  })
                                }
                              >
                                <SelectTrigger className="w-full h-10 text-sm rounded-lg border-border bg-card text-foreground">
                                  <SelectValue placeholder={t("destination")} />
                                </SelectTrigger>
                                <SelectContent className="rounded-xl border border-border bg-card shadow-lg z-50 max-h-60">
                                  {store.locations
                                    .filter((entry) => entry.id !== source)
                                    .map((location) => (
                                      <SelectItem
                                        key={location.id}
                                        value={location.id}
                                        className="text-sm"
                                      >
                                        {localized(location, locale)}
                                      </SelectItem>
                                    ))}
                                </SelectContent>
                              </Select>
                            </div>
                          )}
                          {needsReason && (
                            <div className="flex flex-col gap-1 w-full min-w-0">
                              <Label className="text-xs font-semibold text-foreground">
                                {t("reason")}
                              </Label>
                              <Select
                                value={line.reason || undefined}
                                onValueChange={(val: string) =>
                                  updateLine(itemId, index, { reason: val })
                                }
                              >
                                <SelectTrigger className="w-full h-10 text-sm rounded-lg border-border bg-card text-foreground">
                                  <SelectValue
                                    placeholder={t("chooseReason")}
                                  />
                                </SelectTrigger>
                                <SelectContent className="rounded-xl border border-border bg-card shadow-lg z-50 max-h-60">
                                  {store.reasons
                                    .filter((reason) => reason.type === type)
                                    .map((reason) => (
                                      <SelectItem
                                        key={reason.id}
                                        value={reason.id}
                                        className="text-sm"
                                      >
                                        {localized(reason, locale)}
                                      </SelectItem>
                                    ))}
                                </SelectContent>
                              </Select>
                            </div>
                          )}
                          {selectedReason?.isOther && (
                            <TextField
                              label={t("otherDescription")}
                              value={line.description}
                              onChange={(event) =>
                                updateLine(itemId, index, {
                                  description: event.target.value,
                                })
                              }
                            />
                          )}
                          {(drafts[itemId]?.length ?? 0) > 1 && (
                            <IconButton
                              icon="close"
                              label={t("remove")}
                              onClick={() => removeAllocation(itemId, index)}
                            />
                          )}
                        </div>
                      );
                    })}
                    <button
                      type="button"
                      className="text-action"
                      onClick={() => addAllocation(itemId)}
                    >
                      <Icon name="plus" />
                      {type === "receive" || type === "transfer"
                        ? t("addAllocation")
                        : t("addReasonLine")}
                    </button>
                  </section>
                </div>
              );
            })}
          </div>
        </WizardSection>
      )}
      {current === "review" && (
        <WizardSection title={t("review")} subtitle={t("reviewHint")}>
          {source && (
            <ReviewContext
              icon="location"
              label={t("source")}
              value={localized(
                store.locations.find((entry) => entry.id === source)!,
                locale,
              )}
            />
          )}
          <div className="review-list">
            {selected.map((itemId) => {
              const item = store.items.find((entry) => entry.id === itemId)!;
              return (
                <article className="review-card" key={itemId}>
                  <div>
                    <ItemAvatar item={item} />
                    <strong>{localized(item, locale)}</strong>
                  </div>
                  {(drafts[itemId] ?? []).map((line, index) => (
                    <div className="review-line" key={index}>
                      <strong>
                        {formatNumber(Number(line.quantity), locale)}{" "}
                        {t(item.unit)}
                      </strong>
                      <span>
                        {type === "receive" || type === "transfer"
                          ? localized(
                              store.locations.find(
                                (entry) => entry.id === line.destination,
                              )!,
                              locale,
                            )
                          : localized(
                              store.reasons.find(
                                (entry) => entry.id === line.reason,
                              )!,
                              locale,
                            )}
                      </span>
                    </div>
                  ))}
                </article>
              );
            })}
          </div>
        </WizardSection>
      )}
      {current !== "source" && (
        <WizardFooter>
          <Button
            className="button--wide"
            disabled={current !== "review" && !canContinue}
            onClick={() =>
              current === "review" ? submit() : setStep(step + 1)
            }
          >
            {current === "review" ? t("submit") : t("continue")}
          </Button>
        </WizardFooter>
      )}
    </WizardShell>
  );
}

function AdjustWizard({
  store,
  user,
  onSubmit,
  onClose,
}: {
  store: Store;
  user: User;
  onSubmit: (
    userId: string,
    itemId: string,
    locationId: string,
    actual: number,
    reason?: string,
  ) => void;
  onClose: () => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const [step, setStep] = useState(0);
  const [location, setLocation] = useState("");
  const [item, setItem] = useState("");
  const [actual, setActual] = useState("");
  const [complete, setComplete] = useState(false);
  const expected = item && location ? itemBalance(store, item, location) : 0;
  const difference = Number(actual) - expected;

  if (complete)
    return (
      <SuccessPage title={t("adjustSuccess")} icon="adjust" onClose={onClose} />
    );

  return (
    <WizardShell
      title={t("adjust")}
      step={step}
      total={3}
      onBack={step ? () => setStep(step - 1) : onClose}
      onClose={onClose}
    >
      {step === 0 && (
        <WizardSection title={t("chooseLocation")}>
          <LocationSelector
            store={store}
            value={location}
            onChange={(locationId) => {
              setLocation(locationId);
              setStep(1);
            }}
          />
        </WizardSection>
      )}
      {step === 1 && (
        <WizardSection
          title={t("chooseItem")}
          subtitle={localized(
            store.locations.find((entry) => entry.id === location)!,
            locale,
          )}
        >
          <div className="entity-list selection-list">
            {store.items.map((entry) => (
              <ItemSelectCard
                key={entry.id}
                item={entry}
                store={store}
                source={location}
                selected={item === entry.id}
                onClick={() => {
                  setItem(entry.id);
                  setStep(2);
                }}
              />
            ))}
          </div>
        </WizardSection>
      )}
      {step === 2 && (
        <WizardSection title={t("actualCount")}>
          <div className="count-panel">
            <div>
              <span>{t("expected")}</span>
              <strong>
                {formatNumber(expected, locale)}{" "}
                {item &&
                  t(store.items.find((entry) => entry.id === item)!.unit)}
              </strong>
            </div>
            <DecimalInput
              value={actual}
              onValueChange={setActual}
              unitLabel={
                item
                  ? t(store.items.find((entry) => entry.id === item)!.unit)
                  : undefined
              }
              locale={locale === "fa" ? "fa-IR" : "en-US"}
              placeholder={localizeDigits("0")}
              className="h-10 text-sm rounded-lg border-border bg-card text-foreground"
              autoFocus
            />
            <div className="difference-row">
              <span>{t("difference")}</span>
              <strong>
                {difference > 0 ? "+" : ""}
                {formatNumber(difference || 0, locale)}
              </strong>
            </div>
          </div>
        </WizardSection>
      )}
      {step === 2 && (
        <WizardFooter>
          <Button
            className="button--wide"
            disabled={actual === ""}
            onClick={() => {
              onSubmit(user.id, item, location, Number(actual));
              setComplete(true);
            }}
          >
            {t("submit")}
          </Button>
        </WizardFooter>
      )}
    </WizardShell>
  );
}

function WizardShell({
  title,
  step,
  total,
  stepLabels,
  onBack,
  onClose,
  children,
}: {
  title: string;
  step: number;
  total: number;
  stepLabels?: string[];
  onBack: () => void;
  onClose: () => void;
  children: ReactNode;
}) {
  const { t } = useI18n();
  return (
    <div className="wizard-shell">
      <header className="wizard-header">
        <IconButton
          icon="back"
          label={t("back")}
          onClick={onBack}
          className="page-back"
        />
        <strong>{title}</strong>
        <IconButton icon="close" label={t("close")} onClick={onClose} />
      </header>
      {stepLabels ? (
        <StepProgress labels={stepLabels} step={step} />
      ) : (
        <div className="progress-track">
          <span style={{ width: `${((step + 1) / total) * 100}%` }} />
        </div>
      )}
      <main className="wizard-content">{children}</main>
    </div>
  );
}

function StepProgress({ labels, step }: { labels: string[]; step: number }) {
  return (
    <ol className="step-progress">
      {labels.map((label, index) => (
        <li
          key={label}
          className={
            index < step ? "is-done" : index === step ? "is-current" : undefined
          }
          aria-current={index === step ? "step" : undefined}
        >
          <span className="step-progress__bar" />
          <span className="step-progress__label">{label}</span>
        </li>
      ))}
    </ol>
  );
}

function WizardSection({
  title,
  subtitle,
  children,
}: {
  title: string;
  subtitle?: string;
  children: ReactNode;
}) {
  return (
    <section className="wizard-section">
      <header>
        <h1>{title}</h1>
        {subtitle && <p>{subtitle}</p>}
      </header>
      {children}
    </section>
  );
}

function WizardFooter({ children }: { children: ReactNode }) {
  return (
    <footer className="wizard-footer">
      <div>{children}</div>
    </footer>
  );
}

function LocationSelector({
  store,
  value,
  onChange,
}: {
  store: Store;
  value: string;
  onChange: (id: string) => void;
}) {
  const { locale, t } = useI18n();
  const [query, setQuery] = useState("");
  const locations = store.locations.filter((entry) =>
    localized(entry, locale).toLowerCase().includes(query.toLowerCase()),
  );
  return (
    <>
      <SearchField
        value={query}
        onChange={(event) => setQuery(event.target.value)}
        placeholder={t("searchLocations")}
        autoFocus
      />
      <div className="location-grid">
        {locations.map((location) => (
          <button
            type="button"
            key={location.id}
            className={
              value === location.id
                ? "location-card is-selected"
                : "location-card"
            }
            onClick={() => onChange(location.id)}
          >
            <span>
              <Icon name="location" />
            </span>
            <strong>{localized(location, locale)}</strong>
            {value === location.id && <Icon name="check" />}
          </button>
        ))}
      </div>
    </>
  );
}

function ItemSelectCard({
  item,
  store,
  source,
  selected,
  onClick,
}: {
  item: Item;
  store: Store;
  source?: string;
  selected: boolean;
  onClick: () => void;
}) {
  const { locale, t } = useI18n();
  const category = store.categories.find(
    (entry) => entry.id === item.categoryId,
  )!;
  return (
    <button
      type="button"
      className={
        selected
          ? "entity-card selectable is-selected"
          : "entity-card selectable"
      }
      onClick={onClick}
    >
      <ItemAvatar item={item} />
      <span className="entity-card__copy">
        <strong>{localized(item, locale)}</strong>
        <small>{localized(category, locale)}</small>
      </span>
      {source && (
        <span className="balance-value">
          <strong>
            {formatNumber(itemBalance(store, item.id, source), locale)}
          </strong>
          <small>{t(item.unit)}</small>
        </span>
      )}
      <span className="selection-check">
        <Icon name="check" />
      </span>
    </button>
  );
}

function ItemAvatar({ item }: { item: Item }) {
  return (
    <span className={`item-avatar item-avatar--${item.color}`}>
      {item.glyph}
    </span>
  );
}

function ReviewContext({
  icon,
  label,
  value,
}: {
  icon: IconName;
  label: string;
  value: string;
}) {
  return (
    <div className="review-context">
      <Icon name={icon} />
      <span>
        <small>{label}</small>
        <strong>{value}</strong>
      </span>
    </div>
  );
}

function SuccessPage({
  title,
  icon,
  onClose,
}: {
  title: string;
  icon: IconName;
  onClose: () => void;
}) {
  const { t } = useI18n();
  return (
    <main className="success-page">
      <div className="success-mark">
        <Icon name={icon} />
        <span>
          <Icon name="check" />
        </span>
      </div>
      <h1>{title}</h1>
      <p>{t("done")}</p>
      <Button onClick={onClose}>{t("returnHome")}</Button>
    </main>
  );
}
