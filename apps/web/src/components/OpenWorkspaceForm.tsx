"use client";

import { Button, Field, Input } from "@manovaspace/ui";
import { type FormEvent, useId, useState } from "react";
import { messages } from "../lib/i18n";
import { isTenantSlug } from "../lib/tenant/host";

/**
 * The tenant slug a typed workspace address names, or null. The input is a bare
 * slug, a full host ending with the suffix (".falak.manova.space", with the
 * request's port when there is one) or a pasted URL of that host. Case,
 * surrounding spaces, the scheme and any path are ignored.
 */
export function workspaceSlugFromInput(
  raw: string,
  suffix: string,
): string | null {
  let value = raw
    .trim()
    .toLowerCase()
    .replace(/^https?:\/\//, "")
    .replace(/[/?#].*$/, "");
  if (value.endsWith(suffix)) {
    value = value.slice(0, value.length - suffix.length);
  }
  return isTenantSlug(value) ? value : null;
}

/**
 * Opens a tenant's sign-in page from its slug. It only navigates to the tenant
 * host; the sign-in itself happens there, never on the product host.
 */
export function OpenWorkspaceForm({ suffix }: { suffix: string }) {
  const inputId = useId();
  const [value, setValue] = useState("");
  const [invalid, setInvalid] = useState(false);

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const slug = workspaceSlugFromInput(value, suffix);
    if (!slug) {
      setInvalid(true);
      return;
    }
    window.location.assign(
      `${window.location.protocol}//${slug}${suffix}/login`,
    );
  }

  return (
    <form onSubmit={submit} className="flex w-full flex-col gap-4">
      <Field
        label={messages.fa.workspaceAddressLabel}
        htmlFor={inputId}
        error={invalid ? messages.fa.workspaceAddressInvalid : undefined}
      >
        <Input
          id={inputId}
          name="workspace"
          type="text"
          size="touch"
          dir="ltr"
          inputMode="url"
          autoCapitalize="none"
          autoComplete="off"
          spellCheck={false}
          value={value}
          onChange={(event) => {
            setValue(event.target.value);
            setInvalid(false);
          }}
          endAddon={
            <code dir="ltr" className="font-mono text-xs">
              {suffix}
            </code>
          }
        />
      </Field>
      <Button type="submit" size="touch" className="w-full">
        {messages.fa.workspaceOpenButton}
      </Button>
    </form>
  );
}

export default OpenWorkspaceForm;
