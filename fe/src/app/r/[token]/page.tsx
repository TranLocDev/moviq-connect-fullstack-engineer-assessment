import Link from "next/link";
import { Suspense } from "react";
import { CancelForm } from "@/components/cancel-form";
import { LocalTime } from "@/components/local-time";
import { StatusBadge } from "@/components/status-badge";
import { Card } from "@/components/ui/card";
import { Loading } from "@/components/ui/loading";
import { getRegistration, orNotFound } from "@/lib/api";
import type { Status } from "@/types/api";

const descriptions: Record<Status, string> = {
  pending: "Please confirm your email to get a place.",
  confirmed: "You have a seat. See you there.",
  waitlisted: "The event is full. If a seat frees up, you get it automatically and we will email you.",
  cancelled: "Your registration is cancelled.",
};

export default function RegistrationPage({ params }: PageProps<"/r/[token]">) {
  return (
    <Suspense fallback={<Loading />}>
      <RegistrationDetails params={params} />
    </Suspense>
  );
}

async function RegistrationDetails({ params }: Pick<PageProps<"/r/[token]">, "params">) {
  const { token } = await params;
  const registration = await orNotFound(getRegistration(token));
  const active = registration.status === "confirmed" || registration.status === "waitlisted";

  return (
    <div className="flex flex-col gap-8">
      <div className="flex flex-col gap-2">
        <p className="text-footnote text-secondary">Hi {registration.name}, this is your place for</p>
        <Link href={`/events/${registration.event.id}`} className="text-display hover:text-accent">
          {registration.event.title}
        </Link>
        <p className="text-body text-secondary">
          <LocalTime iso={registration.event.starts_at} />
        </p>
      </div>

      <Card>
        <StatusBadge status={registration.status} position={registration.position} />
        <p className="text-body text-secondary">{descriptions[registration.status]}</p>
      </Card>

      {active && (
        <Card>
          <h2 className="text-headline">Can&apos;t make it?</h2>
          <CancelForm token={token} />
        </Card>
      )}

      <p className="text-caption text-tertiary">Keep this link private. Anyone with it can see your place.</p>
    </div>
  );
}
