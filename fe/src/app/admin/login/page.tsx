import type { Metadata } from "next";
import { LoginForm } from "@/components/admin/login-form";
import { Card } from "@/components/ui/card";

export const metadata: Metadata = { title: "Organizer sign in" };

export default function LoginPage() {
  return (
    <div className="mx-auto flex w-full max-w-sm flex-col gap-6">
      <h1 className="text-title">Organizer sign in</h1>
      <Card>
        <LoginForm />
      </Card>
    </div>
  );
}
