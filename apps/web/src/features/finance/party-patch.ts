import type {
  FinanceAccount,
  FinanceAccountInput,
  FinanceAccountPatch,
} from "../../lib/data/finance-accounts";
import type {
  Provider,
  ProviderInput,
  ProviderPatch,
} from "../../lib/data/providers";

/**
 * The fields of an account edit that differ from the saved account. Empty
 * optional text is sent as an empty string, which the hook stores as cleared.
 */
export function financeAccountPatch(
  current: FinanceAccount,
  input: FinanceAccountInput,
): FinanceAccountPatch {
  const patch: FinanceAccountPatch = {};
  const holderName = input.holderName.trim();
  const bankName = input.bankName.trim();
  const accountRef = (input.accountRef ?? "").trim();
  if (holderName !== current.holderName) patch.holderName = holderName;
  if (bankName !== current.bankName) patch.bankName = bankName;
  if (accountRef !== (current.accountRef ?? "")) patch.accountRef = accountRef;
  return patch;
}

/** The fields of a provider edit that differ from the saved provider. */
export function providerPatch(
  current: Provider,
  input: ProviderInput,
): ProviderPatch {
  const patch: ProviderPatch = {};
  const name = input.name.trim();
  const description = (input.description ?? "").trim();
  const phone = (input.phone ?? "").trim();
  if (name !== current.name) patch.name = name;
  if (description !== (current.description ?? "")) {
    patch.description = description;
  }
  if (phone !== (current.phone ?? "")) patch.phone = phone;
  return patch;
}
