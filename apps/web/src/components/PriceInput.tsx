"use client";

import { cn, Input } from "@manovaspace/ui";
import {
  type ChangeEvent,
  type ClipboardEvent,
  type ComponentPropsWithoutRef,
  forwardRef,
  type KeyboardEvent,
  useRef,
} from "react";
import type { Locale } from "../lib/i18n";
import {
  formatPrice,
  isPriceGroupingMark,
  priceDigits,
  priceDigitsBefore,
  priceIndexAfterDigits,
} from "../lib/price-format";

export type PriceInputProps = Omit<
  ComponentPropsWithoutRef<"input">,
  "value" | "onChange" | "type" | "inputMode"
> & {
  /** Whole Toman digits without separators, e.g. "1250000". */
  value: string;
  /** Receives digits only, without separators. */
  onValueChange: (value: string) => void;
  locale: Locale;
  /** End-of-field label, e.g. the currency unit. */
  unitLabel?: string;
};

/**
 * Toman amount input that groups digits by three while typing.
 * The display is formatted; `value` and `onValueChange` stay plain digits.
 */
export const PriceInput = forwardRef<HTMLInputElement, PriceInputProps>(
  function PriceInput(
    {
      value,
      onValueChange,
      locale,
      unitLabel,
      className,
      onKeyDown,
      onCopy,
      ...props
    },
    ref,
  ) {
    const localRef = useRef<HTMLInputElement | null>(null);
    const display = formatPrice(value, locale);

    function setRefs(node: HTMLInputElement | null) {
      localRef.current = node;
      if (typeof ref === "function") {
        ref(node);
      } else if (ref) {
        ref.current = node;
      }
    }

    function commit(nextDigits: string, digitCaret: number) {
      onValueChange(nextDigits);
      const nextDisplay = formatPrice(nextDigits, locale);
      requestAnimationFrame(() => {
        const el = localRef.current;
        if (!el) {
          return;
        }
        const pos = priceIndexAfterDigits(nextDisplay, digitCaret);
        el.setSelectionRange(pos, pos);
      });
    }

    return (
      <div dir="ltr" className="relative w-full">
        <Input
          ref={setRefs}
          type="text"
          inputMode="numeric"
          dir="ltr"
          spellCheck={false}
          className={cn(
            "font-[family-name:var(--font-data)] tracking-[-0.02em] text-start",
            unitLabel && "pe-16",
            className,
          )}
          value={display}
          onChange={(event: ChangeEvent<HTMLInputElement>) => {
            const el = event.currentTarget;
            const caret = el.selectionStart ?? el.value.length;
            commit(priceDigits(el.value), priceDigitsBefore(el.value, caret));
          }}
          onKeyDown={(event: KeyboardEvent<HTMLInputElement>) => {
            onKeyDown?.(event);
            if (event.defaultPrevented) {
              return;
            }
            const el = event.currentTarget;
            const start = el.selectionStart ?? 0;
            const collapsed = start === (el.selectionEnd ?? 0);
            if (!collapsed) {
              return;
            }
            // Backspace or Delete on a grouping mark removes the adjacent digit
            // in one keystroke, instead of only moving the caret past the mark.
            if (
              event.key === "Backspace" &&
              start > 0 &&
              isPriceGroupingMark(display.charAt(start - 1))
            ) {
              event.preventDefault();
              const at = priceDigitsBefore(display, start) - 1;
              if (at >= 0) {
                commit(removeDigitAt(value, at), at);
              }
            } else if (
              event.key === "Delete" &&
              start < display.length &&
              isPriceGroupingMark(display.charAt(start))
            ) {
              event.preventDefault();
              const at = priceDigitsBefore(display, start);
              if (at < value.length) {
                commit(removeDigitAt(value, at), at);
              }
            }
          }}
          onCopy={(event: ClipboardEvent<HTMLInputElement>) => {
            onCopy?.(event);
            if (event.defaultPrevented) {
              return;
            }
            const el = event.currentTarget;
            const start = el.selectionStart ?? 0;
            const end = el.selectionEnd ?? 0;
            // Copy raw digits so pasted text carries no separators.
            const plain =
              start === end
                ? value
                : value.slice(
                    priceDigitsBefore(display, start),
                    priceDigitsBefore(display, end),
                  );
            event.preventDefault();
            event.clipboardData.setData("text/plain", plain);
          }}
          {...props}
        />
        {unitLabel ? (
          <span
            className="pointer-events-none absolute end-2.5 top-1/2 -translate-y-1/2 text-xs text-muted-foreground"
            aria-hidden="true"
          >
            {unitLabel}
          </span>
        ) : null}
      </div>
    );
  },
);

function removeDigitAt(digits: string, index: number): string {
  return digits.slice(0, index) + digits.slice(index + 1);
}
