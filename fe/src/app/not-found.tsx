import Link from "next/link";

export default function NotFound() {
  return (
    <div className="flex flex-col gap-3">
      <h1 className="text-title">Not found</h1>
      <p className="text-body text-secondary">This page does not exist or the link is no longer valid.</p>
      <Link href="/" className="text-body font-medium text-accent">
        Back to events
      </Link>
    </div>
  );
}
