import { Suspense } from "react";
import { EventAdmin } from "@/components/admin/event-admin";
import { Loading } from "@/components/ui/loading";

export default function AdminEventPage({ params }: PageProps<"/admin/events/[id]">) {
  return (
    <Suspense fallback={<Loading />}>
      <AdminEvent params={params} />
    </Suspense>
  );
}

async function AdminEvent({ params }: Pick<PageProps<"/admin/events/[id]">, "params">) {
  const { id } = await params;
  return <EventAdmin id={id} />;
}
