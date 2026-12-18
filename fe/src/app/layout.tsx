import type { Metadata, Viewport } from "next";
import Link from "next/link";
import "./globals.css";

export const metadata: Metadata = {
  title: { default: "Seats", template: "%s · Seats" },
  description: "Event signup with waitlist",
};

export const viewport: Viewport = {
  themeColor: [
    { media: "(prefers-color-scheme: light)", color: "#f5f5f7" },
    { media: "(prefers-color-scheme: dark)", color: "#000000" },
  ],
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="en" className="h-full">
      <body className="flex min-h-full flex-col">
        <header className="sticky top-0 z-10 border-b border-separator bg-material backdrop-blur-xl">
          <nav className="mx-auto flex h-14 w-full max-w-2xl items-center justify-between px-6">
            <Link href="/" className="text-headline">
              Seats
            </Link>
            <Link href="/admin" className="text-footnote text-secondary hover:text-label">
              Organizer
            </Link>
          </nav>
        </header>
        <main className="mx-auto w-full max-w-2xl flex-1 px-6 py-10">{children}</main>
      </body>
    </html>
  );
}
