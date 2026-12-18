import { notFound } from "next/navigation";
import { clearSession, getToken } from "@/lib/session";
import type {
  AdminEvent,
  CreateEventInput,
  EventItem,
  EventSummary,
  LoginResult,
  RegisterInput,
  Registration,
  VerifyResult,
} from "@/types/api";

// Server components call the API from inside the network (e.g. http://api:8080 in Docker);
// the browser uses the public URL.
const API_URL =
  typeof window === "undefined"
    ? (process.env.API_URL ?? process.env.NEXT_PUBLIC_API_URL)
    : process.env.NEXT_PUBLIC_API_URL;

export class ApiError extends Error {
  status: number;
  code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

type Options = {
  method?: "GET" | "POST" | "DELETE";
  body?: unknown;
  token?: string | null;
};

async function request<T>(path: string, { method = "GET", body, token }: Options = {}): Promise<T> {
  const headers: Record<string, string> = {};
  if (body !== undefined) {
    headers["Content-Type"] = "application/json";
  }
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }
  const res = await fetch(`${API_URL}${path}`, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!res.ok) {
    const data = await res.json().catch(() => null);
    throw new ApiError(
      res.status,
      data?.error?.code ?? "unknown",
      data?.error?.message ?? "Something went wrong.",
    );
  }
  if (res.status === 204) {
    return undefined as T;
  }
  return res.json();
}

async function adminRequest<T>(path: string, options: Options = {}): Promise<T> {
  try {
    return await request<T>(path, { ...options, token: getToken() });
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      clearSession();
    }
    throw error;
  }
}

const segment = encodeURIComponent;

export function getEvents() {
  return request<EventItem[]>("/events");
}

export function getEvent(id: string) {
  return request<EventItem>(`/events/${segment(id)}`);
}

export function register(eventId: string, input: RegisterInput) {
  return request<{ message: string }>(`/events/${segment(eventId)}/registrations`, {
    method: "POST",
    body: input,
  });
}

export function verifyEmail(token: string) {
  return request<VerifyResult>(`/verify/${segment(token)}`, { method: "POST" });
}

export function getRegistration(token: string) {
  return request<Registration>(`/registrations/${segment(token)}`);
}

export function cancelRegistration(token: string, email: string) {
  return request<void>(`/registrations/${segment(token)}/cancel`, { method: "POST", body: { email } });
}

export function login(password: string) {
  return request<LoginResult>("/admin/login", { method: "POST", body: { password } });
}

export function createEvent(input: CreateEventInput) {
  return adminRequest<EventSummary>("/admin/events", { method: "POST", body: input });
}

export function getAdminEvent(id: string) {
  return adminRequest<AdminEvent>(`/admin/events/${segment(id)}`);
}

export function cancelAttendee(registrationId: string) {
  return adminRequest<void>(`/admin/registrations/${segment(registrationId)}/cancel`, { method: "POST" });
}

export function deleteEvent(id: string) {
  return adminRequest<void>(`/admin/events/${segment(id)}`, { method: "DELETE" });
}

export async function orNotFound<T>(promise: Promise<T>): Promise<T> {
  try {
    return await promise;
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) {
      notFound();
    }
    throw error;
  }
}

export function errorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    return error.message;
  }
  return "Cannot reach the server. Please try again.";
}
