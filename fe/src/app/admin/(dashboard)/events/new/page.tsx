import type { Metadata } from "next";
import Link from "next/link";
import { EventForm } from "@/components/admin/event-form";
import { Card } from "@/components/ui/card";

export const metadata: Metadata = { title: "New event" };

export default function NewEventPage() {
  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-col gap-2">
        <Link href="/admin" className="text-footnote text-accent">
          ← Events
        </Link>
        <h1 className="text-display">New event</h1>
        <p className="text-footnote text-secondary">Capacity cannot be changed after the event is created.</p>
      </div>
      <Card>
        <EventForm />
      </Card>
    </div>
  );
}
