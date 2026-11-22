"use client";

import { Button, Input, Label } from "@manovaspace/ui";
import type React from "react";
import { type Ref, useState } from "react";
import { useI18n } from "../../lib/i18n";

export type PasswordFieldProps = {
  id: string;
  label: string;
  value: string;
  onValueChange: (value: string) => void;
  autoComplete: "current-password" | "new-password";
  enterKeyHint?: "go" | "done" | "next";
  name?: string;
  required?: boolean;
  /** Set when the password was refused; the error is described by `aria-describedby`. */
  "aria-invalid"?: true;
  "aria-describedby"?: string;
  inputRef?: Ref<HTMLInputElement>;
};

/**
 * A labelled password input with a show/hide toggle. The label and input are
 * returned without a wrapper, so the caller lays them out and places its own
 * error message under them.
 */
export function PasswordField({
  id,
  label,
  value,
  onValueChange,
  autoComplete,
  enterKeyHint = "go",
  name = "password",
  required = true,
  "aria-invalid": ariaInvalid,
  "aria-describedby": ariaDescribedBy,
  inputRef,
}: PasswordFieldProps) {
  const { t } = useI18n();
  const [showPassword, setShowPassword] = useState(false);
  return (
    <>
      <Label htmlFor={id}>{label}</Label>
      <Input
        id={id}
        ref={inputRef}
        type={showPassword ? "text" : "password"}
        size="touch"
        name={name}
        autoComplete={autoComplete}
        enterKeyHint={enterKeyHint}
        required={required}
        dir="ltr"
        value={value}
        onChange={(event: React.ChangeEvent<HTMLInputElement>) =>
          onValueChange(event.target.value)
        }
        aria-invalid={ariaInvalid}
        aria-describedby={ariaDescribedBy}
        endAddon={
          <Button
            type="button"
            variant="ghost"
            size="touch"
            className="px-3 font-bold text-primary shadow-none"
            onClick={() => setShowPassword((shown) => !shown)}
          >
            {showPassword ? t("hidePassword") : t("showPassword")}
          </Button>
        }
      />
    </>
  );
}

export default PasswordField;
