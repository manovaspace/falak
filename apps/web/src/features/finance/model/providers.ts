import type {
  Provider as ApiProvider,
  ProviderDetail as ApiProviderDetail,
} from "@falak/core/api/generated";
import { type PartySummary, partySummaryToUi } from "./mappers";

/** Provider (who the transaction was paid to) in the UI shape. */
export type Provider = {
  id: string;
  name: string;
  description?: string;
  phone?: string;
  isActive: boolean;
};

/** Provider with the summary of the transactions that name it. */
export type ProviderDetail = Provider & {
  summary: PartySummary;
};

export type ProviderInput = {
  name: string;
  description?: string;
  phone?: string;
};

/** Partial edit; an empty optional string clears the stored value. */
export type ProviderPatch = {
  name?: string;
  description?: string;
  phone?: string;
  isActive?: boolean;
};

export function providerToUi(provider: ApiProvider): Provider {
  return {
    id: provider.id,
    name: provider.name,
    description: provider.description ?? undefined,
    phone: provider.phone ?? undefined,
    isActive: provider.is_active,
  };
}

export function providerDetailToUi(
  provider: ApiProviderDetail,
): ProviderDetail {
  return {
    ...providerToUi(provider),
    summary: partySummaryToUi(provider.summary),
  };
}
