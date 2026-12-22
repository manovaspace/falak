"use client";

import type {
  AttachmentMultipartInput,
  AttachmentUpdateInput,
} from "@falak/core/api/generated";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import type {
  TransactionDraft as ApiTransactionDraft,
  TransactionDraftInput,
  TransactionDraftMultipartInput,
  TransactionDraftPostInput,
} from "../../../lib/api-types";
import { opsApi } from "../../../shared/api";
import { queryRoots } from "../../../shared/query-keys";
import { transactionToUi } from "../model/mappers";
import type { WizardDraftState } from "../model/wizard-draft-state";
import type { WizardDraftTransport } from "../transactions/wizard-draft-coordinator";
import { transactionKeys } from "./keys";
import { invalidateTransactionRecord } from "./transactions";

export type WizardApiDraft = ApiTransactionDraft & {
  wizard_state?: WizardDraftState | null;
  draft_revision: number;
};

/** Multi-file captioned attachment mutations on a posted entry. */
export function useEntryAttachmentActions() {
  const client = useQueryClient();
  const add = useMutation({
    mutationFn: ({
      entryId,
      body,
    }: {
      entryId: string;
      body: AttachmentMultipartInput;
    }) => opsApi.addEntryAttachment(entryId, body),
    onSuccess: (_att, { entryId }) =>
      invalidateTransactionRecord(client, entryId),
  });
  const update = useMutation({
    mutationFn: ({
      entryId,
      attachmentId,
      body,
    }: {
      entryId: string;
      attachmentId: string;
      body: AttachmentUpdateInput;
    }) => opsApi.updateEntryAttachment(entryId, attachmentId, body),
    onSuccess: (_att, { entryId }) =>
      invalidateTransactionRecord(client, entryId),
  });
  const remove = useMutation({
    mutationFn: ({
      entryId,
      attachmentId,
    }: {
      entryId: string;
      attachmentId: string;
    }) => opsApi.deleteEntryAttachment(entryId, attachmentId),
    onSuccess: (_res, { entryId }) =>
      invalidateTransactionRecord(client, entryId),
  });
  return {
    addAttachment: (entryId: string, body: AttachmentMultipartInput) =>
      add.mutateAsync({ entryId, body }),
    updateAttachment: (
      entryId: string,
      attachmentId: string,
      body: AttachmentUpdateInput,
    ) => update.mutateAsync({ entryId, attachmentId, body }),
    deleteAttachment: (entryId: string, attachmentId: string) =>
      remove.mutateAsync({ entryId, attachmentId }),
    pending: add.isPending || update.isPending || remove.isPending,
  };
}

/** Multi-file captioned attachment mutations on an open transaction draft. */
export function useDraftAttachmentActions() {
  const client = useQueryClient();
  const add = useMutation({
    mutationFn: ({
      draftId,
      body,
    }: {
      draftId: string;
      body: AttachmentMultipartInput;
    }) => opsApi.addTransactionDraftAttachment(draftId, body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: transactionKeys.drafts });
      void client.invalidateQueries({ queryKey: queryRoots.planStatus });
    },
  });
  const update = useMutation({
    mutationFn: ({
      draftId,
      attachmentId,
      body,
    }: {
      draftId: string;
      attachmentId: string;
      body: AttachmentUpdateInput;
    }) => opsApi.updateTransactionDraftAttachment(draftId, attachmentId, body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: transactionKeys.drafts });
      void client.invalidateQueries({ queryKey: queryRoots.planStatus });
    },
  });
  const remove = useMutation({
    mutationFn: ({
      draftId,
      attachmentId,
    }: {
      draftId: string;
      attachmentId: string;
    }) => opsApi.deleteTransactionDraftAttachment(draftId, attachmentId),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: transactionKeys.drafts });
      void client.invalidateQueries({ queryKey: queryRoots.planStatus });
    },
  });
  return {
    addAttachment: (draftId: string, body: AttachmentMultipartInput) =>
      add.mutateAsync({ draftId, body }),
    updateAttachment: (
      draftId: string,
      attachmentId: string,
      body: AttachmentUpdateInput,
    ) => update.mutateAsync({ draftId, attachmentId, body }),
    deleteAttachment: (draftId: string, attachmentId: string) =>
      remove.mutateAsync({ draftId, attachmentId }),
  };
}

/** Authenticated object URL for one entry attachment. */
export function useEntryAttachmentFile(
  entryId: string,
  attachmentId: string,
  enabled = true,
) {
  const query = useQuery({
    queryKey: transactionKeys.attachmentFile(entryId, attachmentId),
    queryFn: () => opsApi.downloadEntryAttachmentFile(entryId, attachmentId),
    staleTime: Number.POSITIVE_INFINITY,
    enabled: Boolean(entryId && attachmentId) && enabled,
  });
  const [url, setUrl] = useState<string>();
  useEffect(() => {
    if (!query.data) {
      setUrl(undefined);
      return;
    }
    const objectUrl = URL.createObjectURL(query.data);
    setUrl(objectUrl);
    return () => URL.revokeObjectURL(objectUrl);
  }, [query.data]);
  return {
    url,
    loading: query.isLoading,
    failed: query.isError,
    retry: () => void query.refetch(),
  };
}

/** Object URL for a stored transaction file, fetched with the bearer token and cached. */
export function useTransactionFile(id: string, enabled = true) {
  const query = useQuery({
    queryKey: transactionKeys.file(id),
    queryFn: () => opsApi.downloadTransactionFile(id),
    staleTime: Number.POSITIVE_INFINITY,
    enabled,
  });
  const [url, setUrl] = useState<string>();
  useEffect(() => {
    if (!query.data) {
      setUrl(undefined);
      return;
    }
    const objectUrl = URL.createObjectURL(query.data);
    setUrl(objectUrl);
    return () => URL.revokeObjectURL(objectUrl);
  }, [query.data]);
  const retry = () => {
    void query.refetch();
  };
  return { url, loading: query.isLoading, failed: query.isError, retry };
}

/** Author's latest open server draft (or a specific draft when draftId is given), fetched fresh each time the wizard opens. */
export function useLatestTransactionDraft(
  enabled = true,
  draftId?: string | null,
) {
  const trimmedDraftId = draftId?.trim() || "";
  return useQuery<ApiTransactionDraft | null>({
    queryKey: trimmedDraftId
      ? [...transactionKeys.latestDraft, trimmedDraftId]
      : transactionKeys.latestDraft,
    queryFn: async () => {
      if (trimmedDraftId) {
        return await opsApi.getTransactionDraft(trimmedDraftId);
      }
      const page = await opsApi.listTransactionDrafts({
        wizard: true,
        mine: true,
        page: 1,
        page_size: 1,
      });
      return page.items[0] ?? null;
    },
    enabled,
    staleTime: 0,
    gcTime: 0,
    refetchOnMount: "always",
    retry: false,
  });
}

/** Persist complete wizard requests through the typed API client. */
export function useWizardDraftActions() {
  const client = useQueryClient();
  const invalidate = () => {
    void client.invalidateQueries({ queryKey: transactionKeys.drafts });
  };
  const draftRecord = (value: ApiTransactionDraft): WizardApiDraft => ({
    ...value,
    draft_revision: value.draft_revision ?? 0,
    wizard_state: value.wizard_state as WizardDraftState | undefined,
  });
  const attachmentRecord = (value: {
    id: string;
    draft_revision?: number;
  }) => ({
    id: value.id,
    draft_revision: value.draft_revision ?? 0,
  });
  const transport: WizardDraftTransport & {
    load: (id: string) => Promise<WizardApiDraft>;
  } = {
    create: async (body) => {
      const value = draftRecord(await opsApi.createTransactionDraft(body));
      invalidate();
      return value;
    },
    update: async (id, body) => {
      const value = draftRecord(await opsApi.updateTransactionDraft(id, body));
      invalidate();
      return value;
    },
    upload: async (id, body) => {
      const value = attachmentRecord(
        await opsApi.addTransactionDraftAttachment(id, body),
      );
      invalidate();
      return value;
    },
    patch: async (id, attachmentId, body) => {
      const value = attachmentRecord(
        await opsApi.updateTransactionDraftAttachment(id, attachmentId, body),
      );
      invalidate();
      return value;
    },
    remove: async (id, attachmentId, operation) => {
      await opsApi.deleteTransactionDraftAttachment(
        id,
        attachmentId,
        operation,
      );
      invalidate();
    },
    post: async (id, body) => {
      const value = await opsApi.postTransactionDraft(id, body);
      await client.invalidateQueries({ queryKey: transactionKeys.all });
      return value;
    },
    discard: async (id, operation) => {
      await opsApi.deleteTransactionDraft(id, operation);
      invalidate();
    },
    load: async (id) => draftRecord(await opsApi.getTransactionDraft(id)),
  };
  return transport;
}

/** Object URL for a stored draft attachment, fetched with the bearer token. */
export function useTransactionDraftFile(id: string | null, enabled = true) {
  const query = useQuery({
    queryKey: transactionKeys.draftFile(id ?? ""),
    queryFn: () => opsApi.downloadTransactionDraftFile(id ?? ""),
    staleTime: Number.POSITIVE_INFINITY,
    enabled: Boolean(id) && enabled,
    retry: false,
  });
  const [url, setUrl] = useState<string>();
  useEffect(() => {
    if (!query.data) {
      setUrl(undefined);
      return;
    }
    const objectUrl = URL.createObjectURL(query.data);
    setUrl(objectUrl);
    return () => URL.revokeObjectURL(objectUrl);
  }, [query.data]);
  return url;
}

/** Server-side transaction draft mutations: save, update, post, and delete. */
export function useTransactionDraftActions() {
  const client = useQueryClient();
  const createDraft = useMutation({
    mutationFn: (
      body: TransactionDraftInput | TransactionDraftMultipartInput,
    ) => opsApi.createTransactionDraft(body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: transactionKeys.drafts });
      void client.invalidateQueries({ queryKey: queryRoots.planStatus });
    },
  });
  const updateDraft = useMutation({
    mutationFn: ({
      id,
      body,
    }: {
      id: string;
      body: TransactionDraftInput | TransactionDraftMultipartInput;
    }) => opsApi.updateTransactionDraft(id, body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: transactionKeys.drafts });
      void client.invalidateQueries({ queryKey: queryRoots.planStatus });
    },
  });
  const postDraft = useMutation({
    mutationFn: ({
      id,
      body,
    }: {
      id: string;
      body?: TransactionDraftPostInput;
    }) => opsApi.postTransactionDraft(id, body),
    onSuccess: () =>
      client.invalidateQueries({ queryKey: transactionKeys.all }),
  });
  const deleteDraft = useMutation({
    mutationFn: (id: string) => opsApi.deleteTransactionDraft(id),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: transactionKeys.drafts });
      void client.invalidateQueries({ queryKey: queryRoots.planStatus });
    },
  });
  return {
    createDraft: (
      body: TransactionDraftInput | TransactionDraftMultipartInput,
    ) => createDraft.mutateAsync(body),
    updateDraft: (
      id: string,
      body: TransactionDraftInput | TransactionDraftMultipartInput,
    ) => updateDraft.mutateAsync({ id, body }),
    postDraft: (id: string, body?: TransactionDraftPostInput) =>
      postDraft.mutateAsync({ id, body }).then((posted) => {
        // The bill wizard only posts bill drafts; an asset sale answers an Entry.
        if ("type" in posted) {
          throw new Error("an asset-sale draft cannot be posted as a bill");
        }
        return transactionToUi(posted);
      }),
    deleteDraft: (id: string) => deleteDraft.mutateAsync(id),
    downloadFile: (id: string) => opsApi.downloadTransactionDraftFile(id),
  };
}
