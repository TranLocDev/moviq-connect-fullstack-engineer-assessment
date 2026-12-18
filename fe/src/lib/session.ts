import type { LoginResult } from "@/types/api";

const KEY = "seats.admin";
const CHANGE = "seats:session";

export function getToken(): string | null {
  const raw = sessionStorage.getItem(KEY);
  if (!raw) return null;
  const session = JSON.parse(raw) as LoginResult;
  if (new Date(session.expires_at).getTime() <= Date.now()) return null;
  return session.token;
}

export function saveSession(session: LoginResult) {
  sessionStorage.setItem(KEY, JSON.stringify(session));
  window.dispatchEvent(new Event(CHANGE));
}

export function clearSession() {
  sessionStorage.removeItem(KEY);
  window.dispatchEvent(new Event(CHANGE));
}

export function subscribeSession(callback: () => void) {
  window.addEventListener(CHANGE, callback);
  window.addEventListener("storage", callback);
  return () => {
    window.removeEventListener(CHANGE, callback);
    window.removeEventListener("storage", callback);
  };
}
