import { Suspense } from "react";
import { Loading } from "@/components/ui/loading";
import { VerifyEmail } from "@/components/verify-email";

export default function VerifyPage({ params }: PageProps<"/verify/[token]">) {
  return (
    <Suspense fallback={<Loading label="Confirming your email…" />}>
      <Verify params={params} />
    </Suspense>
  );
}

async function Verify({ params }: Pick<PageProps<"/verify/[token]">, "params">) {
  const { token } = await params;
  return <VerifyEmail token={token} />;
}
