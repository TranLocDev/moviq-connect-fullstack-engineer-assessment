"use client";

import { useRouter } from "next/navigation";
import { useEffect, useSyncExternalStore } from "react";
import { Loading } from "@/components/ui/loading";
import { getToken, subscribeSession } from "@/lib/session";

export function AdminGuard({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  // undefined = not read yet (server render), null = signed out.
  const token = useSyncExternalStore(subscribeSession, getToken, () => undefined);

  useEffect(() => {
    if (token === null) {
      router.replace("/admin/login");
    }
  }, [token, router]);

  if (!token) {
    return <Loading />;
  }
  return children;
}
