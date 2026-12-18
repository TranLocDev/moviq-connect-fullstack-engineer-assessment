export function Stat({ label, value }: { label: string; value: string | number }) {
  return (
    <div className="rounded-2xl bg-surface p-4 shadow-card">
      <dt className="text-caption text-secondary">{label}</dt>
      <dd className="mt-1 text-title">{value}</dd>
    </div>
  );
}
