"use client";

import type {
  ExpenseDraft as ApiExpenseDraft,
  AttachmentMultipartInput,
  AttachmentUpdateInput,
  ExpenseDraftInput,
  ExpenseDraftMultipartInput,
  ExpenseDraftPostInput,
} from "@falak/core/api/generated";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { opsApi } from "../../../shared/api";
import { queryRoots } from "../../../shared/query-keys";
import type { WizardDraftTransport } from "../expenses/wizard-draft-coordinator";
import { expenseToUi } from "../model/mappers";
import type { WizardDraftState } from "../model/wizard-draft-state";
import { invalidateExpenseRecord } from "./expenses";
import { expenseKeys } from "./keys";

export type WizardApiDraft = ApiExpenseDraft & {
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
    onSuccess: (_att, { entryId }) => invalidateExpenseRecord(client, entryId),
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
    onSuccess: (_att, { entryId }) => invalidateExpenseRecord(client, entryId),
  });
  const remove = useMutation({
    mutationFn: ({
      entryId,
      attachmentId,
    }: {
      entryId: string;
      attachmentId: string;
    }) => opsApi.deleteEntryAttachment(entryId, attachmentId),
    onSuccess: (_res, { entryId }) => invalidateExpenseRecord(client, entryId),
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

/** Multi-file captioned attachment mutations on an open expense draft. */
export function useDraftAttachmentActions() {
  const client = useQueryClient();
  const add = useMutation({
    mutationFn: ({
      draftId,
      body,
    }: {
      draftId: string;
      body: AttachmentMultipartInput;
    }) => opsApi.addExpenseDraftAttachment(draftId, body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: expenseKeys.drafts });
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
    }) => opsApi.updateExpenseDraftAttachment(draftId, attachmentId, body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: expenseKeys.drafts });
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
    }) => opsApi.deleteExpenseDraftAttachment(draftId, attachmentId),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: expenseKeys.drafts });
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
    queryKey: expenseKeys.attachmentFile(entryId, attachmentId),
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

/** Object URL for a stored expense file, fetched with the bearer token and cached. */
export function useExpenseFile(id: string, enabled = true) {
  const query = useQuery({
    queryKey: expenseKeys.file(id),
    queryFn: () => opsApi.downloadExpenseFile(id),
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
export function useLatestExpenseDraft(enabled = true, draftId?: string | null) {
  const trimmedDraftId = draftId?.trim() || "";
  return useQuery<ApiExpenseDraft | null>({
    queryKey: trimmedDraftId
      ? [...expenseKeys.latestDraft, trimmedDraftId]
      : expenseKeys.latestDraft,
    queryFn: async () => {
      if (trimmedDraftId) {
        return await opsApi.getExpenseDraft(trimmedDraftId);
      }
      const page = await opsApi.listExpenseDrafts({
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
    void client.invalidateQueries({ queryKey: expenseKeys.drafts });
  };
  const draftRecord = (value: ApiExpenseDraft): WizardApiDraft => ({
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
      const value = draftRecord(await opsApi.createExpenseDraft(body));
      invalidate();
      return value;
    },
    update: async (id, body) => {
      const value = draftRecord(await opsApi.updateExpenseDraft(id, body));
      invalidate();
      return value;
    },
    upload: async (id, body) => {
      const value = attachmentRecord(
        await opsApi.addExpenseDraftAttachment(id, body),
      );
      invalidate();
      return value;
    },
    patch: async (id, attachmentId, body) => {
      const value = attachmentRecord(
        await opsApi.updateExpenseDraftAttachment(id, attachmentId, body),
      );
      invalidate();
      return value;
    },
    remove: async (id, attachmentId, operation) => {
      await opsApi.deleteExpenseDraftAttachment(id, attachmentId, operation);
      invalidate();
    },
    post: async (id, body) => {
      const value = await opsApi.postExpenseDraft(id, body);
      await client.invalidateQueries({ queryKey: expenseKeys.all });
      return value;
    },
    discard: async (id, operation) => {
      await opsApi.deleteExpenseDraft(id, operation);
      invalidate();
    },
    load: async (id) => draftRecord(await opsApi.getExpenseDraft(id)),
  };
  return transport;
}

/** Object URL for a stored draft attachment, fetched with the bearer token. */
export function useExpenseDraftFile(id: string | null, enabled = true) {
  const query = useQuery({
    queryKey: expenseKeys.draftFile(id ?? ""),
    queryFn: () => opsApi.downloadExpenseDraftFile(id ?? ""),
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

/** Server-side expense draft mutations: save, update, post, and delete. */
export function useExpenseDraftActions() {
  const client = useQueryClient();
  const createDraft = useMutation({
    mutationFn: (body: ExpenseDraftInput | ExpenseDraftMultipartInput) =>
      opsApi.createExpenseDraft(body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: expenseKeys.drafts });
      void client.invalidateQueries({ queryKey: queryRoots.planStatus });
    },
  });
  const updateDraft = useMutation({
    mutationFn: ({
      id,
      body,
    }: {
      id: string;
      body: ExpenseDraftInput | ExpenseDraftMultipartInput;
    }) => opsApi.updateExpenseDraft(id, body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: expenseKeys.drafts });
      void client.invalidateQueries({ queryKey: queryRoots.planStatus });
    },
  });
  const postDraft = useMutation({
    mutationFn: ({ id, body }: { id: string; body?: ExpenseDraftPostInput }) =>
      opsApi.postExpenseDraft(id, body),
    onSuccess: () => client.invalidateQueries({ queryKey: expenseKeys.all }),
  });
  const deleteDraft = useMutation({
    mutationFn: (id: string) => opsApi.deleteExpenseDraft(id),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: expenseKeys.drafts });
      void client.invalidateQueries({ queryKey: queryRoots.planStatus });
    },
  });
  return {
    createDraft: (body: ExpenseDraftInput | ExpenseDraftMultipartInput) =>
      createDraft.mutateAsync(body),
    updateDraft: (
      id: string,
      body: ExpenseDraftInput | ExpenseDraftMultipartInput,
    ) => updateDraft.mutateAsync({ id, body }),
    postDraft: (id: string, body?: ExpenseDraftPostInput) =>
      postDraft.mutateAsync({ id, body }).then((posted) => {
        // The bill wizard only posts bill drafts; an asset sale answers an Entry.
        if ("type" in posted) {
          throw new Error("an asset-sale draft cannot be posted as a bill");
        }
        return expenseToUi(posted);
      }),
    deleteDraft: (id: string) => deleteDraft.mutateAsync(id),
    downloadFile: (id: string) => opsApi.downloadExpenseDraftFile(id),
  };
}
