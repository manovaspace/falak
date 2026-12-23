"use client";

import type {
  AttachmentMultipartInput,
  AttachmentUpdateInput,
} from "@falak/core/api/generated";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { opsApi } from "../../../shared/api";
import { queryRoots } from "../../../shared/query-keys";
import { financePaymentKeys, transactionKeys } from "./keys";

function invalidatePaymentAttachments(
  client: ReturnType<typeof useQueryClient>,
) {
  void client.invalidateQueries({ queryKey: financePaymentKeys.all });
  void client.invalidateQueries({ queryKey: transactionKeys.all });
  void client.invalidateQueries({ queryKey: queryRoots.planStatus });
}

/** Multi-file captioned attachment mutations on a finance payment. */
export function usePaymentAttachmentActions() {
  const client = useQueryClient();
  const add = useMutation({
    mutationFn: ({
      paymentId,
      body,
    }: {
      paymentId: string;
      body: AttachmentMultipartInput;
    }) => opsApi.addPaymentAttachment(paymentId, body),
    onSuccess: () => invalidatePaymentAttachments(client),
  });
  const update = useMutation({
    mutationFn: ({
      paymentId,
      attachmentId,
      body,
    }: {
      paymentId: string;
      attachmentId: string;
      body: AttachmentUpdateInput;
    }) => opsApi.updatePaymentAttachment(paymentId, attachmentId, body),
    onSuccess: () => invalidatePaymentAttachments(client),
  });
  const remove = useMutation({
    mutationFn: ({
      paymentId,
      attachmentId,
    }: {
      paymentId: string;
      attachmentId: string;
    }) => opsApi.deletePaymentAttachment(paymentId, attachmentId),
    onSuccess: () => invalidatePaymentAttachments(client),
  });
  return {
    addAttachment: (paymentId: string, body: AttachmentMultipartInput) =>
      add.mutateAsync({ paymentId, body }),
    updateAttachment: (
      paymentId: string,
      attachmentId: string,
      body: AttachmentUpdateInput,
    ) => update.mutateAsync({ paymentId, attachmentId, body }),
    deleteAttachment: (paymentId: string, attachmentId: string) =>
      remove.mutateAsync({ paymentId, attachmentId }),
    pending: add.isPending || update.isPending || remove.isPending,
  };
}

/** Authenticated object URL for one payment attachment. */
export function usePaymentAttachmentFile(
  paymentId: string,
  attachmentId: string,
  enabled = true,
) {
  const query = useQuery({
    queryKey: financePaymentKeys.attachmentFile(paymentId, attachmentId),
    queryFn: () =>
      opsApi.downloadPaymentAttachmentFile(paymentId, attachmentId),
    staleTime: Number.POSITIVE_INFINITY,
    enabled: Boolean(paymentId && attachmentId) && enabled,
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

/** Uploads queued files sequentially as receipt attachments; returns the ones that failed. */
export async function uploadPendingPaymentAttachments(
  paymentId: string,
  files: readonly File[],
): Promise<File[]> {
  const failed: File[] = [];
  for (let i = 0; i < files.length; i++) {
    const file = files[i];
    if (!file) continue;
    try {
      await opsApi.addPaymentAttachment(paymentId, {
        file,
        kind: "receipt",
        position: i,
      });
    } catch {
      failed.push(file);
    }
  }
  return failed;
}

/** Uploads queued receipt attachments and invalidates caches when at least one succeeds. */
export function useUploadPendingPaymentAttachments() {
  const client = useQueryClient();
  return async (paymentId: string, files: readonly File[]): Promise<File[]> => {
    const failed = await uploadPendingPaymentAttachments(paymentId, files);
    if (failed.length < files.length) {
      invalidatePaymentAttachments(client);
    }
    return failed;
  };
}
