import { useCallback, useEffect, useRef, useState } from "react";
import { cleanAddress } from "../../../lib/clean-address";
import {
  otherHostInviteUrl,
  previewInvite,
  tokenFromFragment,
} from "../../../lib/invite-acceptance";
import type { InviteState } from "../../../lib/invite-page";

/** The token, its preview and the code field: the first step of the flow. */
export function useInviteEntry() {
  // The token is read from the fragment once, then the fragment is removed
  // from the address bar. It lives in state only.
  const [token, setToken] = useState<string | null>(null);
  const [invite, setInvite] = useState<InviteState>({ kind: "idle" });
  const [code, setCode] = useState("");
  const [entryError, setEntryError] = useState(false);

  useEffect(() => {
    const take = () => {
      const hash = window.location.hash;
      if (!hash) return;
      const next = tokenFromFragment(hash);
      cleanAddress(`${window.location.pathname}${window.location.search}`);
      if (next) {
        setToken(next);
        setEntryError(false);
      }
    };
    take();
    window.addEventListener("hashchange", take);
    return () => window.removeEventListener("hashchange", take);
  }, []);

  const codeRef = useRef<HTMLInputElement>(null);

  // Each preview request takes a generation; an answer for an older one is dropped.
  const previewGeneration = useRef(0);
  const runPreview = useCallback((value: string) => {
    previewGeneration.current += 1;
    const generation = previewGeneration.current;
    setInvite({ kind: "loading", token: value });
    previewInvite(value).then((result) => {
      if (generation !== previewGeneration.current) return;
      if (!result.ok) {
        setInvite({ kind: "failed", token: value, reason: result.reason });
        return;
      }
      setInvite({
        kind: "ready",
        token: value,
        preview: result.preview,
        otherHost: otherHostInviteUrl({
          protocol: window.location.protocol,
          host: window.location.host,
          pathname: window.location.pathname,
          orgSlug: result.preview.org_slug,
          token: value,
        }),
      });
    });
  }, []);

  useEffect(() => {
    if (token) runPreview(token);
  }, [token, runPreview]);

  return {
    token,
    setToken,
    invite,
    setInvite,
    code,
    setCode,
    entryError,
    setEntryError,
    codeRef,
    previewGeneration,
    runPreview,
  };
}

export type InviteEntry = ReturnType<typeof useInviteEntry>;
