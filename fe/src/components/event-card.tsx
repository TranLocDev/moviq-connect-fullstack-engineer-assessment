import Link from "next/link";
import { LocalTime } from "@/components/local-time";
import { Seats } from "@/components/seats";
import type { EventItem } from "@/types/api";

export function EventCard({ event, href }: { event: EventItem; href: string }) {
  return (
    <Link
      href={href}
      className="flex flex-col gap-1.5 rounded-2xl bg-surface p-5 shadow-card transition hover:-translate-y-0.5"
    >
      <h2 className="text-headline">{event.title}</h2>
      <p className="text-footnote text-secondary">
        <LocalTime iso={event.starts_at} />
      </p>
      <Seats event={event} />
    </Link>
  );
}
