import type { ButtonHTMLAttributes } from "react";

type Variant = "primary" | "ghost" | "danger" | "subtle";

const BASE =
  "shrink-0 whitespace-nowrap rounded-full px-4 py-1.5 text-sm transition disabled:opacity-40 disabled:pointer-events-none";

const VARIANTS: Record<Variant, string> = {
  primary:
    "bg-gradient-to-r from-emerald-400 to-emerald-500 font-medium text-black hover:from-emerald-300 hover:to-emerald-400",
  ghost: "border border-white/10 bg-white/5 text-neutral-200 hover:bg-white/10",
  danger:
    "border border-red-500/20 bg-red-500/10 text-red-300 hover:bg-red-500/20",
  subtle: "text-neutral-300 hover:bg-white/10",
};

interface Props extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: Variant;
}

export default function Button({
  variant = "ghost",
  className = "",
  ...rest
}: Props) {
  return (
    <button className={`${BASE} ${VARIANTS[variant]} ${className}`} {...rest} />
  );
}
