import type { ComponentProps } from "react";

export function Field({ label, ...props }: ComponentProps<"input"> & { label: string }) {
  return (
    <label className="flex flex-col gap-1.5 text-footnote font-medium text-secondary">
      {label}
      <input
        className="h-11 rounded-xl bg-fill px-4 text-body text-label outline-none transition focus:bg-surface focus:ring-2 focus:ring-accent"
        {...props}
      />
    </label>
  );
}
