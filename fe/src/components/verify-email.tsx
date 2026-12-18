"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { Loading } from "@/components/ui/loading";
import { errorMessage, verifyEmail } from "@/lib/api";

export function VerifyEmail({ token }: { token: string }) {
  const router = useRouter();
  const started = useRef(false);
  const [error, setError] = useState<string | null>(null);

  // The token works once: in dev, Strict Mode runs effects twice, so guard the second call.
  useEffect(() => {
    if (started.current) {
      return;
    }
    started.current = true;
    verifyEmail(token)
      .then((res) => router.replace(`/r/${res.track_token}`))
      .catch((err) => setError(errorMessage(err)));
  }, [token, router]);

  if (!error) {
    return <Loading label="Confirming your email…" />;
  }

  return (
    <div className="flex flex-col gap-3">
      <h1 className="text-title">We could not confirm your email</h1>
      <p className="text-body text-secondary">{error}</p>
      <Link href="/" className="text-body font-medium text-accent">
        Back to events
      </Link>
    </div>
  );
}
