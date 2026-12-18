"use client";

import { clearSession } from "@/lib/session";

export function LogoutButton() {
  return (
    <button onClick={clearSession} className="text-footnote text-secondary hover:text-label">
      Log out
    </button>
  );
}
