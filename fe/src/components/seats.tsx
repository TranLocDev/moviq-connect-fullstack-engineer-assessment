import { cn } from "@/lib/cn";
import type { EventItem } from "@/types/api";

export function Seats({ event }: { event: EventItem }) {
  const full = event.seats_left === 0;
  return (
    <span className={cn("text-footnote font-medium", full ? "text-warning" : "text-success")}>
      {full
        ? `Full · ${event.waitlisted} on the waitlist`
        : `${event.seats_left} of ${event.capacity} seats left`}
    </span>
  );
}
