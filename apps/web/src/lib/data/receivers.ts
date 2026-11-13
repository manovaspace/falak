"use client";

import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { requestJson } from "../api";
import { toLatinNumerals } from "../numerals";

/** Receiver as the API returns it. */
export type ApiReceiver = {
  id: string;
  name: string;
  description: string | null;
  phone: string | null;
  is_active: boolean;
  created_at: string;
  updated_at: string;
};

/** Receiver in the UI shape. */
export type Receiver = {
  id: string;
  name: string;
  description?: string;
  phone?: string;
  isActive: boolean;
};

export type ReceiverInput = {
  name: string;
  description?: string;
  phone?: string;
};

export function receiverToUi(receiver: ApiReceiver): Receiver {
  return {
    id: receiver.id,
    name: receiver.name,
    description: receiver.description ?? undefined,
    phone: receiver.phone ?? undefined,
    isActive: receiver.is_active,
  };
}

export const receiverKeys = {
  all: ["receivers"] as const,
  list: (q: string) => ["receivers", "list", q] as const,
};

/** Active receivers, optionally filtered by `q` on the server. */
export function useReceivers(q = "", enabled = true) {
  const search = q.trim();
  return useQuery({
    queryKey: receiverKeys.list(search),
    queryFn: async () => {
      const params = new URLSearchParams({ include_inactive: "false" });
      if (search) params.set("q", search);
      const rows = await requestJson<ApiReceiver[]>(
        `/api/v1/receivers?${params.toString()}`,
      );
      return rows.map(receiverToUi);
    },
    placeholderData: keepPreviousData,
    enabled,
  });
}

/** Creates a receiver; the new row joins the unfiltered list at once. */
export function useCreateReceiver() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (input: ReceiverInput) => {
      const description = input.description?.trim();
      const phone = input.phone
        ? toLatinNumerals(input.phone).trim()
        : undefined;
      const created = await requestJson<ApiReceiver>("/api/v1/receivers", {
        method: "POST",
        body: JSON.stringify({
          name: input.name.trim(),
          ...(description ? { description } : {}),
          ...(phone ? { phone } : {}),
        }),
      });
      return receiverToUi(created);
    },
    onSuccess: (created) => {
      client.setQueryData<Receiver[]>(
        receiverKeys.list(""),
        (old) =>
          old && [created, ...old.filter((row) => row.id !== created.id)],
      );
      void client.invalidateQueries({ queryKey: receiverKeys.all });
    },
  });
}
