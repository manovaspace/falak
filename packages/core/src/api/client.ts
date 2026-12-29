import type { Movement } from "../domain/types";

export type SupplierUnitConversion = {
  id: string;
  org_id: string;
  supplier_party_id: string;
  item_id: string;
  supplier_unit: string;
  stock_unit: string;
  factor: string;
  created_at: string;
  updated_at: string;
};

export type UpsertUnitConversionInput = {
  supplier_party_id: string;
  item_id: string;
  supplier_unit: string;
  stock_unit: string;
  factor: string;
};

export type DiscrepancyTolerance = {
  id?: string;
  target_type?: "item" | "category";
  target_id?: string;
  percent?: string | null;
  absolute_amount?: string | null;
  unit?: string | null;
  created_at?: string;
  updated_at?: string;
};

export type UpsertToleranceInput = {
  target_type: "item" | "category";
  target_id: string;
  percent?: string | null;
  absolute_amount?: string | null;
  unit?: string | null;
};

export type ImportBankStatementInput = {
  idempotency_key?: string;
  account_id: string;
  period_start: string;
  period_end: string;
  content: string;
  amount_unit: "toman" | "rial";
  site_id?: string | null;
};

import type {
  AccessRequest,
  AccessRequestInput,
  AccessRequestPage,
  AccessRequestResolveInput,
  AccessReviewMemberResponse,
  AccessReviewPermissionResponse,
  Account,
  AccountCreate,
  AccountDetail,
  AccountPatch,
  AddChequeAttachmentData,
  AddPaymentAttachmentData,
  DashboardSummary as ApiDashboardSummary,
  Asset,
  AssetClass,
  AssetClassInput,
  AssetClassPatch,
  AssetCount,
  AssetCountCloseView,
  AssetCountLineInput,
  AssetCountView,
  AssetCreateInput,
  AssetDraft,
  AssetEvent,
  AssetLink,
  AssetMoveInput,
  AssetPage,
  AssetPatch,
  AssetReminder,
  AssetRevision,
  AssetStatusInput,
  Attachment,
  AttachmentMultipartInput,
  AttachmentUpdateInput,
  Branding,
  CapabilityManifest,
  CashReport,
  Category,
  CategoryInput,
  ChangePasswordData,
  Cheque,
  ChequeAttachment,
  ChequeBook,
  ChequeBookCloseInput,
  ChequeBookCreate,
  ChequeBookPage,
  ChequeCalendar,
  ChequeCreate,
  ChequeDraftUpdateInput,
  ChequeEventList,
  ChequeFollowUpInput,
  ChequePage,
  ChequeReminders,
  ChequeReverseBounceInput,
  ChequeTransitionInput,
  CloseDayCloseInput,
  CompleteAssetDraftInput,
  CompleteAttachmentUploadInput,
  CompleteGoogleLinkData,
  CreateDayCloseInput,
  CreateExpenseData,
  CreatePartyInput,
  CreditAllocation,
  CreditAllocationCreateRequest,
  CurrentAccountDetail,
  CurrentAccountList,
  DayClose,
  DayClosePage,
  DayCloseRevision,
  DayCloseSummary,
  Discrepancy,
  DiscrepancyDismissInput,
  DiscrepancyHistoryList,
  DiscrepancyMemberList,
  DiscrepancyPage,
  DiscrepancyReassignInput,
  DiscrepancyResolveInput,
  DiscrepancySummary,
  DiscrepancyUpdateInput,
  EngagementRate,
  Entry,
  EntryCreate,
  EntryCreateMultipartInput,
  EntryLineInput,
  EntryPage,
  EntryUpdate,
  EntryVoidRequest,
  Expense,
  ExpenseCategory,
  ExpenseCategoryInput,
  ExpenseCategoryPatch,
  ExpenseDraft,
  ExpenseDraftInput,
  ExpenseDraftMultipartInput,
  ExpenseDraftPage,
  ExpenseDraftPostInput,
  ExpensePage,
  ExpensePayment,
  ExpenseRevision,
  ExpenseRevisionPage,
  ExpenseUpdateInput,
  FinancePayment,
  FinancePaymentCreate,
  FinancePaymentPage,
  FiscalPeriodCloseResult,
  FiscalPeriodReopenResult,
  GetCashReportData,
  GetChequeCalendarData,
  GetChequeRemindersData,
  GetCurrentAccountData,
  GetDiscrepanciesSummaryData,
  GetMovementSummaryData,
  GetProfitAndLossReportData,
  GetTotalsReportData,
  GoogleAuthorization,
  GoogleLinked,
  Guarantee,
  GuaranteeCreate,
  GuaranteePage,
  GuaranteeTransitionInput,
  HandoverOffboardingRequest,
  IamAssignment,
  IamAssignmentInput,
  IamAuditPage,
  IamPermissionGroup,
  IamRole,
  IamRoleCloneInput,
  IamRoleInput,
  IamRoleUpdate,
  ImportBatch,
  ImportBatchResult,
  ImportLine,
  ImportLineReview,
  InventoryBalance,
  InventoryBalancePage,
  Item,
  ItemInput,
  ItemLocationSettings,
  LinkPartyMemberInput,
  ListAccountsData,
  ListAssetsData,
  ListCategoriesData,
  ListChequeBooksData,
  ListChequesData,
  ListCurrentAccountsData,
  ListDiscrepanciesData,
  ListEntriesData,
  ListEntryCreditAllocationsResponse,
  ListExpenseDraftsData,
  ListExpensesData,
  ListFinanceMoneyAccountReconciliationsData,
  ListFinancePaymentsData,
  ListGuaranteesData,
  ListIamAccessRequestsData,
  ListIamAuditData,
  ListImportBatchesData,
  ListImportBatchesResponses,
  ListInventoryBalancesData,
  ListItemLocationSettingsData,
  ListItemsData,
  ListLocationsData,
  ListMembersData,
  ListMoneyAccountsData,
  ListMovementOperatorsData,
  ListMovementsData,
  ListMyNotificationsData,
  ListPartiesData,
  ListPartyBalancesResponse,
  ListProvidersData,
  ListReasonsData,
  ListUnbilledReceiptsData,
  Location,
  LocationInput,
  LookupPartiesData,
  ManualValuationOverrideRequest,
  MemberInvite,
  MemberInviteCreated,
  MemberInviteInput,
  MemberPage,
  MemberStatusResult,
  MemberTierInput,
  ModuleEntry,
  ModuleLauncher,
  ModuleRequest,
  MoneyAccount,
  MoneyAccountCreate,
  MoneyAccountPatch,
  MovementBatch,
  MovementBatchInput,
  MovementOperatorPage,
  MovementPage,
  MovementSummary,
  Notification,
  NotificationListResult,
  OffboardingChecklist,
  Party,
  PartyLookupPage,
  PartyPage,
  PartyPaymentDetail,
  PartyPaymentDetailInput,
  PartyRole,
  PartyRoleInput,
  PartyRoleRecord,
  PaymentAllocateInput,
  PaymentAttachment,
  PaymentMethodAccount,
  PayPeoplePayslipData,
  Payslip,
  PayslipAdvanceSettlement,
  PayslipDetail,
  PayslipGeneration,
  PeopleAdvance,
  PeopleAdvanceSummary,
  PeopleDocument,
  PlanStatus,
  PresignAttachmentUploadInput,
  PresignAttachmentUploadResponse,
  ProfitAndLossReport,
  Provider,
  ProviderCreate,
  ProviderDetail,
  ProviderPatch,
  PutPaymentMethodAccountsInput,
  ReceiptLinkList,
  ReceiptLinkRequest,
  ReceiveAllocationsCorrectionWritable,
  ReceiveAllocationWritable,
  ReconcileMoneyAccountInput,
  Reconciliation,
  ReconciliationPage,
  RecordExpensePaymentInput,
  RecordPeopleAdvanceData,
  RecordPeopleEngagementRateData,
  RecordPeopleWorkLogData,
  ReferenceUnit,
  ReopenDayCloseInput,
  ReplaceEntryInstallmentsData,
  ReplaceEntryInstallmentsResponse,
  RestoreExpenseRevisionInput,
  ReviewIamMemberData,
  ReviewIamPermissionData,
  RevokeMemberInviteResponses,
  SalesChannel,
  SalesChannelCreateInput,
  SalesChannelUpdateInput,
  SalesPaymentMethod,
  SetMemberTierResponses,
  SetPeoplePayslipAdvanceSettlementData,
  SignInMethods,
  Site,
  SpreadPaymentInput,
  SpreadPaymentResult,
  StartGoogleLinkData,
  StartGoogleSignInData,
  StockMovement,
  ThresholdInput,
  TipBalances,
  TipPayout,
  TipPayoutInput,
  TipSplitPreview,
  TipSplitPreviewInput,
  TotalsReport,
  TransferCreate,
  UnbilledReceiptList,
  UpdateDayCloseInput,
  UpdatePartyInput,
  Valuation,
  ValuationHistoryItem,
  VoidExpensePaymentInput,
  WorkLog,
} from "./generated";
import {
  addChequeAttachment,
  addEntryAttachment,
  addPartyPaymentDetail,
  addPartyRole,
  addPaymentAttachment,
  addExpenseDraftAttachment as addTransactionDraftAttachment,
  allocateFinancePayment,
  approvePeoplePayslip,
  cancelChequeBook,
  changeAssetStatus,
  changePassword,
  cloneIamRole,
  closeAssetCount,
  closeDayClose,
  closeFiscalPeriod,
  completeAssetDraft,
  completeChequeAttachmentUpload,
  completeEntryAttachmentUpload,
  completeGoogleLink,
  completeExpenseDraftAttachmentUpload as completeTransactionDraftAttachmentUpload,
  correctReceiveAllocations,
  createAccount,
  createAsset,
  createAssetClass,
  createCategory,
  createCheque,
  createChequeBook,
  createDayClose,
  createEntry,
  createEntryCreditAllocation,
  createExpense,
  createExpenseCategory,
  createFinanceMoneyAccountReconciliation,
  createGuarantee,
  createIamAssignment,
  createIamRole,
  createItem,
  createLocation,
  createMemberInvite,
  createMoneyAccount,
  createMovementBatch,
  createMyAccessRequest,
  createParty,
  createProvider,
  createSalesChannel,
  createTipPayout,
  createExpenseDraft as createTransactionDraft,
  createTransfer,
  deactivatePartyPaymentDetail,
  deleteBrandingIcon,
  deleteBrandingLogo,
  deleteChequeAttachment,
  deleteEntryAttachment,
  deleteIamAssignment,
  deleteIamRole,
  deletePaymentAttachment,
  deleteExpenseDraft as deleteTransactionDraft,
  deleteExpenseDraftAttachment as deleteTransactionDraftAttachment,
  disableModule,
  dismissAssetDraft,
  dismissDiscrepancy,
  downloadChequeAttachment,
  downloadEntryAttachment,
  downloadExpenseDraftAttachment,
  downloadPaymentAttachment,
  downloadExpenseDraftFile as downloadTransactionDraftFile,
  downloadExpenseFile as downloadTransactionFile,
  enableModule,
  exportCashReportCsv,
  exportProfitAndLossReportCsv,
  exportTotalsReportCsv,
  finishChequeBook,
  generatePeoplePayslips,
  getAccount,
  getAsset,
  getAssetClass,
  getAssetCount,
  getAuthOptions,
  getBranding,
  getCashReport,
  getCategory,
  getCheque,
  getChequeBook,
  getChequeCalendar,
  getChequeReminders,
  getCurrentAccount,
  getDashboardSummary,
  getDayClose,
  getDayCloseSummary,
  getDiscrepanciesSummary,
  getDiscrepancy,
  getEntry,
  getEntryRevision,
  getExpense,
  getExpenseDraft,
  getFinancePayment,
  getGuarantee,
  getImportBatch,
  getItem,
  getLocation,
  getMemberOffboarding,
  getMoneyAccount,
  getMovementSummary,
  getMyCapabilities,
  getParty,
  getPeopleAdvanceSummary,
  getPeopleDocument,
  getPeopleEngagementRates,
  getPeoplePayslip,
  getPlan,
  getProfitAndLossReport,
  getProvider,
  getSignInMethods,
  getTipBalances,
  getTotalsReport,
  getExpenseRevision as getTransactionRevision,
  handoverMemberOffboarding,
  linkPartyMember,
  linkReceipts,
  listAccounts,
  listAssetClasses,
  listAssetCounts,
  listAssetDrafts,
  listAssetEvents,
  listAssetLinks,
  listAssetReminders,
  listAssetRevisions,
  listAssets,
  listCategories,
  listChequeBooks,
  listChequeEvents,
  listCheques,
  listCurrentAccounts,
  listDayCloseRevisions,
  listDayCloses,
  listDiscrepancies,
  listDiscrepancyHistory,
  listDiscrepancyMembers,
  listEntries,
  listEntryCreditAllocations,
  listEntryRevisions,
  listEntryValuations,
  listExpenseCategories,
  listExpenseDrafts,
  listExpenses,
  listFinanceMoneyAccountReconciliations,
  listFinancePayments,
  listGuarantees,
  listIamAccessRequests,
  listIamAssignments,
  listIamAudit,
  listIamPermissions,
  listIamRoles,
  listImportBatches,
  listInventoryBalances,
  listItemLocationSettings,
  listItems,
  listLocations,
  listMemberInvites,
  listMembers,
  listModules,
  listMoneyAccounts,
  listMovementOperators,
  listMovements,
  listMyNotifications,
  listParties,
  listPartyBalances,
  listPartyPaymentDetails,
  listPeoplePayslips,
  listPeopleWorkLogs,
  listProviders,
  listReasons,
  listReceiptLinks,
  listReferenceUnits,
  listSalesChannels,
  listSalesPaymentMethods,
  listSitePaymentMethodAccounts,
  listStructureSites,
  listTipPayouts,
  listExpenseRevisions as listTransactionRevisions,
  listUnbilledReceipts,
  lookupParties,
  markAllMyNotificationsRead,
  markMyNotificationRead,
  moveAsset,
  openAssetCount,
  overrideEntryValuation,
  payPeoplePayslip,
  postExpenseDraft as postTransactionDraft,
  presignChequeAttachmentUpload,
  presignEntryAttachmentUpload,
  presignExpenseDraftAttachmentUpload as presignTransactionDraftAttachmentUpload,
  previewTipSplit,
  putPeopleDocument,
  reactivateMember,
  reassignDiscrepancy,
  recordAssetCountLine,
  recordFinancePayment,
  recordPeopleAdvance,
  recordPeopleEngagementRate,
  recordPeopleWorkLog,
  recordExpensePayment as recordTransactionPayment,
  removeMember,
  removePartyRole,
  reopenDayClose,
  reopenFiscalPeriod,
  replaceEntryInstallments,
  replacePartyPaymentDetail,
  replaceSitePaymentMethodAccounts,
  requestModule,
  resolveDiscrepancy,
  resolveIamAccessRequest,
  restoreEntryRevision,
  restoreExpenseRevision as restoreTransactionRevision,
  reverseBounceCheque,
  reviewIamMember,
  reviewIamPermission,
  reviewImportLine,
  revokeMemberInvite,
  revokeSessions,
  scanAsset,
  setCategoryActive,
  setItemActive,
  setItemLocationThresholds,
  setLocationActive,
  setMemberTier,
  setPeoplePayslipAdvanceSettlement,
  spreadFinancePayment,
  startGoogleLink,
  startGoogleSignIn,
  suspendMember,
  transitionCheque,
  transitionGuarantee,
  unlinkGoogle,
  unlinkReceipt,
  updateAccount,
  updateAsset,
  updateAssetClass,
  updateBranding,
  updateCategory,
  updateChequeDraft,
  updateChequeFollowUp,
  updateDayClose,
  updateDiscrepancy,
  updateEntry,
  updateEntryAttachment,
  updateIamRole,
  updateItem,
  updateLocation,
  updateMemberDisplayName,
  updateMoneyAccount,
  updateParty,
  updatePaymentAttachment,
  updatePeoplePayslipNote,
  updateProvider,
  updateSalesChannel,
  updateExpense as updateTransaction,
  updateExpenseCategory as updateTransactionCategory,
  updateExpenseDraft as updateTransactionDraft,
  updateExpenseDraftAttachment as updateTransactionDraftAttachment,
  uploadBrandingIcon,
  uploadBrandingLogo,
  voidEntry,
  voidFinancePayment,
  voidPeoplePayslip,
  voidPeoplePayslipPayment,
  voidPeopleWorkLog,
  voidExpensePayment as voidTransactionPayment,
} from "./generated";
import {
  createClient as createFetchClient,
  formDataBodySerializer,
} from "./generated/client";

export type EntryCreateLineInput = EntryLineInput & {
  receive_allocations?: ReceiveAllocationWritable[];
  supplier_unit?: string | null;
};

export type EntryCreateWithLines = Omit<EntryCreate, "lines"> & {
  lines?: EntryCreateLineInput[];
};

export type AuthenticatedRequest = (
  path: string,
  init?: RequestInit,
) => Promise<Response>;

export interface InventorySnapshot {
  categories: Category[];
  locations: Location[];
  items: Item[];
  locationSettings: ItemLocationSettings[];
  balances: InventoryBalance[];
}

export interface DashboardSnapshot {
  activeItems: number;
  activeLocations: number;
  /** Null when the caller cannot read stock severity; unknown never reads as zero. */
  criticalStock: number | null;
  /** Null when the caller cannot read stock severity; unknown never reads as zero. */
  approachingStock: number | null;
  movementTotal: number;
  recentMovements: Movement[];
}

export class OpsApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly requestId?: string,
    /** Machine code from the error envelope (`error` field); undefined for `API_ERROR` or no code. */
    readonly code?: string | undefined,
    /** Envelope `details` when it is a plain object. */
    readonly details?: Record<string, unknown> | undefined,
    /** Structured 403 refusal reason (forbidden, scope, module_not_enabled, amount_limit_exceeded, period_closed). */
    readonly reason?: string | undefined,
    /** Missing permission key on permission refusals. */
    readonly missingPermission?: string | undefined,
    /** Role keys that can grant the missing permission or fix the refusal. */
    readonly fixableBy?: readonly string[] | undefined,
    /** Configured limit in minor units when reason is amount_limit_exceeded. */
    readonly limitMinorUnits?: number | string | undefined,
    /** Disabled module key when reason is module_not_enabled. */
    readonly module?: string | undefined,
  ) {
    super(message);
    this.name = "OpsApiError";
  }
}

/** Machine code of an API error, or undefined for anything else. */
export function apiErrorCode(error: unknown): string | undefined {
  return error instanceof OpsApiError ? error.code : undefined;
}

export type ApiErrorBody = {
  message?: string;
  requestId?: string;
  code?: string;
  details?: Record<string, unknown>;
  reason?: string;
  missingPermission?: string;
  fixableBy?: string[];
  limitMinorUnits?: number | string;
  module?: string;
};

/**
 * Reads the error fields of a JSON error body. `code` is the envelope `error`
 * field unless it is the generic `API_ERROR`; a body without it falls back to
 * a string `code` field. Non-object bodies (for example a non-JSON response)
 * yield no fields.
 */
export function parseApiErrorBody(body: unknown): ApiErrorBody {
  if (typeof body !== "object" || body === null) return {};
  const fields = body as {
    message?: unknown;
    requestId?: unknown;
    error?: unknown;
    code?: unknown;
    details?: unknown;
    reason?: unknown;
    missing_permission?: unknown;
    fixable_by?: unknown;
    limit_minor_units?: unknown;
    module?: unknown;
  };
  const parsed: ApiErrorBody = {};
  if (typeof fields.message === "string" && fields.message.trim())
    parsed.message = fields.message;
  if (typeof fields.requestId === "string" && fields.requestId)
    parsed.requestId = fields.requestId;
  if (
    typeof fields.error === "string" &&
    fields.error &&
    fields.error !== "API_ERROR"
  ) {
    parsed.code = fields.error;
  } else if (typeof fields.code === "string" && fields.code) {
    parsed.code = fields.code;
  }
  if (
    typeof fields.details === "object" &&
    fields.details !== null &&
    !Array.isArray(fields.details)
  ) {
    parsed.details = fields.details as Record<string, unknown>;
  }
  if (typeof fields.reason === "string" && fields.reason) {
    parsed.reason = fields.reason;
  }
  if (
    typeof fields.missing_permission === "string" &&
    fields.missing_permission
  ) {
    parsed.missingPermission = fields.missing_permission;
  }
  if (Array.isArray(fields.fixable_by)) {
    parsed.fixableBy = fields.fixable_by.filter(
      (r): r is string => typeof r === "string" && r.length > 0,
    );
  }
  if (
    typeof fields.limit_minor_units === "number" ||
    typeof fields.limit_minor_units === "string"
  ) {
    parsed.limitMinorUnits = fields.limit_minor_units;
  }
  if (typeof fields.module === "string" && fields.module) {
    parsed.module = fields.module;
  }
  return parsed;
}

type OperationResult<T> = Promise<{
  data?: T;
  error?: unknown;
  response?: Response;
}>;

/** Typed API client. Orbit token refresh and retry behavior stay in the injected request adapter. */
export class OpsApiClient {
  private readonly sdkClient: ReturnType<typeof createFetchClient>;

  constructor(private readonly request: AuthenticatedRequest) {
    this.sdkClient = createFetchClient({
      baseUrl: "http://falak-api.invalid",
      fetch: async (input, init) => {
        const request = new Request(input, init);
        const url = new URL(request.url);
        const path = url.pathname.replace(/^\/api\/v1(?=\/|$)/, "") || "/";
        return this.request(`${path}${url.search}`, {
          method: request.method,
          headers: request.headers,
          signal: request.signal,
          // Materialize once so the injected auth adapter can replay after refresh.
          body:
            request.method === "GET" || request.method === "HEAD"
              ? undefined
              : await request.arrayBuffer(),
          cache: request.cache,
          credentials: request.credentials,
          integrity: request.integrity,
          keepalive: request.keepalive,
          mode: request.mode,
          redirect: request.redirect,
          referrer: request.referrer,
          referrerPolicy: request.referrerPolicy,
        });
      },
    });
  }

  async getInventorySnapshot(): Promise<InventorySnapshot> {
    // Initial options are deliberately bounded; forms query further pages on demand.
    const query = { page: 1, page_size: 50 };
    const [categories, locations, items] = await Promise.all([
      this.listCategories(query),
      this.listLocations(query),
      this.listItems(query),
    ]);
    return {
      categories: categories.items,
      locations: locations.items,
      items: items.items,
      locationSettings: [],
      balances: [],
    };
  }

  async getDashboardSummary(): Promise<DashboardSnapshot> {
    const summary = await this.read<ApiDashboardSummary>(
      getDashboardSummary({
        client: this.sdkClient,
        query: { recent_limit: 5 },
      }),
    );
    const movementTypes: Record<
      StockMovement["movement_type"],
      Movement["type"] | null
    > = {
      INBOUND: "intake",
      OUTBOUND: "usage",
      CONSUME: "usage",
      WASTE: "waste",
      ADJUSTMENT: "adjust",
      TRANSFER_IN: null,
      TRANSFER_OUT: "transfer",
    };
    return {
      activeItems: summary.active_items,
      activeLocations: summary.active_locations,
      criticalStock: summary.severity_visible ? summary.critical_stock : null,
      approachingStock: summary.severity_visible
        ? summary.approaching_stock
        : null,
      movementTotal: summary.movement_total,
      recentMovements: summary.recent_movements.flatMap((row) => {
        const type = movementTypes[row.movement_type];
        return type
          ? [
              {
                id: row.id,
                type,
                itemId: row.item_id,
                qty: row.quantity,
                fromLocationId: row.location_id,
                toLocationId: row.to_location_id,
                reasonCode: row.reason_code ?? undefined,
                notes: row.notes ?? undefined,
                source: "manual" as const,
                actorRole: "manager" as const,
                actorLabel: row.operator_name,
                createdAt: row.created_at,
              },
            ]
          : [];
      }),
    };
  }

  listMovementOperators(
    query: NonNullable<ListMovementOperatorsData["query"]>,
  ): Promise<MovementOperatorPage> {
    return this.read(listMovementOperators({ client: this.sdkClient, query }));
  }

  listMovements(
    query: NonNullable<ListMovementsData["query"]>,
  ): Promise<MovementPage> {
    return this.read(listMovements({ client: this.sdkClient, query }));
  }

  getMovementSummary(
    query: GetMovementSummaryData["query"],
  ): Promise<MovementSummary> {
    return this.read(getMovementSummary({ client: this.sdkClient, query }));
  }

  listBalances(
    query: NonNullable<ListInventoryBalancesData["query"]>,
  ): Promise<InventoryBalancePage> {
    return this.read(listInventoryBalances({ client: this.sdkClient, query }));
  }

  listItems(query: NonNullable<ListItemsData["query"]>) {
    return this.read(listItems({ client: this.sdkClient, query }));
  }

  /** One item by id. A missing item fails with status 404 and code `item_not_found`. */
  getItem(id: string): Promise<Item> {
    return this.read(getItem({ client: this.sdkClient, path: { id } }));
  }

  listLocations(query: NonNullable<ListLocationsData["query"]>) {
    return this.read(listLocations({ client: this.sdkClient, query }));
  }

  /** One location by id. A missing location fails with status 404 and code `location_not_found`. */
  getLocation(id: string): Promise<Location> {
    return this.read(getLocation({ client: this.sdkClient, path: { id } }));
  }

  listCategories(query: NonNullable<ListCategoriesData["query"]>) {
    return this.read(listCategories({ client: this.sdkClient, query }));
  }

  listReasons(query?: NonNullable<ListReasonsData["query"]>) {
    return this.read(listReasons({ client: this.sdkClient, query }));
  }

  /** One category by id. A missing category fails with status 404 and code `category_not_found`. */
  getCategory(id: string): Promise<Category> {
    return this.read(getCategory({ client: this.sdkClient, path: { id } }));
  }

  listItemLocationSettings(
    query: NonNullable<ListItemLocationSettingsData["query"]>,
  ) {
    return this.read(
      listItemLocationSettings({ client: this.sdkClient, query }),
    );
  }

  createCategory(input: CategoryInput): Promise<Category> {
    return this.read(createCategory({ client: this.sdkClient, body: input }));
  }

  updateCategory(id: string, input: CategoryInput): Promise<Category> {
    return this.read(
      updateCategory({ client: this.sdkClient, path: { id }, body: input }),
    );
  }

  setCategoryActive(id: string, active: boolean): Promise<void> {
    return this.read(
      setCategoryActive({
        client: this.sdkClient,
        path: { id },
        body: { active },
      }),
    );
  }

  listSites(includeInactive = false): Promise<Site[]> {
    return this.read(
      listStructureSites({
        client: this.sdkClient,
        query: { include_inactive: includeInactive },
      }),
    );
  }

  createLocation(input: LocationInput): Promise<Location> {
    return this.read(createLocation({ client: this.sdkClient, body: input }));
  }

  updateLocation(id: string, input: LocationInput): Promise<Location> {
    return this.read(
      updateLocation({ client: this.sdkClient, path: { id }, body: input }),
    );
  }

  setLocationActive(id: string, active: boolean): Promise<void> {
    return this.read(
      setLocationActive({
        client: this.sdkClient,
        path: { id },
        body: { active },
      }),
    );
  }

  createItem(input: ItemInput): Promise<Item> {
    return this.read(createItem({ client: this.sdkClient, body: input }));
  }

  updateItem(id: string, input: ItemInput): Promise<Item> {
    return this.read(
      updateItem({ client: this.sdkClient, path: { id }, body: input }),
    );
  }

  setItemActive(id: string, active: boolean): Promise<void> {
    return this.read(
      setItemActive({ client: this.sdkClient, path: { id }, body: { active } }),
    );
  }

  saveLocationThresholds(
    itemId: string,
    locationId: string,
    input: ThresholdInput,
  ): Promise<ItemLocationSettings> {
    return this.read(
      setItemLocationThresholds({
        client: this.sdkClient,
        path: { itemID: itemId, locationID: locationId },
        body: input,
      }),
    );
  }

  recordMovementBatch(input: MovementBatchInput): Promise<MovementBatch> {
    return this.read(
      createMovementBatch({ client: this.sdkClient, body: input }),
    );
  }

  listTransactions(
    query: NonNullable<ListExpensesData["query"]>,
  ): Promise<ExpensePage> {
    return this.read(listExpenses({ client: this.sdkClient, query }));
  }

  /** One expense with its payment ledger; list rows omit the ledger. */
  getTransaction(id: string): Promise<Expense> {
    return this.read(getExpense({ client: this.sdkClient, path: { id } }));
  }

  /** Search unified M1 money entries (in, out, transfer, system types). */
  listEntries(
    query: NonNullable<ListEntriesData["query"]>,
  ): Promise<EntryPage> {
    return this.read(listEntries({ client: this.sdkClient, query }));
  }

  /** Read one M1 money entry with attachments, payments, and valuations. */
  getEntry(id: string): Promise<Entry> {
    return this.read(getEntry({ client: this.sdkClient, path: { id } }));
  }

  /** Create an `in` or `out` money entry (JSON, or multipart when uploading a file). */
  createEntry(
    body: EntryCreate | EntryCreateWithLines | EntryCreateMultipartInput,
  ): Promise<Entry> {
    if ("file" in body && body.file) {
      return this.read(
        this.sdkClient.post({
          ...formDataBodySerializer,
          security: [{ scheme: "bearer", type: "http" }],
          url: "/api/v1/entries",
          body,
          headers: { "Content-Type": null },
        }) as OperationResult<Entry>,
      );
    }
    return this.read(
      createEntry({ client: this.sdkClient, body: body as EntryCreate }),
    );
  }

  /** Replace failed receive allocations on one bill line (`PUT /entries/:id/lines/:lineId/receive-allocations`). */
  correctReceiveAllocations(
    id: string,
    lineId: string,
    body: ReceiveAllocationsCorrectionWritable,
  ): Promise<Entry> {
    return this.read(
      correctReceiveAllocations({
        client: this.sdkClient,
        path: { id, lineId },
        body,
      }),
    );
  }

  /** List unbilled inventory receipts not yet linked to a bill (`GET /unbilled-receipts`). */
  listUnbilledReceipts(
    query?: ListUnbilledReceiptsData["query"],
  ): Promise<UnbilledReceiptList> {
    return this.read(listUnbilledReceipts({ client: this.sdkClient, query }));
  }

  /** List active receipt links on one bill line (`GET /entries/:id/lines/:lineId/receipt-links`). */
  listReceiptLinks(id: string, lineId: string): Promise<ReceiptLinkList> {
    return this.read(
      listReceiptLinks({ client: this.sdkClient, path: { id, lineId } }),
    );
  }

  /** Link unbilled receipts to one bill line (`POST /entries/:id/lines/:lineId/receipt-links`). */
  linkReceipts(
    id: string,
    lineId: string,
    body: ReceiptLinkRequest,
  ): Promise<ReceiptLinkList> {
    return this.read(
      linkReceipts({ client: this.sdkClient, path: { id, lineId }, body }),
    );
  }

  /** Unlink one receipt from a bill line (`DELETE /entries/:id/lines/:lineId/receipt-links/:batchId`). */
  unlinkReceipt(
    id: string,
    lineId: string,
    batchId: string,
  ): Promise<ReceiptLinkList> {
    return this.read(
      unlinkReceipt({ client: this.sdkClient, path: { id, lineId, batchId } }),
    );
  }

  /** Create a transfer between two distinct active organization money accounts. */
  createTransfer(body: TransferCreate): Promise<Entry> {
    return this.read(createTransfer({ client: this.sdkClient, body }));
  }

  /** Edit a posted money entry under optimistic concurrency (`expected_version`). */
  updateEntry(id: string, body: EntryUpdate): Promise<Entry> {
    return this.read(
      updateEntry({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Void a posted money entry (transfers also require `finance.transfers.record`). */
  voidEntry(id: string, body: EntryVoidRequest): Promise<Entry> {
    return this.read(voidEntry({ client: this.sdkClient, path: { id }, body }));
  }

  /** List credit allocations linked to an entry (as credit or target). */
  listEntryCreditAllocations(
    id: string,
  ): Promise<ListEntryCreditAllocationsResponse> {
    return this.read(
      listEntryCreditAllocations({ client: this.sdkClient, path: { id } }),
    );
  }

  /** Allocate an open `in` credit/refund entry to an open `out` bill of the same counterparty. */
  createEntryCreditAllocation(
    id: string,
    body: CreditAllocationCreateRequest,
  ): Promise<CreditAllocation> {
    return this.read(
      createEntryCreditAllocation({
        client: this.sdkClient,
        path: { id },
        body,
      }),
    );
  }

  /** Replace an entry's installment schedule (sum must equal entry amount_minor_units). */
  putEntryInstallments(
    id: string,
    body: ReplaceEntryInstallmentsData["body"],
  ): Promise<ReplaceEntryInstallmentsResponse> {
    return this.read(
      replaceEntryInstallments({
        client: this.sdkClient,
        path: { id },
        body,
      }),
    );
  }

  /** List per-party open payables, receivables, unapplied credits, and AP aging buckets. */
  listPartyBalances(): Promise<ListPartyBalancesResponse> {
    return this.read(listPartyBalances({ client: this.sdkClient }));
  }

  /** One newest-first page of an entry's revisions, without details or snapshots (needs finance.history.read). */
  listEntryRevisions(
    id: string,
    query?: { page?: number; page_size?: number },
  ): Promise<ExpenseRevisionPage> {
    return this.read(
      listEntryRevisions({ client: this.sdkClient, path: { id }, query }),
    );
  }

  /** One entry revision with its details and editable snapshot (needs finance.history.read). */
  getEntryRevision(id: string, revision: number): Promise<ExpenseRevision> {
    return this.read(
      getEntryRevision({ client: this.sdkClient, path: { id, revision } }),
    );
  }

  /** Restores an entry (`out`, `in`, or `transfer`) to an earlier revision; appends a restored revision (needs finance.history.restore). */
  restoreEntryRevision(
    id: string,
    revision: number,
    body: RestoreExpenseRevisionInput,
  ): Promise<Entry> {
    return this.read(
      restoreEntryRevision({
        client: this.sdkClient,
        path: { id, revision },
        body,
      }),
    );
  }

  /** Upload one captioned attachment to a posted entry (uses direct-to-storage presigned PUT when available). */
  addEntryAttachment(
    id: string,
    body: AttachmentMultipartInput,
  ): Promise<Attachment> {
    return this.uploadAttachmentWithPresignFallback(
      id,
      body,
      (entryId, input) => this.presignEntryAttachmentUpload(entryId, input),
      (entryId, input) => this.completeEntryAttachmentUpload(entryId, input),
      () =>
        this.read(
          addEntryAttachment({ client: this.sdkClient, path: { id }, body }),
        ),
    );
  }

  /** Request a pre-signed PUT URL for a direct-to-storage entry attachment upload. */
  presignEntryAttachmentUpload(
    id: string,
    body: PresignAttachmentUploadInput,
  ): Promise<PresignAttachmentUploadResponse> {
    return this.read(
      presignEntryAttachmentUpload({
        client: this.sdkClient,
        path: { id },
        body,
      }),
    );
  }

  /** Complete a pre-signed direct-to-storage entry attachment upload. */
  completeEntryAttachmentUpload(
    id: string,
    body: CompleteAttachmentUploadInput,
  ): Promise<Attachment> {
    return this.read(
      completeEntryAttachmentUpload({
        client: this.sdkClient,
        path: { id },
        body,
      }),
    );
  }

  /** Update caption, kind, or position of an entry attachment. */
  updateEntryAttachment(
    id: string,
    attachmentId: string,
    body: AttachmentUpdateInput,
  ): Promise<Attachment> {
    return this.read(
      updateEntryAttachment({
        client: this.sdkClient,
        path: { id, attachmentId },
        body,
      }),
    );
  }

  /** Soft-remove an attachment from a posted entry. */
  deleteEntryAttachment(id: string, attachmentId: string): Promise<void> {
    return this.read(
      deleteEntryAttachment({
        client: this.sdkClient,
        path: { id, attachmentId },
      }),
    );
  }

  /** Download one attachment file from a money entry. */
  async downloadEntryAttachmentFile(
    id: string,
    attachmentId: string,
  ): Promise<Blob> {
    return this.read(
      downloadEntryAttachment({
        client: this.sdkClient,
        path: { id, attachmentId },
        parseAs: "blob",
      }),
    );
  }

  /** Upload one captioned attachment to an expense draft (uses direct-to-storage presigned PUT when available). */
  addTransactionDraftAttachment(
    id: string,
    body: AttachmentMultipartInput,
  ): Promise<Attachment> {
    return this.uploadAttachmentWithPresignFallback(
      id,
      body,
      (draftId, input) =>
        this.presignTransactionDraftAttachmentUpload(draftId, input),
      (draftId, input) =>
        this.completeTransactionDraftAttachmentUpload(draftId, input),
      () =>
        this.read(
          addTransactionDraftAttachment({
            client: this.sdkClient,
            path: { id },
            body,
          }),
        ),
    );
  }

  /** Request a pre-signed PUT URL for a direct-to-storage draft attachment upload. */
  presignTransactionDraftAttachmentUpload(
    id: string,
    body: PresignAttachmentUploadInput,
  ): Promise<PresignAttachmentUploadResponse> {
    return this.read(
      presignTransactionDraftAttachmentUpload({
        client: this.sdkClient,
        path: { id },
        body,
      }),
    );
  }

  /** Complete a pre-signed direct-to-storage draft attachment upload. */
  completeTransactionDraftAttachmentUpload(
    id: string,
    body: CompleteAttachmentUploadInput,
  ): Promise<Attachment> {
    return this.read(
      completeTransactionDraftAttachmentUpload({
        client: this.sdkClient,
        path: { id },
        body,
      }),
    );
  }

  /** Update caption, kind, or position of an expense draft attachment. */
  updateTransactionDraftAttachment(
    id: string,
    attachmentId: string,
    body: AttachmentUpdateInput,
  ): Promise<Attachment> {
    return this.read(
      updateTransactionDraftAttachment({
        client: this.sdkClient,
        path: { id, attachmentId },
        body,
      }),
    );
  }

  /** Remove an attachment from an expense draft. */
  deleteTransactionDraftAttachment(
    id: string,
    attachmentId: string,
    query?: { expected_revision: number; operation_id: string },
  ): Promise<void> {
    return this.read(
      deleteTransactionDraftAttachment({
        client: this.sdkClient,
        path: { id, attachmentId },
        query,
      }),
    );
  }

  /** Download one attachment file from an expense draft. */
  async downloadTransactionDraftAttachmentFile(
    id: string,
    attachmentId: string,
  ): Promise<Blob> {
    return this.read(
      downloadExpenseDraftAttachment({
        client: this.sdkClient,
        path: { id, attachmentId },
        parseAs: "blob",
      }),
    );
  }

  /** List current and superseded valuations for a money entry. */
  listEntryValuations(id: string): Promise<{ items: ValuationHistoryItem[] }> {
    return this.read(
      listEntryValuations({ client: this.sdkClient, path: { id } }),
    );
  }

  /** Override an entry's valuation rate for one reference unit. */
  overrideEntryValuation(
    id: string,
    unit: string,
    body: ManualValuationOverrideRequest,
  ): Promise<Valuation> {
    return this.read(
      overrideEntryValuation({
        client: this.sdkClient,
        path: { id, unit },
        body,
      }),
    );
  }

  /** List supported valuation reference units. */
  listReferenceUnits(): Promise<{ items: ReferenceUnit[] }> {
    return this.read(listReferenceUnits({ client: this.sdkClient }));
  }

  /** Profit and loss report by closed nature and tenant categories. */
  getProfitAndLossReport(
    query?: GetProfitAndLossReportData["query"],
  ): Promise<ProfitAndLossReport> {
    return this.read(getProfitAndLossReport({ client: this.sdkClient, query }));
  }

  /** Export the profit and loss report as CSV. */
  exportProfitAndLossReportCsv(
    query?: Omit<NonNullable<GetProfitAndLossReportData["query"]>, "format">,
  ): Promise<Blob> {
    return this.read(
      exportProfitAndLossReportCsv({
        client: this.sdkClient,
        query,
        parseAs: "blob",
      }),
    ) as unknown as Promise<Blob>;
  }

  /** Cash balances report per money account. */
  getCashReport(query?: GetCashReportData["query"]): Promise<CashReport> {
    return this.read(getCashReport({ client: this.sdkClient, query }));
  }

  /** Export the cash balances report as CSV. */
  exportCashReportCsv(
    query?: Omit<NonNullable<GetCashReportData["query"]>, "format">,
  ): Promise<Blob> {
    return this.read(
      exportCashReportCsv({
        client: this.sdkClient,
        query,
        parseAs: "blob",
      }),
    ) as unknown as Promise<Blob>;
  }

  /** Grouped totals report. */
  getTotalsReport(query?: GetTotalsReportData["query"]): Promise<TotalsReport> {
    return this.read(getTotalsReport({ client: this.sdkClient, query }));
  }

  /** Export the grouped totals report as CSV. */
  exportTotalsReportCsv(
    query?: Omit<NonNullable<GetTotalsReportData["query"]>, "format">,
  ): Promise<Blob> {
    return this.read(
      exportTotalsReportCsv({
        client: this.sdkClient,
        query,
        parseAs: "blob",
      }),
    ) as unknown as Promise<Blob>;
  }

  /**
   * The organization's payroll and KPI records. `state` is null and `version`
   * 0 until the first save. Needs `people.manage` and the people module.
   */
  getPeopleDocument(): Promise<PeopleDocument> {
    return this.read(getPeopleDocument({ client: this.sdkClient }));
  }

  /**
   * Replace the records. `version` is the version last read (0 for none); a
   * stale write fails with status 409 and changes nothing.
   */
  putPeopleDocument(input: {
    version: number;
    state: Record<string, unknown>;
  }): Promise<PeopleDocument> {
    return this.read(
      putPeopleDocument({ client: this.sdkClient, body: input }),
    );
  }

  /**
   * The organization's plan and the usage of every meter. Any member may read
   * it. A null `limit` means the plan leaves the meter unlimited.
   */
  getPlanStatus(): Promise<PlanStatus> {
    return this.read(getPlan({ client: this.sdkClient }));
  }

  /**
   * Every module with its state for the active organization. Any member may
   * read it; `can_manage` says whether the caller may change the switches.
   */
  listModules(): Promise<ModuleLauncher> {
    return this.read(listModules({ client: this.sdkClient }));
  }

  /** Turn an in-plan module on. Needs `settings.modules.manage`. */
  enableModule(key: ModuleEntry["key"]): Promise<ModuleEntry> {
    return this.read(enableModule({ client: this.sdkClient, path: { key } }));
  }

  /** Turn a module off; its data is kept. Needs `settings.modules.manage`. */
  disableModule(key: ModuleEntry["key"]): Promise<ModuleEntry> {
    return this.read(disableModule({ client: this.sdkClient, path: { key } }));
  }

  /** Ask staff to add a module outside the plan. Needs `settings.modules.manage`. */
  requestModule(key: ModuleEntry["key"]): Promise<ModuleRequest> {
    return this.read(requestModule({ client: this.sdkClient, path: { key } }));
  }

  /** The active organization's branding metadata. Any member may read it. */
  getBranding(): Promise<Branding> {
    return this.read(getBranding({ client: this.sdkClient }));
  }

  /** Replace the display name and palette. Needs `settings.branding.manage`. */
  updateBranding(input: {
    display_name?: string | null;
    primary: string;
    accent?: string | null;
  }): Promise<Branding> {
    return this.read(updateBranding({ client: this.sdkClient, body: input }));
  }

  /** Store a PNG, WebP or SVG logo (maximum 512 KiB). */
  uploadBrandingLogo(file: Blob | File): Promise<Branding> {
    return this.read(
      uploadBrandingLogo({ client: this.sdkClient, body: { file } }),
    );
  }

  /** Store a square PNG or WebP icon, or an SVG icon (maximum 128 KiB). */
  uploadBrandingIcon(file: Blob | File): Promise<Branding> {
    return this.read(
      uploadBrandingIcon({ client: this.sdkClient, body: { file } }),
    );
  }

  deleteBrandingLogo(): Promise<Branding> {
    return this.read(deleteBrandingLogo({ client: this.sdkClient }));
  }

  deleteBrandingIcon(): Promise<Branding> {
    return this.read(deleteBrandingIcon({ client: this.sdkClient }));
  }

  /** Names another member. Requires `iam.assignments.manage`; admins cannot rename Admin or Developer accounts. */
  updateAccountDisplayName(
    subject: string,
    displayName: string,
  ): Promise<{ subject: string; display_name: string }> {
    return this.read(
      updateMemberDisplayName({
        client: this.sdkClient,
        path: { subject },
        body: { display_name: displayName },
      }),
    );
  }

  /** The permission catalog an administrator can build roles from, grouped by module. */
  listIamPermissions(): Promise<IamPermissionGroup[]> {
    return this.read(listIamPermissions({ client: this.sdkClient }));
  }

  /** One page of the organization's members. `q` searches names and subjects; the API caps `page_size` at 100. */
  listMembers(query: ListMembersData["query"]): Promise<MemberPage> {
    return this.read(listMembers({ client: this.sdkClient, query }));
  }

  /** Every invitation of the active organization, in any state. */
  async listMemberInvites(): Promise<MemberInvite[]> {
    const body = await this.read(listMemberInvites({ client: this.sdkClient }));
    return body.invites;
  }

  /** Invites by phone or email. The token comes back only in this response. */
  createMemberInvite(body: MemberInviteInput): Promise<MemberInviteCreated> {
    return this.read(createMemberInvite({ client: this.sdkClient, body }));
  }

  /** Revokes one pending invitation. */
  revokeMemberInvite(id: string): Promise<RevokeMemberInviteResponses[200]> {
    return this.read(
      revokeMemberInvite({ client: this.sdkClient, path: { id } }),
    );
  }

  /** Changes one member's organization tier. */
  setMemberTier(
    subject: string,
    body: MemberTierInput,
  ): Promise<SetMemberTierResponses[200]> {
    return this.read(
      setMemberTier({ client: this.sdkClient, path: { subject }, body }),
    );
  }

  /** Reactivates one suspended membership. */
  reactivateMember(subject: string): Promise<MemberStatusResult> {
    return this.read(
      reactivateMember({ client: this.sdkClient, path: { subject } }),
    );
  }

  /** Suspends one membership without deleting it. */
  suspendMember(subject: string): Promise<MemberStatusResult> {
    return this.read(
      suspendMember({ client: this.sdkClient, path: { subject } }),
    );
  }

  /** Deletes one membership. */
  removeMember(subject: string): Promise<MemberStatusResult> {
    return this.read(
      removeMember({ client: this.sdkClient, path: { subject } }),
    );
  }

  /** Public sign-in options: whether Google sign-in is on. Needs no session. */
  getAuthOptions(): Promise<{ google: boolean }> {
    return this.read(getAuthOptions({ client: this.sdkClient }));
  }

  /** Starts a Google sign-in for one tenant; the answer is the Google authorization URL. */
  startGoogleSignIn(
    body: StartGoogleSignInData["body"],
  ): Promise<GoogleAuthorization> {
    return this.read(startGoogleSignIn({ client: this.sdkClient, body }));
  }

  /** Starts linking Google to the signed-in account; the answer is the Google authorization URL. */
  startGoogleLink(
    body: StartGoogleLinkData["body"],
  ): Promise<GoogleAuthorization> {
    return this.read(startGoogleLink({ client: this.sdkClient, body }));
  }

  /** Completes a Google link with the code and state the return page holds. */
  completeGoogleLink(
    body: CompleteGoogleLinkData["body"],
  ): Promise<GoogleLinked> {
    return this.read(completeGoogleLink({ client: this.sdkClient, body }));
  }

  /** Removes the Google sign-in method; the last sign-in method answers 409 last_sign_in_method. */
  unlinkGoogle(): Promise<void> {
    return this.read(unlinkGoogle({ client: this.sdkClient }));
  }

  /** The signed-in account's sign-in methods and the identifiers it signs in with. */
  getSignInMethods(): Promise<SignInMethods> {
    return this.read(getSignInMethods({ client: this.sdkClient }));
  }

  /** Sets (no current password) or changes the password of the signed-in account. */
  changePassword(body: ChangePasswordData["body"]): Promise<void> {
    return this.read(changePassword({ client: this.sdkClient, body }));
  }

  /** Ends the account's other sessions; keep_current keeps this device signed in. */
  revokeSessions(keepCurrent: boolean): Promise<void> {
    return this.read(
      revokeSessions({
        client: this.sdkClient,
        body: { keep_current: keepCurrent },
      }),
    );
  }

  /** Open responsibilities (petty cash, drafts, discrepancies, cheques, assets) for offboarding. */
  getMemberOffboarding(subject: string): Promise<OffboardingChecklist> {
    return this.read(
      getMemberOffboarding({
        client: this.sdkClient,
        path: { subject },
      }),
    );
  }

  /** Hands over selected offboarding items to another active member and returns the updated checklist. */
  handoverMemberOffboarding(
    subject: string,
    input: HandoverOffboardingRequest,
  ): Promise<OffboardingChecklist> {
    return this.read(
      handoverMemberOffboarding({
        client: this.sdkClient,
        path: { subject },
        body: input,
      }),
    );
  }

  /** Every role in the caller's organization, system roles included. */
  listIamRoles(): Promise<IamRole[]> {
    return this.read(listIamRoles({ client: this.sdkClient }));
  }

  /** Access review by permission: active members holding it (direct or via implies). */
  reviewIamPermission(
    permission: string,
    query?: Omit<NonNullable<ReviewIamPermissionData["query"]>, "format">,
  ): Promise<AccessReviewPermissionResponse> {
    return this.read(
      reviewIamPermission({
        client: this.sdkClient,
        path: { permission },
        query,
      }),
    );
  }

  /** Export permission access review as CSV. */
  exportIamPermissionReviewCsv(
    permission: string,
    query?: Omit<NonNullable<ReviewIamPermissionData["query"]>, "format">,
  ): Promise<Blob> {
    return this.read(
      reviewIamPermission({
        client: this.sdkClient,
        path: { permission },
        query: { ...query, format: "csv" },
        parseAs: "blob",
      }),
    ) as unknown as Promise<Blob>;
  }

  /** Access review by member: effective permissions, scope, and amount limits. */
  reviewIamMember(
    subject: string,
    query?: Omit<NonNullable<ReviewIamMemberData["query"]>, "format">,
  ): Promise<AccessReviewMemberResponse> {
    return this.read(
      reviewIamMember({
        client: this.sdkClient,
        path: { subject },
        query,
      }),
    );
  }

  /** Export member access review as CSV. */
  exportIamMemberReviewCsv(
    subject: string,
    query?: Omit<NonNullable<ReviewIamMemberData["query"]>, "format">,
  ): Promise<Blob> {
    return this.read(
      reviewIamMember({
        client: this.sdkClient,
        path: { subject },
        query: { ...query, format: "csv" },
        parseAs: "blob",
      }),
    ) as unknown as Promise<Blob>;
  }

  /** Creates a custom role. The caller must already hold every permission in it (403 escalation). */
  createIamRole(input: IamRoleInput): Promise<IamRole> {
    return this.read(createIamRole({ client: this.sdkClient, body: input }));
  }

  /** Clones a system or custom role into a new custom role. */
  cloneIamRole(sourceKey: string, input: IamRoleCloneInput): Promise<IamRole> {
    return this.read(
      cloneIamRole({
        client: this.sdkClient,
        path: { key: sourceKey },
        body: input,
      }),
    );
  }

  /** Renames a custom role or replaces its permissions. System roles stay read-only (409). */
  updateIamRole(key: string, input: IamRoleUpdate): Promise<IamRole> {
    return this.read(
      updateIamRole({ client: this.sdkClient, path: { key }, body: input }),
    );
  }

  /** Deletes a custom role; optionally moves existing holders to moveTo first. */
  deleteIamRole(key: string, moveTo?: string, reason?: string): Promise<void> {
    const query = {
      ...(moveTo ? { move_to: moveTo } : {}),
      ...(reason?.trim() ? { reason: reason.trim() } : {}),
    };
    return this.read(
      deleteIamRole({
        client: this.sdkClient,
        path: { key },
        query: Object.keys(query).length > 0 ? query : undefined,
      }),
    );
  }

  /** The grants held by one subject, with their optional location scope. */
  listIamAssignments(subject: string): Promise<IamAssignment[]> {
    return this.read(
      listIamAssignments({ client: this.sdkClient, query: { subject } }),
    );
  }

  /** Grants one role to one subject, organization-wide or at one location. */
  createIamAssignment(input: IamAssignmentInput): Promise<IamAssignment> {
    return this.read(
      createIamAssignment({ client: this.sdkClient, body: input }),
    );
  }

  /** Revokes one grant by id; the last organization admin cannot be revoked (409). */
  deleteIamAssignment(id: string): Promise<void> {
    return this.read(
      deleteIamAssignment({ client: this.sdkClient, path: { id } }),
    );
  }

  /** One newest-first page of the access audit log. */
  listIamAudit(
    query: NonNullable<ListIamAuditData["query"]>,
  ): Promise<IamAuditPage> {
    return this.read(listIamAudit({ client: this.sdkClient, query }));
  }

  /** Expense categories; inactive ones are included only with `include_inactive` (needs expenses.categories.manage). */
  listTransactionCategories(query?: {
    include_inactive?: boolean;
  }): Promise<ExpenseCategory[]> {
    return this.read(listExpenseCategories({ client: this.sdkClient, query }));
  }

  createTransactionCategory(
    body: ExpenseCategoryInput,
  ): Promise<ExpenseCategory> {
    return this.read(createExpenseCategory({ client: this.sdkClient, body }));
  }

  /** Renames a category or toggles `is_active` through a partial patch. */
  updateTransactionCategory(
    id: string,
    body: ExpenseCategoryPatch,
  ): Promise<ExpenseCategory> {
    return this.read(
      updateTransactionCategory({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Bank accounts; inactive ones are included only with `include_inactive`, `q` filters by name, bank or card reference. */
  listAccounts(
    query?: NonNullable<ListAccountsData["query"]>,
  ): Promise<Account[]> {
    return this.read(listAccounts({ client: this.sdkClient, query }));
  }

  createAccount(body: AccountCreate): Promise<Account> {
    return this.read(createAccount({ client: this.sdkClient, body }));
  }

  /** The signed-in account's capability manifest for the active organization (IAM design section 8). */
  getMyCapabilities(): Promise<CapabilityManifest> {
    return this.read(getMyCapabilities({ client: this.sdkClient }));
  }

  /** One account with the summary of the expenses that name it; inactive accounts are included. */
  getAccount(id: string): Promise<AccountDetail> {
    return this.read(getAccount({ client: this.sdkClient, path: { id } }));
  }

  /** Changes only the fields present in `body`; an empty optional string clears the stored value. */
  updateAccount(id: string, body: AccountPatch): Promise<Account> {
    return this.read(
      updateAccount({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Typed money accounts with derived balances; inactive rows included with `include_inactive`. */
  listMoneyAccounts(
    query?: NonNullable<ListMoneyAccountsData["query"]>,
  ): Promise<MoneyAccount[]> {
    return this.read(listMoneyAccounts({ client: this.sdkClient, query }));
  }

  createMoneyAccount(body: MoneyAccountCreate): Promise<MoneyAccount> {
    return this.read(createMoneyAccount({ client: this.sdkClient, body }));
  }

  /** One typed money account with its derived balance. */
  getMoneyAccount(id: string): Promise<MoneyAccount> {
    return this.read(getMoneyAccount({ client: this.sdkClient, path: { id } }));
  }

  /** Insert-only reconciliation history of one money account, newest first (requires finance.accounts.read). */
  listMoneyAccountReconciliations(
    id: string,
    query?: NonNullable<ListFinanceMoneyAccountReconciliationsData["query"]>,
  ): Promise<ReconciliationPage> {
    return this.read(
      listFinanceMoneyAccountReconciliations({
        client: this.sdkClient,
        path: { id },
        query,
      }),
    );
  }

  /** Reconciles a money account against a counted balance; the server stamps the current time (requires finance.accounts.reconcile). */
  reconcileMoneyAccount(
    id: string,
    body: ReconcileMoneyAccountInput,
  ): Promise<Reconciliation> {
    return this.read(
      createFinanceMoneyAccountReconciliation({
        client: this.sdkClient,
        path: { id },
        body,
      }),
    );
  }

  /** Partial update of a money account; `site_id` / `holder_party_id` null clears the binding. */
  updateMoneyAccount(
    id: string,
    body: MoneyAccountPatch,
  ): Promise<MoneyAccount> {
    return this.read(
      updateMoneyAccount({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Party directory page; requires `parties.read`. */
  listParties(
    query?: NonNullable<ListPartiesData["query"]>,
  ): Promise<PartyPage> {
    return this.read(listParties({ client: this.sdkClient, query }));
  }

  /** One party with roles, payment details, and engagements. */
  getParty(id: string): Promise<Party> {
    return this.read(getParty({ client: this.sdkClient, path: { id } }));
  }

  /** Create a party in the directory (`parties.write`). */
  createParty(body: CreatePartyInput): Promise<Party> {
    return this.read(createParty({ client: this.sdkClient, body }));
  }

  /** Update a party with expected_version optimistic concurrency (`parties.write`). */
  updateParty(id: string, body: UpdatePartyInput): Promise<Party> {
    return this.read(
      updateParty({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Link an existing organization member subject to a party (`parties.write`). */
  linkPartyMember(id: string, body: LinkPartyMemberInput): Promise<Party> {
    return this.read(
      linkPartyMember({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Assign a role with optional date window to a party (`parties.write`). */
  addPartyRole(id: string, body: PartyRoleInput): Promise<PartyRoleRecord> {
    return this.read(
      addPartyRole({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Remove one role from a party (`parties.write`). */
  removePartyRole(id: string, role: PartyRole): Promise<void> {
    return this.read(
      removePartyRole({ client: this.sdkClient, path: { id, role } }),
    );
  }

  /** Append a new immutable payment detail (`parties.payment_details.manage`). */
  addPartyPaymentDetail(
    id: string,
    body: PartyPaymentDetailInput,
  ): Promise<PartyPaymentDetail> {
    return this.read(
      addPartyPaymentDetail({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Replace an immutable payment detail by creating a successor (`parties.payment_details.manage`). */
  replacePartyPaymentDetail(
    id: string,
    detailId: string,
    body: PartyPaymentDetailInput,
  ): Promise<PartyPaymentDetail> {
    return this.read(
      replacePartyPaymentDetail({
        client: this.sdkClient,
        path: { id, detailId },
        body,
      }),
    );
  }

  /** Deactivate an existing payment detail (`parties.payment_details.manage`). */
  deactivatePartyPaymentDetail(id: string, detailId: string): Promise<void> {
    return this.read(
      deactivatePartyPaymentDetail({
        client: this.sdkClient,
        path: { id, detailId },
      }),
    );
  }

  /** List derived per-person current accounts (`finance.entries.read`). */
  listCurrentAccounts(
    query?: NonNullable<ListCurrentAccountsData["query"]>,
  ): Promise<CurrentAccountList> {
    return this.read(listCurrentAccounts({ client: this.sdkClient, query }));
  }

  /** Statement detail and movements for one party's current account (`finance.entries.read`). */
  getCurrentAccount(
    partyId: string,
    query?: GetCurrentAccountData["query"],
  ): Promise<CurrentAccountDetail> {
    return this.read(
      getCurrentAccount({
        client: this.sdkClient,
        path: { partyId },
        query,
      }),
    );
  }

  /** Providers, ordered by name; inactive ones are included only with `include_inactive`, `q` filters by name. */
  listProviders(
    query?: NonNullable<ListProvidersData["query"]>,
  ): Promise<Provider[]> {
    return this.read(listProviders({ client: this.sdkClient, query }));
  }

  createProvider(body: ProviderCreate): Promise<Provider> {
    return this.read(createProvider({ client: this.sdkClient, body }));
  }

  /** One provider with the summary of the expenses that name it; inactive providers are included. */
  getProvider(id: string): Promise<ProviderDetail> {
    return this.read(getProvider({ client: this.sdkClient, path: { id } }));
  }

  /** Changes only the fields present in `body`; an empty optional string clears the stored value. */
  updateProvider(id: string, body: ProviderPatch): Promise<Provider> {
    return this.read(
      updateProvider({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Uploads the expense file and metadata as one multipart request. */
  createTransaction(body: CreateExpenseData["body"]): Promise<Expense> {
    return this.read(createExpense({ client: this.sdkClient, body }));
  }

  /** Open expense drafts: authors see their own, readers see all org drafts. */
  listTransactionDrafts(
    query?: NonNullable<ListExpenseDraftsData["query"]>,
  ): Promise<ExpenseDraftPage> {
    return this.read(listExpenseDrafts({ client: this.sdkClient, query }));
  }

  /** Fetches one expense draft by id. */
  getTransactionDraft(id: string): Promise<ExpenseDraft> {
    return this.read(getExpenseDraft({ client: this.sdkClient, path: { id } }));
  }

  /** Creates a server-side expense draft with optional partial data and file. */
  createTransactionDraft(
    body: ExpenseDraftInput | ExpenseDraftMultipartInput,
  ): Promise<ExpenseDraft> {
    if ("file" in body && body.file) {
      return this.read(
        this.sdkClient.post({
          ...formDataBodySerializer,
          security: [{ scheme: "bearer", type: "http" }],
          url: "/api/v1/expenses/drafts",
          body,
          headers: { "Content-Type": null },
        }) as OperationResult<ExpenseDraft>,
      );
    }
    return this.read(
      createTransactionDraft({
        client: this.sdkClient,
        body: body as ExpenseDraftInput,
      }),
    );
  }

  /** Updates a server-side expense draft with partial fields or file changes. */
  updateTransactionDraft(
    id: string,
    body: ExpenseDraftInput | ExpenseDraftMultipartInput,
  ): Promise<ExpenseDraft> {
    if ("file" in body && body.file) {
      return this.read(
        this.sdkClient.put({
          ...formDataBodySerializer,
          security: [{ scheme: "bearer", type: "http" }],
          url: "/api/v1/expenses/drafts/{id}",
          path: { id },
          body,
          headers: { "Content-Type": null },
        }) as OperationResult<ExpenseDraft>,
      );
    }
    return this.read(
      updateTransactionDraft({
        client: this.sdkClient,
        path: { id },
        body: body as ExpenseDraftInput,
      }),
    );
  }

  /** Validates full posted expense rules and promotes an open draft to posted. */
  postTransactionDraft(
    id: string,
    body?: ExpenseDraftPostInput,
  ): Promise<Expense | Entry> {
    return this.read(
      postTransactionDraft({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Deletes an open draft (audited server-side). */
  deleteTransactionDraft(
    id: string,
    query?: { expected_revision: number; operation_id: string },
  ): Promise<void> {
    return this.read(
      deleteTransactionDraft({ client: this.sdkClient, path: { id }, query }),
    );
  }

  /** Fetches the stored file of an expense draft. */
  async downloadTransactionDraftFile(id: string): Promise<Blob> {
    return this.read(
      downloadTransactionDraftFile({
        client: this.sdkClient,
        path: { id },
        parseAs: "blob",
      }),
    );
  }

  /** Edits expense fields. Send only the changed fields plus `expected_version`; a stale version is refused with 409. */
  updateTransaction(id: string, body: ExpenseUpdateInput): Promise<Expense> {
    return this.read(
      updateTransaction({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** One newest-first page of a expense's revisions, without details or snapshots (needs expenses.history.read). */
  listTransactionRevisions(
    id: string,
    query?: { page?: number; page_size?: number },
  ): Promise<ExpenseRevisionPage> {
    return this.read(
      listTransactionRevisions({ client: this.sdkClient, path: { id }, query }),
    );
  }

  /** One revision with its details and editable snapshot (needs expenses.history.read). */
  getTransactionRevision(
    id: string,
    revision: number,
  ): Promise<ExpenseRevision> {
    return this.read(
      getTransactionRevision({
        client: this.sdkClient,
        path: { id, revision },
      }),
    );
  }

  /** Restores a expense to an earlier revision; appends a restored revision (needs expenses.history.restore). */
  restoreTransactionRevision(
    id: string,
    revision: number,
    body: RestoreExpenseRevisionInput,
  ): Promise<Expense> {
    return this.read(
      restoreTransactionRevision({
        client: this.sdkClient,
        path: { id, revision },
        body,
      }),
    );
  }

  /** Adds one payment to the expense ledger; a full expense rejects it with 409. */
  recordTransactionPayment(
    id: string,
    body: RecordExpensePaymentInput,
  ): Promise<ExpensePayment> {
    return this.read(
      recordTransactionPayment({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Voids one recorded payment; the row stays in the ledger and leaves the paid total. */
  voidTransactionPayment(
    id: string,
    paymentId: string,
    body: VoidExpensePaymentInput,
  ): Promise<ExpensePayment> {
    return this.read(
      voidTransactionPayment({
        client: this.sdkClient,
        path: { id, paymentId },
        body,
      }),
    );
  }

  /** List M1 standalone and allocated finance payments. */
  listFinancePayments(
    query?: NonNullable<ListFinancePaymentsData["query"]>,
  ): Promise<FinancePaymentPage> {
    return this.read(listFinancePayments({ client: this.sdkClient, query }));
  }

  /** Transitions a guarantee cheque status (`return` or `enforce`). */
  transitionGuarantee(
    id: string,
    body: GuaranteeTransitionInput,
  ): Promise<Guarantee> {
    return this.read(
      transitionGuarantee({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Lists guarantee cheques within site scope. */
  listGuarantees(
    query?: NonNullable<ListGuaranteesData["query"]>,
  ): Promise<GuaranteePage> {
    return this.read(listGuarantees({ client: this.sdkClient, query }));
  }

  /** Records a guarantee cheque. */
  createGuarantee(body: GuaranteeCreate): Promise<Guarantee> {
    return this.read(createGuarantee({ client: this.sdkClient, body }));
  }

  /** Gets one guarantee cheque with its event history. */
  getGuarantee(id: string): Promise<Guarantee> {
    return this.read(getGuarantee({ client: this.sdkClient, path: { id } }));
  }

  /** Payment cheques in site scope, filtered by direction, status, book, account and due date. */
  listCheques(
    query?: NonNullable<ListChequesData["query"]>,
  ): Promise<ChequePage> {
    return this.read(listCheques({ client: this.sdkClient, query }));
  }

  /** Cheque books in site scope, filtered by money_account_id and status. */
  listChequeBooks(
    query?: NonNullable<ListChequeBooksData["query"]>,
  ): Promise<ChequeBookPage> {
    return this.read(listChequeBooks({ client: this.sdkClient, query }));
  }

  /** Register a new cheque book from the bank and create its drafted issued leaves. */
  createChequeBook(body: ChequeBookCreate): Promise<ChequeBook> {
    return this.read(createChequeBook({ client: this.sdkClient, body }));
  }

  /** One cheque book with all its leaves (up to 1000). */
  getChequeBook(id: string): Promise<ChequeBook> {
    return this.read(getChequeBook({ client: this.sdkClient, path: { id } }));
  }

  /** Mark an active cheque book as finished. Leaves stay unchanged. */
  finishChequeBook(
    id: string,
    body?: ChequeBookCloseInput,
  ): Promise<ChequeBook> {
    return this.read(
      finishChequeBook({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Cancel an active cheque book (e.g. lost or voided). Leaves stay unchanged. */
  cancelChequeBook(
    id: string,
    body?: ChequeBookCloseInput,
  ): Promise<ChequeBook> {
    return this.read(
      cancelChequeBook({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** One payment cheque with its attachments and the actions the caller may run. */
  getCheque(id: string): Promise<Cheque> {
    return this.read(getCheque({ client: this.sdkClient, path: { id } }));
  }

  /** Cheque due-date calendar grouped by day with running balance after issued cheques. */
  getChequeCalendar(
    query?: NonNullable<GetChequeCalendarData["query"]>,
  ): Promise<ChequeCalendar> {
    return this.read(getChequeCalendar({ client: this.sdkClient, query }));
  }

  /** Actionable cheque reminders for the finance home strip. */
  getChequeReminders(
    query?: NonNullable<GetChequeRemindersData["query"]>,
  ): Promise<ChequeReminders> {
    return this.read(getChequeReminders({ client: this.sdkClient, query }));
  }

  /** Records an issued or received payment cheque. */
  createCheque(body: ChequeCreate): Promise<Cheque> {
    return this.read(createCheque({ client: this.sdkClient, body }));
  }

  /** Append-only lifecycle events of one cheque, in time order. */
  listChequeEvents(id: string): Promise<ChequeEventList> {
    return this.read(
      listChequeEvents({ client: this.sdkClient, path: { id } }),
    );
  }

  /** Download one cheque attachment file. */
  async downloadChequeAttachmentFile(
    id: string,
    attachmentId: string,
  ): Promise<Blob> {
    return this.read(
      downloadChequeAttachment({
        client: this.sdkClient,
        path: { id, attachmentId },
        parseAs: "blob",
      }),
    );
  }

  /** Transition a cheque status by appending an immutable lifecycle event. */
  transitionCheque(id: string, body: ChequeTransitionInput): Promise<Cheque> {
    return this.read(
      transitionCheque({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Owner-only reverse event from cleared to bounced with a required reason. */
  reverseBounceCheque(
    id: string,
    body: ChequeReverseBounceInput,
  ): Promise<Cheque> {
    return this.read(
      reverseBounceCheque({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Update mutable fields on a drafted or received payment cheque. */
  updateChequeDraft(id: string, body: ChequeDraftUpdateInput): Promise<Cheque> {
    return this.read(
      updateChequeDraft({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Update bounce follow-up note, date, or non-payment certificate attachment. */
  updateChequeFollowUp(id: string, body: ChequeFollowUpInput): Promise<Cheque> {
    return this.read(
      updateChequeFollowUp({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Delete an attachment from a cheque. */
  deleteChequeAttachment(id: string, attachmentId: string): Promise<void> {
    return this.read(
      deleteChequeAttachment({
        client: this.sdkClient,
        path: { id, attachmentId },
      }),
    );
  }

  /** Attach a file (such as a non-payment certificate) to a cheque. */
  addChequeAttachment(
    id: string,
    body: AddChequeAttachmentData["body"],
  ): Promise<ChequeAttachment> {
    return this.read(
      addChequeAttachment({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Request a pre-signed PUT URL for a direct-to-storage cheque attachment upload. */
  presignChequeAttachmentUpload(
    id: string,
    body: PresignAttachmentUploadInput,
  ): Promise<PresignAttachmentUploadResponse> {
    return this.read(
      presignChequeAttachmentUpload({
        client: this.sdkClient,
        path: { id },
        body,
      }),
    );
  }

  /** Complete a pre-signed direct-to-storage cheque attachment upload. */
  completeChequeAttachmentUpload(
    id: string,
    body: CompleteAttachmentUploadInput,
  ): Promise<ChequeAttachment> {
    return this.read(
      completeChequeAttachmentUpload({
        client: this.sdkClient,
        path: { id },
        body,
      }),
    );
  }

  /** Attach a proof-of-payment file (receipt image or PDF) to a payment. */
  addPaymentAttachment(
    id: string,
    body: AddPaymentAttachmentData["body"],
  ): Promise<PaymentAttachment> {
    return this.read(
      addPaymentAttachment({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Update caption, kind, or position of a payment attachment. */
  updatePaymentAttachment(
    id: string,
    attachmentId: string,
    body: AttachmentUpdateInput,
  ): Promise<PaymentAttachment> {
    return this.read(
      updatePaymentAttachment({
        client: this.sdkClient,
        path: { id, attachmentId },
        body,
      }),
    );
  }

  /** Soft-remove an attachment from a payment. */
  deletePaymentAttachment(id: string, attachmentId: string): Promise<void> {
    return this.read(
      deletePaymentAttachment({
        client: this.sdkClient,
        path: { id, attachmentId },
      }),
    );
  }

  /** Download one payment attachment file. */
  async downloadPaymentAttachmentFile(
    id: string,
    attachmentId: string,
  ): Promise<Blob> {
    return this.read(
      downloadPaymentAttachment({
        client: this.sdkClient,
        path: { id, attachmentId },
        parseAs: "blob",
      }),
    );
  }

  /** One M1 finance payment with its bill allocations. */
  getFinancePayment(id: string): Promise<FinancePayment> {
    return this.read(
      getFinancePayment({ client: this.sdkClient, path: { id } }),
    );
  }

  /** Record an M1 payment (standalone, bill-linked, or spread across bills). */
  recordFinancePayment(body: FinancePaymentCreate): Promise<FinancePayment> {
    return this.read(recordFinancePayment({ client: this.sdkClient, body }));
  }

  /** Suggest a FIFO spread across open bills for a counterparty without writing. */
  spreadFinancePayment(body: SpreadPaymentInput): Promise<SpreadPaymentResult> {
    return this.read(spreadFinancePayment({ client: this.sdkClient, body }));
  }

  /** Allocate unallocated prepayment remainder to open bills. */
  allocateFinancePayment(
    id: string,
    body: PaymentAllocateInput,
  ): Promise<FinancePayment> {
    return this.read(
      allocateFinancePayment({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Void one M1 finance payment with a required reason. */
  voidFinancePayment(
    id: string,
    body: VoidExpensePaymentInput,
  ): Promise<FinancePayment> {
    return this.read(
      voidFinancePayment({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** List payslips for a Jalali YYYY-MM period. */
  listPeoplePayslips(
    period: string,
  ): Promise<{ period: string; payslips: Payslip[] }> {
    return this.read(
      listPeoplePayslips({ client: this.sdkClient, query: { period } }),
    );
  }

  /** Generate draft payslips for a Jalali YYYY-MM period. */
  generatePeoplePayslips(period: string): Promise<PayslipGeneration> {
    return this.read(
      generatePeoplePayslips({ client: this.sdkClient, body: { period } }),
    );
  }

  /** Read a single payslip with lines, advance settlement and finance link. */
  getPeoplePayslip(id: string): Promise<PayslipDetail> {
    return this.read(
      getPeoplePayslip({ client: this.sdkClient, path: { id } }),
    );
  }

  /** Update a payslip note with optimistic concurrency. */
  updatePeoplePayslipNote(
    id: string,
    body: { version: number; note?: string | null },
  ): Promise<PayslipDetail> {
    return this.read(
      updatePeoplePayslipNote({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Approve a draft payslip. */
  approvePeoplePayslip(id: string, version: number): Promise<PayslipDetail> {
    return this.read(
      approvePeoplePayslip({
        client: this.sdkClient,
        path: { id },
        body: { version },
      }),
    );
  }

  /** Void a draft or approved payslip with a required reason. */
  voidPeoplePayslip(
    id: string,
    body: { version: number; reason: string },
  ): Promise<PayslipDetail> {
    return this.read(
      voidPeoplePayslip({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Pay an approved payslip from a money account. */
  payPeoplePayslip(
    id: string,
    body: PayPeoplePayslipData["body"],
  ): Promise<PayslipDetail> {
    return this.read(
      payPeoplePayslip({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Reverse (void) the payment of a paid payslip with a required reason. */
  voidPeoplePayslipPayment(
    id: string,
    body: { version: number; reason: string },
  ): Promise<PayslipDetail> {
    return this.read(
      voidPeoplePayslipPayment({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Lookup active parties (names only), optionally filtered by site and engagement_type. */
  lookupParties(query?: LookupPartiesData["query"]): Promise<PartyLookupPage> {
    return this.read(lookupParties({ client: this.sdkClient, query }));
  }

  /** List hourly/daily work logs for a Jalali YYYY-MM period. */
  listPeopleWorkLogs(
    period: string,
  ): Promise<{ period: string; items: WorkLog[] }> {
    return this.read(
      listPeopleWorkLogs({ client: this.sdkClient, query: { period } }),
    );
  }

  /** Record a daily or hourly work log. */
  recordPeopleWorkLog(body: RecordPeopleWorkLogData["body"]): Promise<WorkLog> {
    return this.read(recordPeopleWorkLog({ client: this.sdkClient, body }));
  }

  /** Void a work log with a required reason. */
  voidPeopleWorkLog(id: string, reason: string): Promise<WorkLog> {
    return this.read(
      voidPeopleWorkLog({
        client: this.sdkClient,
        path: { id },
        body: { reason },
      }),
    );
  }

  /** Read unsettled advance balance for the employee linked to a party. */
  getPeopleAdvanceSummary(partyId: string): Promise<PeopleAdvanceSummary> {
    return this.read(
      getPeopleAdvanceSummary({
        client: this.sdkClient,
        query: { party_id: partyId },
      }),
    );
  }

  /** Record a staff advance against a linked employee's party. */
  recordPeopleAdvance(
    body: RecordPeopleAdvanceData["body"],
  ): Promise<PeopleAdvance> {
    return this.read(recordPeopleAdvance({ client: this.sdkClient, body }));
  }

  /** Set or clear (0) the advance settlement on a draft payslip. */
  setPeoplePayslipAdvanceSettlement(
    id: string,
    body: SetPeoplePayslipAdvanceSettlementData["body"],
  ): Promise<PayslipAdvanceSettlement> {
    return this.read(
      setPeoplePayslipAdvanceSettlement({
        client: this.sdkClient,
        path: { id },
        body,
      }),
    );
  }

  /** Read rate in effect and rate history for an engagement. */
  getPeopleEngagementRates(engagementId: string): Promise<{
    rate_in_effect: EngagementRate | null;
    history: EngagementRate[];
  }> {
    return this.read(
      getPeopleEngagementRates({
        client: this.sdkClient,
        query: { engagement_id: engagementId },
      }),
    );
  }

  /** Record a new effective-dated rate for an hourly or daily engagement. */
  recordPeopleEngagementRate(
    body: RecordPeopleEngagementRateData["body"],
  ): Promise<EngagementRate> {
    return this.read(
      recordPeopleEngagementRate({ client: this.sdkClient, body }),
    );
  }
  /** List payout destinations (bank cards / IBANs) for a counterparty party. */
  listPartyPaymentDetails(
    partyId: string,
    includeInactive = false,
  ): Promise<PartyPaymentDetail[]> {
    return this.read(
      listPartyPaymentDetails({
        client: this.sdkClient,
        path: { id: partyId },
        query: includeInactive ? { include_inactive: true } : undefined,
      }),
    );
  }

  /** Fetches the stored expense file; the endpoint needs the bearer token, so it cannot be an <img src>. */
  async downloadTransactionFile(id: string): Promise<Blob> {
    return this.read(
      downloadTransactionFile({
        client: this.sdkClient,
        path: { id },
        parseAs: "blob",
      }),
    );
  }

  /** Close a Jalali fiscal month (ADR-088): postings into it are refused afterwards. */
  closeFiscalPeriod(
    year: number,
    month: number,
  ): Promise<FiscalPeriodCloseResult> {
    return this.read(
      closeFiscalPeriod({ client: this.sdkClient, path: { year, month } }),
    );
  }

  /** Reopen a closed Jalali fiscal month for postings. */
  reopenFiscalPeriod(
    year: number,
    month: number,
  ): Promise<FiscalPeriodReopenResult> {
    return this.read(
      reopenFiscalPeriod({ client: this.sdkClient, path: { year, month } }),
    );
  }

  /** Tip balances at one site: the shared pool and each person's held tips, in minor units. */
  getTipBalances(siteId: string): Promise<TipBalances> {
    return this.read(
      getTipBalances({ client: this.sdkClient, query: { site_id: siteId } }),
    );
  }

  /** List recorded tip payouts, newest first, optionally filtered by site (sales.tips.payout). */
  listTipPayouts(query?: {
    siteId?: string;
    limit?: number;
  }): Promise<TipPayout[]> {
    return this.read(
      listTipPayouts({
        client: this.sdkClient,
        query: {
          site_id: query?.siteId,
          limit: query?.limit,
        },
      }),
    );
  }

  /** Preview a shared tip pool split without posting any payout or Finance entry (sales.tips.payout). */
  previewTipSplit(body: TipSplitPreviewInput): Promise<TipSplitPreview> {
    return this.read(previewTipSplit({ client: this.sdkClient, body }));
  }

  /** Pay held tips out of the tip box (sales.tips.payout). */
  createTipPayout(body: TipPayoutInput): Promise<TipPayout> {
    return this.read(createTipPayout({ client: this.sdkClient, body }));
  }

  /** Day closes of the sites the caller may read (sales.day_close.read). */
  listDayCloses(query: {
    page?: number;
    pageSize?: number;
    siteId?: string;
    from?: string;
    to?: string;
    status?: "open" | "closed";
    search?: string;
  }): Promise<DayClosePage> {
    return this.read(
      listDayCloses({
        client: this.sdkClient,
        query: {
          page: query.page,
          page_size: query.pageSize,
          site_id: query.siteId,
          from: query.from,
          to: query.to,
          status: query.status,
          search: query.search,
        },
      }),
    );
  }

  /** One day close with its lines, tips, cash and tip-box figures, and the closed artifacts. */
  getDayClose(id: string): Promise<DayClose> {
    return this.read(getDayClose({ client: this.sdkClient, path: { id } }));
  }

  /** Creates the open day close for a site and business date (sales.day_close.write). */
  createDayClose(body: CreateDayCloseInput): Promise<DayClose> {
    return this.read(createDayClose({ client: this.sdkClient, body }));
  }

  /** Saves an open day close; `expected_version` guards against a stale edit. */
  updateDayClose(id: string, body: UpdateDayCloseInput): Promise<DayClose> {
    return this.read(
      updateDayClose({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Locks an open day close and posts its entries (sales.day_close.finalize). */
  closeDayClose(id: string, body: CloseDayCloseInput): Promise<DayClose> {
    return this.read(
      closeDayClose({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Reopens a closed day close with a reason and reverses its postings (sales.day_close.reopen). */
  reopenDayClose(id: string, body: ReopenDayCloseInput): Promise<DayClose> {
    return this.read(
      reopenDayClose({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Append-only revision history of one day close. */
  listDayCloseRevisions(id: string): Promise<DayCloseRevision[]> {
    return this.read(
      listDayCloseRevisions({ client: this.sdkClient, path: { id } }),
    );
  }

  /** Unclosed previous-day day closes in the caller's site scope. */
  getDayCloseSummary(): Promise<DayCloseSummary> {
    return this.read(getDayCloseSummary({ client: this.sdkClient }));
  }

  /** Active and inactive sales channels (sales.channels.read). */
  listSalesChannels(includeInactive = false): Promise<SalesChannel[]> {
    return this.read(
      listSalesChannels({
        client: this.sdkClient,
        query: { include_inactive: includeInactive },
      }),
    );
  }

  /** Creates a sales channel (sales.channels.manage). */
  createSalesChannel(body: SalesChannelCreateInput): Promise<SalesChannel> {
    return this.read(
      createSalesChannel({
        client: this.sdkClient,
        body,
      }),
    );
  }

  /** Updates a sales channel (sales.channels.manage). */
  updateSalesChannel(
    id: string,
    body: SalesChannelUpdateInput,
  ): Promise<SalesChannel> {
    return this.read(
      updateSalesChannel({
        client: this.sdkClient,
        path: { id },
        body,
      }),
    );
  }

  /** The closed payment-method catalog. */
  listSalesPaymentMethods(): Promise<SalesPaymentMethod[]> {
    return this.read(listSalesPaymentMethods({ client: this.sdkClient }));
  }

  /** Per-site payment method to money account mappings. */
  listSitePaymentMethodAccounts(
    siteId: string,
  ): Promise<PaymentMethodAccount[]> {
    return this.read(
      listSitePaymentMethodAccounts({
        client: this.sdkClient,
        path: { siteId },
      }),
    );
  }

  /** Replaces the site's payment method mappings (sales.channels.manage or sales.day_close.finalize). */
  replaceSitePaymentMethodAccounts(
    siteId: string,
    body: PutPaymentMethodAccountsInput,
  ): Promise<PaymentMethodAccount[]> {
    return this.read(
      replaceSitePaymentMethodAccounts({
        client: this.sdkClient,
        path: { siteId },
        body,
      }),
    );
  }

  /** List discrepancies for the inbox (discrepancies.read). */
  listDiscrepancies(
    query?: NonNullable<ListDiscrepanciesData["query"]>,
  ): Promise<DiscrepancyPage> {
    return this.read(listDiscrepancies({ client: this.sdkClient, query }));
  }

  /** The signed-in member's own in-app notifications, unread first. */
  listMyNotifications(
    query?: NonNullable<ListMyNotificationsData["query"]>,
  ): Promise<NotificationListResult> {
    return this.read(listMyNotifications({ client: this.sdkClient, query }));
  }

  /** Mark one of the signed-in member's notifications as read. */
  markMyNotificationRead(id: string): Promise<Notification> {
    return this.read(
      markMyNotificationRead({ client: this.sdkClient, path: { id } }),
    );
  }

  /** Mark every unread notification of the signed-in member as read. */
  markAllMyNotificationsRead(): Promise<{ updated: number }> {
    return this.read(markAllMyNotificationsRead({ client: this.sdkClient }));
  }

  /** Summary counts of open discrepancies by module and site (discrepancies.read). */
  getDiscrepanciesSummary(
    query?: NonNullable<GetDiscrepanciesSummaryData["query"]>,
  ): Promise<DiscrepancySummary> {
    return this.read(
      getDiscrepanciesSummary({ client: this.sdkClient, query }),
    );
  }

  /** Active organization members for discrepancy assignee picking and display (discrepancies.read). */
  listDiscrepancyMembers(): Promise<DiscrepancyMemberList> {
    return this.read(listDiscrepancyMembers({ client: this.sdkClient }));
  }

  /** One discrepancy with its source and resulting ref summaries (discrepancies.read). */
  getDiscrepancy(id: string): Promise<Discrepancy> {
    return this.read(getDiscrepancy({ client: this.sdkClient, path: { id } }));
  }

  /** Assignee, assigned role and due date of an open discrepancy (discrepancies.resolve). */
  updateDiscrepancy(
    id: string,
    body: DiscrepancyUpdateInput,
  ): Promise<Discrepancy> {
    return this.read(
      updateDiscrepancy({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Append-only history entries of a discrepancy (discrepancies.read). */
  listDiscrepancyHistory(id: string): Promise<DiscrepancyHistoryList> {
    return this.read(
      listDiscrepancyHistory({ client: this.sdkClient, path: { id } }),
    );
  }

  /** Resolve an open discrepancy (discrepancies.resolve). */
  resolveDiscrepancy(
    id: string,
    body: DiscrepancyResolveInput,
  ): Promise<Discrepancy> {
    return this.read(
      resolveDiscrepancy({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Dismiss an open discrepancy with a reason (discrepancies.resolve). */
  dismissDiscrepancy(
    id: string,
    body: DiscrepancyDismissInput,
  ): Promise<Discrepancy> {
    return this.read(
      dismissDiscrepancy({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Reassign an open discrepancy to another role or member (discrepancies.resolve). */
  reassignDiscrepancy(
    id: string,
    body: DiscrepancyReassignInput,
  ): Promise<Discrepancy> {
    return this.read(
      reassignDiscrepancy({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Submit an access request for the signed-in member. */
  createMyAccessRequest(input: AccessRequestInput): Promise<AccessRequest> {
    return this.read(
      createMyAccessRequest({ client: this.sdkClient, body: input }),
    );
  }

  /** Pending/resolved access requests for managers (iam.assignments.manage). */
  listIamAccessRequests(
    query?: ListIamAccessRequestsData["query"],
  ): Promise<AccessRequestPage> {
    return this.read(listIamAccessRequests({ client: this.sdkClient, query }));
  }

  /** Approve or dismiss an access request (iam.assignments.manage). */
  resolveIamAccessRequest(
    id: string,
    input: AccessRequestResolveInput,
  ): Promise<AccessRequest> {
    return this.read(
      resolveIamAccessRequest({
        client: this.sdkClient,
        path: { id },
        body: input,
      }),
    );
  }

  /** List supplier/item unit conversions (discrepancies.read or inventory.catalog.read). */
  listUnitConversions(query?: {
    supplier_party_id?: string;
    item_id?: string;
  }): Promise<{ items: SupplierUnitConversion[] }> {
    return this.read(
      this.sdkClient.get({
        url: "/api/v1/discrepancies/unit-conversions",
        query,
      }),
    ) as Promise<{ items: SupplierUnitConversion[] }>;
  }

  /** Create or update a supplier/item unit conversion (inventory.catalog.manage). */
  upsertUnitConversion(
    body: UpsertUnitConversionInput,
  ): Promise<SupplierUnitConversion> {
    return this.read(
      this.sdkClient.put({
        url: "/api/v1/discrepancies/unit-conversions",
        body,
      }),
    ) as Promise<SupplierUnitConversion>;
  }

  /** Delete a supplier/item unit conversion (inventory.catalog.manage). */
  async deleteUnitConversion(id: string): Promise<void> {
    await this.read(
      this.sdkClient.delete({
        url: `/api/v1/discrepancies/unit-conversions/${encodeURIComponent(id)}`,
      }),
    );
  }

  /** Get the discrepancy tolerance rule for an item or category (discrepancies.read or inventory.catalog.read). */
  getTolerance(query: {
    target_type: "item" | "category";
    target_id: string;
  }): Promise<{ tolerance: DiscrepancyTolerance | null }> {
    return this.read(
      this.sdkClient.get({
        url: "/api/v1/discrepancies/tolerances",
        query,
      }),
    ) as Promise<{ tolerance: DiscrepancyTolerance | null }>;
  }

  /** Create or update a discrepancy tolerance rule for an item or category (inventory.catalog.manage). */
  upsertTolerance(body: UpsertToleranceInput): Promise<DiscrepancyTolerance> {
    return this.read(
      this.sdkClient.put({
        url: "/api/v1/discrepancies/tolerances",
        body,
      }),
    ) as Promise<DiscrepancyTolerance>;
  }

  /** List import batches in the sites the caller may read (imports.read). */
  listImportBatches(
    query?: ListImportBatchesData["query"],
  ): Promise<ListImportBatchesResponses[200]> {
    return this.read(listImportBatches({ client: this.sdkClient, query }));
  }

  /** Read one import batch with its staged lines (imports.read). */
  getImportBatch(id: string): Promise<ImportBatch> {
    return this.read(getImportBatch({ client: this.sdkClient, path: { id } }));
  }

  /** Review one pending import line: accept_as_draft, match, or skip (imports.review). */
  reviewImportLine(
    id: string,
    lineId: string,
    body: ImportLineReview,
  ): Promise<ImportLine> {
    return this.read(
      reviewImportLine({
        client: this.sdkClient,
        path: { id, line_id: lineId },
        body,
      }),
    );
  }

  /** Upload a bank statement CSV/TSV for one money account (imports.review). */
  importBankStatement(
    body: ImportBankStatementInput,
  ): Promise<ImportBatchResult> {
    return this.read(
      this.sdkClient.post({
        security: [{ scheme: "bearer", type: "http" }],
        url: "/api/v1/imports/bank-statements",
        body,
        headers: { "Content-Type": "application/json" },
      }) as OperationResult<ImportBatchResult>,
    );
  }

  /** List asset classes (assets.read). */
  listAssetClasses(includeInactive = false): Promise<AssetClass[]> {
    return this.read(
      listAssetClasses({
        client: this.sdkClient,
        query: includeInactive ? { include_inactive: true } : undefined,
      }),
    );
  }

  /** Create an asset class (assets.classes.manage). */
  createAssetClass(body: AssetClassInput): Promise<AssetClass> {
    return this.read(createAssetClass({ client: this.sdkClient, body }));
  }

  /** Read one asset class (assets.read). */
  getAssetClass(id: string): Promise<AssetClass> {
    return this.read(getAssetClass({ client: this.sdkClient, path: { id } }));
  }

  /** Partially update an asset class (assets.classes.manage). Explicit null clears nullable fields. */
  updateAssetClass(
    id: string,
    body: Omit<
      AssetClassPatch,
      "useful_life_months" | "residual_percent" | "service_interval_days"
    > & {
      useful_life_months?: number | null;
      residual_percent?: number | null;
      service_interval_days?: number | null;
    },
  ): Promise<AssetClass> {
    return this.read(
      updateAssetClass({
        client: this.sdkClient,
        path: { id },
        body: body as AssetClassPatch,
      }),
    );
  }

  /** List assets in permitted sites (assets.read). */
  listAssets(query?: ListAssetsData["query"]): Promise<AssetPage> {
    return this.read(listAssets({ client: this.sdkClient, query }));
  }

  /** Register an asset manually (assets.write; cost requires assets.cost.read). */
  createAsset(body: AssetCreateInput): Promise<Asset> {
    return this.read(createAsset({ client: this.sdkClient, body }));
  }

  /** Resolve a scanned tag code to its asset (assets.read). */
  scanAsset(code: string): Promise<Asset> {
    return this.read(scanAsset({ client: this.sdkClient, query: { code } }));
  }

  /** Read one asset with qr_payload (assets.read). */
  getAsset(id: string): Promise<Asset> {
    return this.read(getAsset({ client: this.sdkClient, path: { id } }));
  }

  /** Update asset details (assets.write; cost requires assets.cost.read). */
  updateAsset(
    id: string,
    body: Omit<
      AssetPatch,
      | "brand"
      | "model"
      | "serial"
      | "cost_minor_units"
      | "warranty_until"
      | "insured_until"
      | "insurance_ref"
      | "notes"
    > & {
      brand?: string | null;
      model?: string | null;
      serial?: string | null;
      cost_minor_units?: number | null;
      warranty_until?: string | null;
      insured_until?: string | null;
      insurance_ref?: string | null;
      notes?: string | null;
    },
  ): Promise<Asset> {
    return this.read(
      updateAsset({
        client: this.sdkClient,
        path: { id },
        body: body as AssetPatch,
      }),
    );
  }

  /** Move an asset, change its location or assign a custodian (assets.move). */
  moveAsset(
    id: string,
    body: Omit<AssetMoveInput, "location_label" | "custodian_party_id"> & {
      location_label?: string | null;
      custodian_party_id?: string | null;
    },
  ): Promise<Asset> {
    return this.read(
      moveAsset({
        client: this.sdkClient,
        path: { id },
        body: body as AssetMoveInput,
      }),
    );
  }

  /** Change asset status or dispose (assets.write; disposed requires assets.dispose). */
  changeAssetStatus(id: string, body: AssetStatusInput): Promise<Asset> {
    return this.read(
      changeAssetStatus({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** List bill lines linked to an asset (assets.read). */
  listAssetLinks(id: string): Promise<{ items: AssetLink[] }> {
    return this.read(listAssetLinks({ client: this.sdkClient, path: { id } }));
  }

  /** List append-only events of an asset (assets.history.read). */
  listAssetEvents(id: string): Promise<AssetEvent[]> {
    return this.read(listAssetEvents({ client: this.sdkClient, path: { id } }));
  }

  /** List revisions of an asset (assets.history.read). */
  listAssetRevisions(id: string): Promise<AssetRevision[]> {
    return this.read(
      listAssetRevisions({ client: this.sdkClient, path: { id } }),
    );
  }

  /** List bill-driven asset drafts (assets.read). */
  listAssetDrafts(): Promise<{ items: AssetDraft[] }> {
    return this.read(listAssetDrafts({ client: this.sdkClient }));
  }

  /** Complete an open draft into an asset (assets.write). */
  completeAssetDraft(
    id: string,
    body: CompleteAssetDraftInput,
  ): Promise<Asset> {
    return this.read(
      completeAssetDraft({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Dismiss an open draft (assets.write). */
  dismissAssetDraft(id: string): Promise<AssetDraft> {
    return this.read(
      dismissAssetDraft({ client: this.sdkClient, path: { id } }),
    );
  }

  /** List upcoming warranty and service reminders (assets.read). */
  listAssetReminders(withinDays?: number): Promise<{ items: AssetReminder[] }> {
    return this.read(
      listAssetReminders({
        client: this.sdkClient,
        query:
          withinDays !== undefined ? { within_days: withinDays } : undefined,
      }),
    );
  }

  /** List physical asset counts (assets.read). */
  listAssetCounts(siteId?: string): Promise<AssetCount[]> {
    return this.read(
      listAssetCounts({
        client: this.sdkClient,
        query: siteId ? { site_id: siteId } : undefined,
      }),
    );
  }

  /** Open a physical count for a site (assets.counts.manage). */
  openAssetCount(siteId: string): Promise<AssetCountView> {
    return this.read(
      openAssetCount({ client: this.sdkClient, body: { site_id: siteId } }),
    );
  }

  /** Read one physical count with its lines (assets.read). */
  getAssetCount(id: string): Promise<AssetCountView> {
    return this.read(getAssetCount({ client: this.sdkClient, path: { id } }));
  }

  /** Record or update a count line on an open count (assets.counts.manage). */
  recordAssetCountLine(
    id: string,
    body: AssetCountLineInput,
  ): Promise<AssetCountView> {
    return this.read(
      recordAssetCountLine({ client: this.sdkClient, path: { id }, body }),
    );
  }

  /** Close an open physical count (assets.counts.manage). */
  closeAssetCount(id: string): Promise<AssetCountCloseView> {
    return this.read(closeAssetCount({ client: this.sdkClient, path: { id } }));
  }

  private async uploadAttachmentWithPresignFallback(
    id: string,
    body: AttachmentMultipartInput,
    presign: (
      id: string,
      input: PresignAttachmentUploadInput,
    ) => Promise<PresignAttachmentUploadResponse>,
    complete: (
      id: string,
      input: CompleteAttachmentUploadInput,
    ) => Promise<Attachment>,
    multipart: () => Promise<Attachment>,
  ): Promise<Attachment> {
    const mediaType = body.file.type;
    if (
      mediaType !== "image/jpeg" &&
      mediaType !== "image/png" &&
      mediaType !== "application/pdf"
    ) {
      return multipart();
    }
    const sha256 = body.sha256 ?? (await computeBlobSha256Hex(body.file));
    if (!sha256) {
      return multipart();
    }

    let ticket: PresignAttachmentUploadResponse;
    try {
      ticket = await presign(id, {
        filename:
          typeof File !== "undefined" && body.file instanceof File
            ? body.file.name
            : "attachment",
        media_type: mediaType,
        size_bytes: body.file.size,
        sha256,
        ...(body.kind !== undefined ? { kind: body.kind } : {}),
        ...(body.caption !== undefined ? { caption: body.caption } : {}),
        ...(body.position !== undefined ? { position: body.position } : {}),
        ...(body.operation_id !== undefined
          ? { operation_id: body.operation_id }
          : {}),
        ...(body.attachment_id !== undefined
          ? { attachment_id: body.attachment_id }
          : {}),
      });
    } catch (error) {
      if (
        error instanceof OpsApiError &&
        (error.status === 501 || error.status === 404)
      ) {
        return multipart();
      }
      throw error;
    }

    let putRes: Response;
    try {
      putRes = await globalThis.fetch(ticket.put_url, {
        method: "PUT",
        headers: ticket.headers,
        body: body.file,
        signal:
          typeof AbortSignal !== "undefined" &&
          typeof AbortSignal.timeout === "function"
            ? AbortSignal.timeout(60_000)
            : undefined,
      });
    } catch (error) {
      if (body.file.size <= 4 * 1024 * 1024) {
        return multipart();
      }
      throw error;
    }
    if (!putRes.ok) {
      throw new OpsApiError("Direct storage upload failed", putRes.status);
    }

    return complete(id, {
      upload_id: ticket.upload_id,
      attempt_token: ticket.attempt_token,
      ...(body.kind !== undefined ? { kind: body.kind } : {}),
      ...(body.caption !== undefined ? { caption: body.caption } : {}),
      ...(body.position !== undefined ? { position: body.position } : {}),
    });
  }

  private async read<T>(operation: OperationResult<T>): Promise<T> {
    const result = await operation;
    if (result.error !== undefined) {
      throw await this.error(result.response, result.error);
    }
    return result.data as T;
  }

  private async error(
    response?: Response,
    apiError?: unknown,
  ): Promise<OpsApiError> {
    let message = `Inventory request failed (${response?.status ?? "unknown"})`;
    let requestId = response?.headers.get("X-Request-ID") ?? undefined;
    // The generated client has already consumed the response body.
    const parsed = parseApiErrorBody(apiError);
    if (parsed.message) message = parsed.message;
    if (parsed.requestId) requestId = parsed.requestId;
    return new OpsApiError(
      message,
      response?.status ?? 0,
      requestId,
      parsed.code,
      parsed.details,
      parsed.reason,
      parsed.missingPermission,
      parsed.fixableBy,
      parsed.limitMinorUnits,
      parsed.module,
    );
  }
}

async function computeBlobSha256Hex(blob: Blob): Promise<string | null> {
  if (
    typeof globalThis.crypto === "undefined" ||
    !globalThis.crypto.subtle ||
    typeof blob.arrayBuffer !== "function"
  ) {
    return null;
  }
  const digest = await globalThis.crypto.subtle.digest(
    "SHA-256",
    await blob.arrayBuffer(),
  );
  return Array.from(new Uint8Array(digest), (b) =>
    b.toString(16).padStart(2, "0"),
  ).join("");
}
