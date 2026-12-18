"use client";

import { Button } from "@/components/ui/button";

export default function Error({ retry }: { error: unknown; retry: () => void }) {
  return (
    <div className="flex flex-col items-start gap-3">
      <h1 className="text-title">Something went wrong</h1>
      <p className="text-body text-secondary">We could not load this page. Please try again.</p>
      <Button onClick={() => retry()}>Try again</Button>
    </div>
  );
}
