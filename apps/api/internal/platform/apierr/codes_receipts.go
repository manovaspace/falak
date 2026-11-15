package apierr

// Receipt codes. Each is prefixed with its receipts entity so it cannot clash
// with another module's codes.
const (
	ReceiptNotFound                 Code = "receipt_not_found"
	ReceiptFileNotFound             Code = "receipt_file_not_found"
	ReceiptCategoryIDRequired       Code = "receipt_category_id_required"
	ReceiptInvalidTitle             Code = "receipt_invalid_title"
	ReceiptInvalidNotes             Code = "receipt_invalid_notes"
	ReceiptInvalidCategoryID        Code = "receipt_invalid_category_id"
	ReceiptInvalidExtras            Code = "receipt_invalid_extras"
	ReceiptInvalidLines             Code = "receipt_invalid_lines"
	ReceiptInvalidPayerAccountID    Code = "receipt_invalid_payer_account_id"
	ReceiptInvalidReceiverID        Code = "receipt_invalid_receiver_id"
	ReceiptOptionalFieldUnknown     Code = "receipt_optional_field_unknown"
	ReceiptOptionalFieldRequired    Code = "receipt_optional_field_required"
	ReceiptOptionalFieldInvalid     Code = "receipt_optional_field_invalid"
	ReceiptLinesDisabled            Code = "receipt_lines_disabled"
	ReceiptLineInvalid              Code = "receipt_line_invalid"
	ReceiptLineItemUnavailable      Code = "receipt_line_item_unavailable"
	ReceiptFieldConfigInvalid       Code = "receipt_field_config_invalid"
	ReceiptTotalBelowPaid           Code = "receipt_total_below_paid"
	ReceiptCategoryExists           Code = "receipt_category_exists"
	ReceiptCategoryNotFound         Code = "receipt_category_not_found"
	ReceiptCategoryUnavailable      Code = "receipt_category_unavailable"
	PaymentNotFound                 Code = "payment_not_found"
	PaymentAlreadyVoided            Code = "payment_already_voided"
	PaymentIdempotencyKeyConflict   Code = "payment_idempotency_key_conflict"
	PaymentExceedsRemaining         Code = "payment_exceeds_remaining"
	PaymentExceedsReceiptTotal      Code = "payment_exceeds_receipt_total"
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

// receiptsCodes holds codes owned by the receipts module.
var receiptsCodes = []Code{
	ReceiptNotFound,
	ReceiptFileNotFound,
	ReceiptCategoryIDRequired,
	ReceiptInvalidTitle,
	ReceiptInvalidNotes,
	ReceiptInvalidCategoryID,
	ReceiptInvalidExtras,
	ReceiptInvalidLines,
	ReceiptInvalidPayerAccountID,
	ReceiptInvalidReceiverID,
	ReceiptOptionalFieldUnknown,
	ReceiptOptionalFieldRequired,
	ReceiptOptionalFieldInvalid,
	ReceiptLinesDisabled,
	ReceiptLineInvalid,
	ReceiptLineItemUnavailable,
	ReceiptFieldConfigInvalid,
	ReceiptTotalBelowPaid,
	ReceiptCategoryExists,
	ReceiptCategoryNotFound,
	ReceiptCategoryUnavailable,
	PaymentNotFound,
	PaymentAlreadyVoided,
	PaymentIdempotencyKeyConflict,
	PaymentExceedsRemaining,
	PaymentExceedsReceiptTotal,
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
