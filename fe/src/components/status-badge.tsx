import { cn } from "@/lib/cn";
import type { Status } from "@/types/api";

const styles: Record<Status, string> = {
  pending: "bg-fill text-secondary",
  confirmed: "bg-success/15 text-success",
  waitlisted: "bg-warning/15 text-warning",
  cancelled: "bg-fill text-tertiary",
};

export function StatusBadge({ status, position }: { status: Status; position?: number }) {
  const label = status === "waitlisted" && position ? `Waitlist #${position}` : status;
  return (
    <span className={cn("inline-flex w-fit rounded-full px-3 py-1 text-footnote font-semibold capitalize", styles[status])}>
      {label}
    </span>
  );
}
