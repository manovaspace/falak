package apierr

// Expense codes. Each is prefixed with its expenses entity so it cannot clash
// with another module's codes.
const (
	ExpenseNotFound                       Code = "expense_not_found"
	ExpenseRevisionNotFound               Code = "expense_revision_not_found"
	ExpenseVersionConflict                Code = "expense_version_conflict"
	ExpenseVoided                         Code = "expense_voided"
	ExpenseHasActivePayments              Code = "expense_has_active_payments"
	PayrollEntryManaged                   Code = "payroll_entry_managed"
	PayrollCategoryMissing                Code = "payroll_category_missing"
	ExpenseReceiveLinked                  Code = "expense_receive_linked"
	ExpenseReceiveNotCorrectable          Code = "expense_receive_not_correctable"
	ReceiptNotFound                       Code = "receipt_not_found"
	ReceiptAlreadyLinked                  Code = "receipt_already_linked"
	ReceiptVoided                         Code = "receipt_voided"
	ReceiptItemMismatch                   Code = "receipt_item_mismatch"
	ReceiptLinkNotFound                   Code = "receipt_link_not_found"
	ExpenseFileNotFound                   Code = "expense_file_not_found"
	AttachmentNotFound                    Code = "attachment_not_found"
	AttachmentLimitReached                Code = "attachment_limit_reached"
	AttachmentChecksumMismatch            Code = "attachment_checksum_mismatch"
	ExpenseCategoryIDRequired             Code = "expense_category_id_required"
	ExpenseInvalidTitle                   Code = "expense_invalid_title"
	ExpenseInvalidNotes                   Code = "expense_invalid_notes"
	ExpenseInvalidCategoryID              Code = "expense_invalid_category_id"
	ExpenseInvalidExtras                  Code = "expense_invalid_extras"
	ExpenseInvalidLines                   Code = "expense_invalid_lines"
	ExpenseInvalidAccountID               Code = "expense_invalid_account_id"
	ExpenseInvalidProviderID              Code = "expense_invalid_provider_id"
	ExpenseLinesDisabled                  Code = "expense_lines_disabled"
	ExpenseLineInvalid                    Code = "expense_line_invalid"
	ExpenseLineItemUnavailable            Code = "expense_line_item_unavailable"
	ExpenseFieldConfigInvalid             Code = "expense_field_config_invalid"
	ExpenseTotalBelowPaid                 Code = "expense_total_below_paid"
	ExpenseCategoryExists                 Code = "expense_category_exists"
	ExpenseCategoryNotFound               Code = "expense_category_not_found"
	ExpenseCategoryUnavailable            Code = "expense_category_unavailable"
	ExpenseCategoryInvalidNature          Code = "expense_category_invalid_nature"
	ExpenseCategoryNatureLocked           Code = "expense_category_nature_locked"
	ExpenseCategoryInvalidParent          Code = "expense_category_invalid_parent"
	ExpenseCategoryMaxDepth               Code = "expense_category_max_depth"
	ExpenseCategoryInvalidStandardCode    Code = "expense_category_invalid_standard_code"
	ExpenseCategoryInvalidFieldToggles    Code = "expense_category_invalid_field_toggles"
	ExpenseCoreFieldRequired              Code = "expense_core_field_required"
	ExpenseCoreFieldHidden                Code = "expense_core_field_hidden"
	EntryUseTransfers                     Code = "entry_use_transfers"
	EntryTypeNotAllowed                   Code = "entry_type_not_allowed"
	EntryTransferInvalid                  Code = "entry_transfer_invalid"
	EntryAllocationInvalid                Code = "entry_allocation_invalid"
	EntryTypeImmutable                    Code = "entry_type_immutable"
	EntryOwnerPartyRequired               Code = "entry_owner_party_required"
	DuplicateReferenceNo                  Code = "duplicate_reference_no"
	ExpenseInvalidReferenceNo             Code = "expense_invalid_reference_no"
	ExpenseInstallmentsInvalid            Code = "expense_installments_invalid"
	CreditAllocationExists                Code = "credit_allocation_exists"
	CreditAllocationExceedsRemaining      Code = "credit_allocation_exceeds_remaining"
	CreditAllocationInvalid               Code = "credit_allocation_invalid"
	PaymentNotFound                       Code = "payment_not_found"
	PaymentAlreadyVoided                  Code = "payment_already_voided"
	PaymentIdempotencyKeyConflict         Code = "payment_idempotency_key_conflict"
	PaymentExceedsRemaining               Code = "payment_exceeds_remaining"
	PaymentExceedsExpenseTotal            Code = "payment_exceeds_expense_total"
	PaymentInvalidMethod                  Code = "payment_invalid_method"
	PaymentInvalidReference               Code = "payment_invalid_reference"
	PaymentInvalidNote                    Code = "payment_invalid_note"
	PaymentInvalidIdempotencyKey          Code = "payment_invalid_idempotency_key"
	PaymentActorRequired                  Code = "payment_actor_required"
	PaymentAccountRequired                Code = "payment_account_required"
	PaymentHasOtherAllocations            Code = "payment_has_other_allocations"
	PaymentInvalidDetail                  Code = "payment_invalid_detail"
	PaymentInvalidDirection               Code = "payment_invalid_direction"
	PaymentAllocationInvalid              Code = "payment_allocation_invalid"
	PaymentPrepaymentRequiresCounterparty Code = "payment_prepayment_requires_counterparty"
	AccountNotFound                       Code = "account_not_found"
	AccountFieldsRequired                 Code = "account_fields_required"
	AccountInvalidHolderSubject           Code = "account_invalid_holder_subject"
	AccountInvalidAccountRef              Code = "account_invalid_account_ref"
	AccountUnavailable                    Code = "account_unavailable"
	MoneyAccountNotFound                  Code = "money_account_not_found"
	MoneyAccountInvalidKind               Code = "money_account_invalid_kind"
	MoneyAccountInvalidCurrency           Code = "money_account_invalid_currency"
	MoneyAccountKindLocked                Code = "money_account_kind_locked"
	MoneyAccountCurrencyLocked            Code = "money_account_currency_locked"
	MoneyAccountSiteRequired              Code = "money_account_site_required"
	MoneyAccountHolderPartyRequired       Code = "money_account_holder_party_required"
	MoneyAccountTipBoxInvalid             Code = "money_account_tip_box_invalid"
	MoneyAccountTipBoxExists              Code = "money_account_tip_box_exists"
	MoneyAccountTipBoxReconcileForbidden  Code = "money_account_tip_box_reconcile_forbidden"
	MoneyAccountInvalidField              Code = "money_account_invalid_field"
	ProviderNotFound                      Code = "provider_not_found"
	ProviderFieldsRequired                Code = "provider_fields_required"
	ProviderInvalidDescription            Code = "provider_invalid_description"
	ProviderInvalidPhone                  Code = "provider_invalid_phone"
	ProviderNameTaken                     Code = "provider_name_taken"
	ProviderUnavailable                   Code = "provider_unavailable"
	ValuationUnitNotFound                 Code = "valuation_unit_not_found"
	UnitNotSupported                      Code = "unit_not_supported"
	ValuationRateInvalid                  Code = "valuation_rate_invalid"
	ChequeNotFound                        Code = "cheque_not_found"
	ChequeDuplicateSayadID                Code = "cheque_duplicate_sayad_id"
	ChequeInvalidSayadID                  Code = "cheque_invalid_sayad_id"
	ChequeSayadIDRequired                 Code = "cheque_sayad_id_required"
	ChequeInvalidDirection                Code = "cheque_invalid_direction"
	ChequeInvalidPurpose                  Code = "cheque_invalid_purpose"
	ChequeInvalidStatus                   Code = "cheque_invalid_status"
	ChequeInvalidTransition               Code = "cheque_invalid_transition"
	ChequeInvalidTransitionKind           Code = "cheque_invalid_transition_kind"
	ChequeInvalidDates                    Code = "cheque_invalid_dates"
	ChequeOwnerRequired                   Code = "cheque_owner_required"
	ChequeBankFeeCategoryNotFound         Code = "cheque_bank_fee_category_not_found"
	ChequeCertificateAttachmentInvalid    Code = "cheque_certificate_attachment_invalid"
	ChequeAlreadyLinkedToPayment          Code = "cheque_already_linked_to_payment"
	ChequeBookNotFound                    Code = "cheque_book_not_found"
	ChequeBookSerialOverlap               Code = "cheque_book_serial_overlap"
	ChequeBookClosed                      Code = "cheque_book_closed"
	ChequeBookInvalidStatus               Code = "cheque_book_invalid_status"
	ChequeBookInvalidTransition           Code = "cheque_book_invalid_transition"
	GuaranteeNotFound                     Code = "guarantee_not_found"
	GuaranteeInvalidReason                Code = "guarantee_invalid_reason"
	GuaranteeInvalidStatus                Code = "guarantee_invalid_status"
)

// expensesCodes holds codes owned by the expenses module.
var expensesCodes = []Code{
	ExpenseNotFound,
	ExpenseRevisionNotFound,
	ExpenseVersionConflict,
	ExpenseVoided,
	ExpenseHasActivePayments,
	PayrollEntryManaged,
	PayrollCategoryMissing,
	ExpenseReceiveLinked,
	ExpenseReceiveNotCorrectable,
	ReceiptNotFound,
	ReceiptAlreadyLinked,
	ReceiptVoided,
	ReceiptItemMismatch,
	ReceiptLinkNotFound,
	ExpenseFileNotFound,
	AttachmentNotFound,
	AttachmentLimitReached,
	AttachmentChecksumMismatch,
	ExpenseCategoryIDRequired,
	ExpenseInvalidTitle,
	ExpenseInvalidNotes,
	ExpenseInvalidCategoryID,
	ExpenseInvalidExtras,
	ExpenseInvalidLines,
	ExpenseInvalidAccountID,
	ExpenseInvalidProviderID,
	ExpenseLinesDisabled,
	ExpenseLineInvalid,
	ExpenseLineItemUnavailable,
	ExpenseFieldConfigInvalid,
	ExpenseTotalBelowPaid,
	ExpenseCategoryExists,
	ExpenseCategoryNotFound,
	ExpenseCategoryUnavailable,
	ExpenseCategoryInvalidNature,
	ExpenseCategoryNatureLocked,
	ExpenseCategoryInvalidParent,
	ExpenseCategoryMaxDepth,
	ExpenseCategoryInvalidStandardCode,
	ExpenseCategoryInvalidFieldToggles,
	ExpenseCoreFieldRequired,
	ExpenseCoreFieldHidden,
	EntryUseTransfers,
	EntryTypeNotAllowed,
	EntryTransferInvalid,
	EntryAllocationInvalid,
	EntryTypeImmutable,
	EntryOwnerPartyRequired,
	DuplicateReferenceNo,
	ExpenseInvalidReferenceNo,
	ExpenseInstallmentsInvalid,
	CreditAllocationExists,
	CreditAllocationExceedsRemaining,
	CreditAllocationInvalid,
	PaymentNotFound,
	PaymentAlreadyVoided,
	PaymentIdempotencyKeyConflict,
	PaymentExceedsRemaining,
	PaymentExceedsExpenseTotal,
	PaymentInvalidMethod,
	PaymentInvalidReference,
	PaymentInvalidNote,
	PaymentInvalidIdempotencyKey,
	PaymentActorRequired,
	PaymentAccountRequired,
	PaymentHasOtherAllocations,
	PaymentInvalidDetail,
	PaymentInvalidDirection,
	PaymentAllocationInvalid,
	PaymentPrepaymentRequiresCounterparty,
	AccountNotFound,
	AccountFieldsRequired,
	AccountInvalidHolderSubject,
	AccountInvalidAccountRef,
	AccountUnavailable,
	MoneyAccountNotFound,
	MoneyAccountInvalidKind,
	MoneyAccountInvalidCurrency,
	MoneyAccountKindLocked,
	MoneyAccountCurrencyLocked,
	MoneyAccountSiteRequired,
	MoneyAccountHolderPartyRequired,
	MoneyAccountTipBoxInvalid,
	MoneyAccountTipBoxExists,
	MoneyAccountTipBoxReconcileForbidden,
	MoneyAccountInvalidField,
	ProviderNotFound,
	ProviderFieldsRequired,
	ProviderInvalidDescription,
	ProviderInvalidPhone,
	ProviderNameTaken,
	ProviderUnavailable,
	ValuationUnitNotFound,
	UnitNotSupported,
	ValuationRateInvalid,
	ChequeNotFound,
	ChequeDuplicateSayadID,
	ChequeInvalidSayadID,
	ChequeSayadIDRequired,
	ChequeInvalidDirection,
	ChequeInvalidPurpose,
	ChequeInvalidStatus,
	ChequeInvalidTransition,
	ChequeInvalidTransitionKind,
	ChequeInvalidDates,
	ChequeOwnerRequired,
	ChequeBankFeeCategoryNotFound,
	ChequeAlreadyLinkedToPayment,
	ChequeCertificateAttachmentInvalid,
	ChequeBookNotFound,
	ChequeBookSerialOverlap,
	ChequeBookClosed,
	ChequeBookInvalidStatus,
	ChequeBookInvalidTransition,
	GuaranteeNotFound,
	GuaranteeInvalidReason,
	GuaranteeInvalidStatus,
}
