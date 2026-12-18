import type { Metadata } from "next";
import Link from "next/link";
import { EventList } from "@/components/admin/event-list";

export const metadata: Metadata = { title: "Organizer" };

export default function AdminPage() {
  return (
    <div className="flex flex-col gap-6">
      <div className="flex items-center justify-between gap-4">
        <h1 className="text-display">Events</h1>
        <Link
          href="/admin/events/new"
          className="inline-flex h-11 items-center rounded-full bg-accent px-5 text-[0.9375rem] font-medium text-white hover:bg-accent-hover"
        >
          New event
        </Link>
      </div>
      <EventList />
    </div>
  );
}
