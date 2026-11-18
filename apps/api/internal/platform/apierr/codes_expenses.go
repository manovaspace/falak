package apierr

// Expense codes. Each is prefixed with its expenses entity so it cannot clash
// with another module's codes.
const (
	ExpenseNotFound                 Code = "expense_not_found"
	ExpenseRevisionNotFound         Code = "expense_revision_not_found"
	ExpenseVersionConflict          Code = "expense_version_conflict"
	ExpenseFileNotFound             Code = "expense_file_not_found"
	ExpenseCategoryIDRequired       Code = "expense_category_id_required"
	ExpenseInvalidTitle             Code = "expense_invalid_title"
	ExpenseInvalidNotes             Code = "expense_invalid_notes"
	ExpenseInvalidCategoryID        Code = "expense_invalid_category_id"
	ExpenseInvalidExtras            Code = "expense_invalid_extras"
	ExpenseInvalidLines             Code = "expense_invalid_lines"
	ExpenseInvalidPayerAccountID    Code = "expense_invalid_payer_account_id"
	ExpenseInvalidReceiverID        Code = "expense_invalid_receiver_id"
	ExpenseLinesDisabled            Code = "expense_lines_disabled"
	ExpenseLineInvalid              Code = "expense_line_invalid"
	ExpenseLineItemUnavailable      Code = "expense_line_item_unavailable"
	ExpenseFieldConfigInvalid       Code = "expense_field_config_invalid"
	ExpenseTotalBelowPaid           Code = "expense_total_below_paid"
	ExpenseCategoryExists           Code = "expense_category_exists"
	ExpenseCategoryNotFound         Code = "expense_category_not_found"
	ExpenseCategoryUnavailable      Code = "expense_category_unavailable"
	PaymentNotFound                 Code = "payment_not_found"
	PaymentAlreadyVoided            Code = "payment_already_voided"
	PaymentIdempotencyKeyConflict   Code = "payment_idempotency_key_conflict"
	PaymentExceedsRemaining         Code = "payment_exceeds_remaining"
	PaymentExceedsExpenseTotal      Code = "payment_exceeds_expense_total"
	PaymentInvalidMethod            Code = "payment_invalid_method"
	PaymentInvalidReference         Code = "payment_invalid_reference"
	PaymentInvalidNote              Code = "payment_invalid_note"
	PaymentInvalidIdempotencyKey    Code = "payment_invalid_idempotency_key"
	PaymentActorRequired            Code = "payment_actor_required"
	PaymentPayerAccountRequired     Code = "payment_payer_account_required"
	BankAccountNotFound             Code = "bank_account_not_found"
	BankAccountFieldsRequired       Code = "bank_account_fields_required"
	BankAccountInvalidHolderSubject Code = "bank_account_invalid_holder_subject"
	BankAccountInvalidAccountRef    Code = "bank_account_invalid_account_ref"
	BankAccountUnavailable          Code = "bank_account_unavailable"
	ReceiverNotFound                Code = "receiver_not_found"
	ReceiverFieldsRequired          Code = "receiver_fields_required"
	ReceiverInvalidDescription      Code = "receiver_invalid_description"
	ReceiverInvalidPhone            Code = "receiver_invalid_phone"
	ReceiverUnavailable             Code = "receiver_unavailable"
)

// expensesCodes holds codes owned by the expenses module.
var expensesCodes = []Code{
	ExpenseNotFound,
	ExpenseRevisionNotFound,
	ExpenseVersionConflict,
	ExpenseFileNotFound,
	ExpenseCategoryIDRequired,
	ExpenseInvalidTitle,
	ExpenseInvalidNotes,
	ExpenseInvalidCategoryID,
	ExpenseInvalidExtras,
	ExpenseInvalidLines,
	ExpenseInvalidPayerAccountID,
	ExpenseInvalidReceiverID,
	ExpenseLinesDisabled,
	ExpenseLineInvalid,
	ExpenseLineItemUnavailable,
	ExpenseFieldConfigInvalid,
	ExpenseTotalBelowPaid,
	ExpenseCategoryExists,
	ExpenseCategoryNotFound,
	ExpenseCategoryUnavailable,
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
	PaymentPayerAccountRequired,
	BankAccountNotFound,
	BankAccountFieldsRequired,
	BankAccountInvalidHolderSubject,
	BankAccountInvalidAccountRef,
	BankAccountUnavailable,
	ReceiverNotFound,
	ReceiverFieldsRequired,
	ReceiverInvalidDescription,
	ReceiverInvalidPhone,
	ReceiverUnavailable,
}
