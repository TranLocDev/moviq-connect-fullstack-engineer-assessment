import { Suspense } from "react";
import { EventCard } from "@/components/event-card";
import { Loading } from "@/components/ui/loading";
import { getEvents } from "@/lib/api";

export default function Home() {
  return (
    <div className="flex flex-col gap-8">
      <h1 className="text-display">Upcoming events</h1>
      <Suspense fallback={<Loading label="Loading events…" />}>
        <EventList />
      </Suspense>
    </div>
  );
}

async function EventList() {
  const events = await getEvents();
  if (events.length === 0) {
    return <p className="text-body text-secondary">No upcoming events yet.</p>;
  }
  return (
    <ul className="flex flex-col gap-3">
      {events.map((event) => (
        <li key={event.id}>
          <EventCard event={event} href={`/events/${event.id}`} />
        </li>
      ))}
    </ul>
  );
}
