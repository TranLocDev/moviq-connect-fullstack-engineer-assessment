"use client";

import { useState, type FormEvent } from "react";
import { Button } from "@/components/ui/button";
import { ErrorText } from "@/components/ui/error-text";
import { Field } from "@/components/ui/field";
import { errorMessage, register } from "@/lib/api";

export function RegisterForm({ eventId, full }: { eventId: string; full: boolean }) {
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [done, setDone] = useState<string | null>(null);

  async function onSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    setPending(true);
    setError(null);
    try {
      const res = await register(eventId, {
        name: String(form.get("name")),
        email: String(form.get("email")),
      });
      setDone(res.message);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setPending(false);
    }
  }

  if (done) {
    return <p className="rounded-xl bg-success/10 p-4 text-body text-success">{done}</p>;
  }

  return (
    <form onSubmit={onSubmit} className="flex flex-col gap-4">
      <Field label="Name" name="name" required maxLength={100} autoComplete="name" />
      <Field label="Email" name="email" type="email" required autoComplete="email" />
      {error && <ErrorText>{error}</ErrorText>}
      <Button type="submit" disabled={pending}>
        {pending ? "Sending…" : full ? "Join the waitlist" : "Sign up"}
      </Button>
    </form>
  );
}
