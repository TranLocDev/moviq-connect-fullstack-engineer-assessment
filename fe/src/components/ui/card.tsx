import type { ComponentProps } from "react";
import { cn } from "@/lib/cn";

export function Card({ className, ...props }: ComponentProps<"section">) {
  return <section className={cn("flex flex-col gap-4 rounded-2xl bg-surface p-6 shadow-card", className)} {...props} />;
}
