"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { ConfirmButton } from "@/components/confirm-button";
import { LocalTime } from "@/components/local-time";
import { Stat } from "@/components/stat";
import { StatusBadge } from "@/components/status-badge";
import { Card } from "@/components/ui/card";
import { ErrorText } from "@/components/ui/error-text";
import { Loading } from "@/components/ui/loading";
import { useAsync } from "@/hooks/use-async";
import { cancelAttendee, deleteEvent, errorMessage, getAdminEvent } from "@/lib/api";
import type { Attendee } from "@/types/api";

export function EventAdmin({ id }: { id: string }) {
  const router = useRouter();
  const { state, reload } = useAsync(() => getAdminEvent(id), id);
  const [error, setError] = useState<string | null>(null);

  async function run(action: () => Promise<void>) {
    setError(null);
    try {
      await action();
    } catch (err) {
      setError(errorMessage(err));
    }
  }

  if (state.status === "loading") {
    return <Loading />;
  }
  if (state.status === "error") {
    return <ErrorText>{errorMessage(state.error)}</ErrorText>;
  }

  const event = state.data;
  const confirmed = event.attendees.filter((a) => a.status === "confirmed");
  const waitlisted = event.attendees.filter((a) => a.status === "waitlisted");

  const cancel = (attendee: Attendee) =>
    run(async () => {
      await cancelAttendee(attendee.id);
      reload();
    });

  const remove = () =>
    run(async () => {
      await deleteEvent(event.id);
      router.replace("/admin");
    });

  return (
    <div className="flex flex-col gap-8">
      <div className="flex flex-col gap-2">
        <Link href="/admin" className="text-footnote text-accent">
          ← Events
        </Link>
        <h1 className="text-display">{event.title}</h1>
        <p className="text-body text-secondary">
          <LocalTime iso={event.starts_at} />
        </p>
      </div>

      <dl className="grid grid-cols-2 gap-3 sm:grid-cols-4">
        <Stat label="Confirmed" value={`${event.confirmed} / ${event.capacity}`} />
        <Stat label="Seats left" value={event.seats_left} />
        <Stat label="Waitlist" value={event.waitlisted} />
        <Stat label="Awaiting email" value={event.pending} />
      </dl>

      {error && <ErrorText>{error}</ErrorText>}

      <AttendeeList title="Confirmed" attendees={confirmed} onCancel={cancel} />
      <AttendeeList title="Waitlist" attendees={waitlisted} onCancel={cancel} />

      <Card>
        <h2 className="text-headline">Delete event</h2>
        <p className="text-footnote text-secondary">
          Removes the event and all registrations. People with a place get an email.
        </p>
        <div>
          <ConfirmButton label="Delete event" confirmLabel="Click again to delete" onConfirm={remove} />
        </div>
      </Card>
    </div>
  );
}

type AttendeeListProps = {
  title: string;
  attendees: Attendee[];
  onCancel: (attendee: Attendee) => Promise<void>;
};

function AttendeeList({ title, attendees, onCancel }: AttendeeListProps) {
  return (
    <Card>
      <h2 className="text-headline">
        {title} <span className="text-secondary">({attendees.length})</span>
      </h2>
      {attendees.length === 0 ? (
        <p className="text-footnote text-secondary">Nobody yet.</p>
      ) : (
        <ul className="flex flex-col divide-y divide-separator">
          {attendees.map((attendee) => (
            <li key={attendee.id} className="flex items-center justify-between gap-4 py-3">
              <div className="flex min-w-0 flex-col">
                <span className="truncate text-body font-medium">{attendee.name}</span>
                <span className="truncate text-footnote text-secondary">{attendee.email}</span>
              </div>
              <div className="flex shrink-0 items-center gap-3">
                <StatusBadge status={attendee.status} position={attendee.position} />
                <ConfirmButton label="Cancel" confirmLabel="Confirm" onConfirm={() => onCancel(attendee)} />
              </div>
            </li>
          ))}
        </ul>
      )}
    </Card>
  );
}
