import type React from "react";
import { COLORS } from "@/styles/tokens";

export interface PrimaryButtonProps
  extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  /** Additional Tailwind classes */
  className?: string;
}

export const PrimaryButton: React.FC<PrimaryButtonProps> = ({
  children,
  className = "",
  ...rest
}) => {
  const base =
    "px-2.5 py-1 rounded-full font-bold text-xs transition-colors border";
  const bg = `bg-[${COLORS.primary}]`;
  const hover = `hover:bg-[#9E1B2B]`;
  const text = "text-white";
  const border = "border-[#B82132]/30";
  return (
    <button
      className={`${base} ${bg} ${hover} ${text} ${border} ${className}`}
      {...rest}
    >
      {children}
    </button>
  );
};
