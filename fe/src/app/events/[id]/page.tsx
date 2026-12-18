import Link from "next/link";
import { Suspense } from "react";
import { LocalTime } from "@/components/local-time";
import { RegisterForm } from "@/components/register-form";
import { Stat } from "@/components/stat";
import { Card } from "@/components/ui/card";
import { Loading } from "@/components/ui/loading";
import { getEvent, orNotFound } from "@/lib/api";

export default function EventPage({ params }: PageProps<"/events/[id]">) {
  return (
    <Suspense fallback={<Loading />}>
      <EventDetails params={params} />
    </Suspense>
  );
}

async function EventDetails({ params }: Pick<PageProps<"/events/[id]">, "params">) {
  const { id } = await params;
  const event = await orNotFound(getEvent(id));
  const full = event.seats_left === 0;

  return (
    <article className="flex flex-col gap-8">
      <div className="flex flex-col gap-2">
        <Link href="/" className="text-footnote text-accent">
          ← All events
        </Link>
        <h1 className="text-display">{event.title}</h1>
        <p className="text-body text-secondary">
          <LocalTime iso={event.starts_at} />
        </p>
      </div>

      <dl className="grid grid-cols-3 gap-3">
        <Stat label="Seats left" value={event.seats_left} />
        <Stat label="Confirmed" value={`${event.confirmed} / ${event.capacity}`} />
        <Stat label="Waitlist" value={event.waitlisted} />
      </dl>

      <Card>
        <div className="flex flex-col gap-1">
          <h2 className="text-headline">{full ? "The event is full" : "Sign up"}</h2>
          <p className="text-footnote text-secondary">
            {full
              ? "Join the waitlist. If someone cancels, the first person in line gets the seat automatically."
              : "We will email you a link. Your place is saved once you confirm."}
          </p>
        </div>
        <RegisterForm eventId={event.id} full={full} />
      </Card>
    </article>
  );
}
