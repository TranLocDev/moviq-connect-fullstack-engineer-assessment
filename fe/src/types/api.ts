export type Status = "pending" | "confirmed" | "waitlisted" | "cancelled";

export interface EventSummary {
  id: string;
  title: string;
  starts_at: string;
}

export interface EventItem extends EventSummary {
  capacity: number;
  confirmed: number;
  waitlisted: number;
  seats_left: number;
}

export interface Registration {
  name: string;
  status: Status;
  position?: number;
  event: EventSummary;
}

export interface VerifyResult {
  status: Status;
  position?: number;
  track_token: string;
  event: EventSummary;
}

export interface Attendee {
  id: string;
  name: string;
  email: string;
  status: Status;
  position?: number;
  queued_at: string | null;
  promoted_at?: string;
}

export interface AdminEvent extends EventItem {
  pending: number;
  attendees: Attendee[];
}

export interface LoginResult {
  token: string;
  expires_at: string;
}

export interface RegisterInput {
  name: string;
  email: string;
}

export interface CreateEventInput {
  title: string;
  starts_at: string;
  capacity: number;
}
