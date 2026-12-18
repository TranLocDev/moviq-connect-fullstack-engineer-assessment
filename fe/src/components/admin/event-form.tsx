"use client";

import { useRouter } from "next/navigation";
import { useState, type FormEvent } from "react";
import { Button } from "@/components/ui/button";
import { ErrorText } from "@/components/ui/error-text";
import { Field } from "@/components/ui/field";
import { createEvent, errorMessage } from "@/lib/api";

export function EventForm() {
  const router = useRouter();
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function onSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    setPending(true);
    setError(null);
    try {
      const event = await createEvent({
        title: String(form.get("title")),
        starts_at: new Date(String(form.get("starts_at"))).toISOString(),
        capacity: Number(form.get("capacity")),
      });
      router.replace(`/admin/events/${event.id}`);
    } catch (err) {
      setError(errorMessage(err));
      setPending(false);
    }
  }

  return (
    <form onSubmit={onSubmit} className="flex flex-col gap-4">
      <Field label="Title" name="title" required maxLength={200} />
      <Field label="Date and time" name="starts_at" type="datetime-local" required />
      <Field label="Capacity" name="capacity" type="number" required min={1} max={10000} />
      {error && <ErrorText>{error}</ErrorText>}
      <Button type="submit" disabled={pending}>
        {pending ? "Creating…" : "Create event"}
      </Button>
    </form>
  );
}
