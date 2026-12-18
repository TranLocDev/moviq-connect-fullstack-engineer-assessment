"use client";

import { useSyncExternalStore } from "react";
import { formatDateTime } from "@/lib/format";

// The server does not know the visitor's time zone: render nothing on the server,
// then the local time in the browser, without a hydration mismatch.
const subscribe = () => () => {};

export function LocalTime({ iso }: { iso: string }) {
  const text = useSyncExternalStore(
    subscribe,
    () => formatDateTime(iso),
    () => null,
  );
  return <time dateTime={iso}>{text}</time>;
}
