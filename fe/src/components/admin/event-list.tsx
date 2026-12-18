"use client";

import { EventCard } from "@/components/event-card";
import { ErrorText } from "@/components/ui/error-text";
import { Loading } from "@/components/ui/loading";
import { useAsync } from "@/hooks/use-async";
import { errorMessage, getEvents } from "@/lib/api";

export function EventList() {
  const { state } = useAsync(getEvents, "events");

  if (state.status === "loading") {
    return <Loading label="Loading events…" />;
  }
  if (state.status === "error") {
    return <ErrorText>{errorMessage(state.error)}</ErrorText>;
  }
  if (state.data.length === 0) {
    return <p className="text-body text-secondary">No upcoming events. Create the first one.</p>;
  }
  return (
    <ul className="flex flex-col gap-3">
      {state.data.map((event) => (
        <li key={event.id}>
          <EventCard event={event} href={`/admin/events/${event.id}`} />
        </li>
      ))}
    </ul>
  );
}
