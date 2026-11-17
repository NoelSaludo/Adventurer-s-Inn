import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Adventurer's Inn",
  description: "Find your little corner of the Philippines.",
};

export default function RootLayout({ children }: LayoutProps<"/">) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  );
}
