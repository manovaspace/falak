"use client";

import {
  Button,
  Checkbox,
  Input,
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@manovaspace/ui";
import { type FormEvent, useCallback, useEffect, useState } from "react";
import { useAuth } from "@/components/auth/auth-provider";
import { useLocale, useT } from "@/components/i18n/locale-provider";

type Assignment = {
  subject: string;
  roles: string[];
  first_seen_at: string;
  last_seen_at: string;
};
const ROLES = ["admin", "manager", "staff"] as const;

export function UserRoleManager() {
  const { request, session } = useAuth();
  const { locale } = useLocale();
  const t = useT();
  const [items, setItems] = useState<Assignment[]>([]);
  const [subject, setSubject] = useState("");
  const [roles, setRoles] = useState<string[]>([]);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(true);

  const load = useCallback(async () => {
    const response = await request("/admin/users/roles");
    if (!response.ok) throw new Error("load");
    setItems((await response.json()) as Assignment[]);
  }, [request]);

  useEffect(() => {
    void load()
      .catch(() => setError(t("rolesAdmin.loadFailed")))
      .finally(() => setLoading(false));
  }, [load, t]);

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError("");
    try {
      const response = await request(
        `/admin/users/${encodeURIComponent(subject.trim())}/roles`,
        {
          method: "PUT",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ roles }),
        },
      );
      if (!response.ok) {
        const body = (await response.json().catch(() => null)) as {
          message?: string;
        } | null;
        throw new Error(body?.message || t("rolesAdmin.saveFailed"));
      }
      setSubject("");
      setRoles([]);
      await load();
    } catch (cause) {
      setError(
        cause instanceof Error ? cause.message : t("rolesAdmin.saveFailed"),
      );
    } finally {
      setBusy(false);
    }
  }

  function select(item: Assignment) {
    setSubject(item.subject);
    setRoles(item.roles);
  }

  async function revoke(item: Assignment) {
    setBusy(true);
    setError("");
    try {
      const response = await request(
        `/admin/users/${encodeURIComponent(item.subject)}/roles`,
        {
          method: "PUT",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ roles: [] }),
        },
      );
      if (!response.ok) {
        const body = (await response.json().catch(() => null)) as {
          message?: string;
        } | null;
        throw new Error(body?.message || t("rolesAdmin.saveFailed"));
      }
      if (subject === item.subject) setRoles([]);
      await load();
    } catch (cause) {
      setError(
        cause instanceof Error ? cause.message : t("rolesAdmin.saveFailed"),
      );
    } finally {
      setBusy(false);
    }
  }

  const formatSeen = (value: string) =>
    new Intl.DateTimeFormat(locale === "fa" ? "fa-IR-u-ca-persian" : "en-GB", {
      dateStyle: "medium",
      timeStyle: "short",
      timeZone: "Asia/Tehran",
    }).format(new Date(value));

  return (
    <div className="space-y-5">
      <p className="text-sm text-muted-foreground">
        {t("rolesAdmin.onboardingHint")}
      </p>
      <form className="grid gap-4 md:grid-cols-[1fr_auto]" onSubmit={save}>
        <div className="grid gap-2 text-sm font-medium">
          <label htmlFor="role-subject">{t("rolesAdmin.subject")}</label>
          <Input
            id="role-subject"
            value={subject}
            onChange={(event) => setSubject(event.target.value)}
            required
            maxLength={128}
          />
        </div>
        <div className="grid gap-2 text-sm font-medium">
          {t("rolesAdmin.roles")}
          <div className="flex flex-wrap gap-4 rounded-lg border border-border p-3">
            {ROLES.map((role) => (
              <div key={role} className="flex items-center gap-2">
                <Checkbox
                  id={`role-${role}`}
                  checked={roles.includes(role)}
                  onCheckedChange={(checked) =>
                    setRoles((current) =>
                      checked
                        ? [...new Set([...current, role])]
                        : current.filter((value) => value !== role),
                    )
                  }
                />
                <label htmlFor={`role-${role}`}>
                  {t(`roles.${role}` as "roles.admin")}
                </label>
              </div>
            ))}
          </div>
        </div>
        <div className="flex gap-2 md:col-span-2">
          <Button type="submit" disabled={busy || !subject.trim()}>
            {busy ? t("common.loading") : t("rolesAdmin.assign")}
          </Button>
          {subject ? (
            <Button
              type="button"
              variant="outline"
              disabled={busy}
              onClick={() => {
                setSubject("");
                setRoles([]);
              }}
            >
              {t("common.cancel")}
            </Button>
          ) : null}
        </div>
      </form>
      {error ? (
        <p className="text-sm text-destructive" role="alert">
          {error}
        </p>
      ) : null}
      <div className="overflow-x-auto">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{t("rolesAdmin.subject")}</TableHead>
              <TableHead>{t("rolesAdmin.roles")}</TableHead>
              <TableHead>{t("rolesAdmin.lastSeen")}</TableHead>
              <TableHead>{t("rolesAdmin.actions")}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {loading ? (
              <TableRow>
                <TableCell
                  colSpan={4}
                  className="py-6 text-center text-muted-foreground"
                >
                  {t("common.loading")}
                </TableCell>
              </TableRow>
            ) : items.length ? (
              items.map((item) => {
                const pending = item.roles.length === 0;
                return (
                  <TableRow key={item.subject}>
                    <TableCell className="font-mono text-xs">
                      {item.subject}
                      {item.subject === session?.subject
                        ? ` · ${t("rolesAdmin.you")}`
                        : ""}
                      {pending ? (
                        <span className="ms-2 rounded bg-muted px-2 py-0.5 font-sans">
                          {t("rolesAdmin.pending")}
                        </span>
                      ) : null}
                    </TableCell>
                    <TableCell>
                      {item.roles.length
                        ? item.roles
                            .map((role) => t(`roles.${role}` as "roles.admin"))
                            .join(", ")
                        : "—"}
                    </TableCell>
                    <TableCell>{formatSeen(item.last_seen_at)}</TableCell>
                    <TableCell className="whitespace-nowrap">
                      <Button
                        variant="outline"
                        size="sm"
                        disabled={busy}
                        onClick={() => select(item)}
                      >
                        {pending
                          ? t("rolesAdmin.assignToUser")
                          : t("rolesAdmin.edit")}
                      </Button>
                      {!pending && item.subject !== session?.subject ? (
                        <Button
                          className="ms-2"
                          variant="outline"
                          size="sm"
                          disabled={busy}
                          onClick={() => void revoke(item)}
                        >
                          {t("rolesAdmin.revoke")}
                        </Button>
                      ) : null}
                    </TableCell>
                  </TableRow>
                );
              })
            ) : (
              <TableRow>
                <TableCell
                  colSpan={4}
                  className="py-6 text-center text-muted-foreground"
                >
                  {t("rolesAdmin.empty")}
                </TableCell>
              </TableRow>
            )}
          </TableBody>
        </Table>
      </div>
    </div>
  );
}
