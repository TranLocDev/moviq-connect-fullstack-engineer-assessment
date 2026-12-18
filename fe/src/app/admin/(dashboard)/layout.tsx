import { AdminGuard } from "@/components/admin/admin-guard";
import { LogoutButton } from "@/components/admin/logout-button";

export default function AdminLayout({ children }: LayoutProps<"/admin">) {
  return (
    <AdminGuard>
      <div className="flex flex-col gap-8">
        <nav className="flex items-center justify-between">
          <span className="text-caption font-semibold uppercase text-tertiary">Organizer</span>
          <LogoutButton />
        </nav>
        {children}
      </div>
    </AdminGuard>
  );
}
