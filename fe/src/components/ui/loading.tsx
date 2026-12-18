export function Loading({ label = "Loading…" }: { label?: string }) {
  return <p className="text-footnote text-secondary">{label}</p>;
}
