import type { Metadata } from "next";
import type { ReactNode } from "react";
import "./globals.css";
import "./login-responsive.css";
import "./manager-navigation.css";
import "./properties/property-create.css";

export const metadata: Metadata = {
  title: "Manager Portal · Adventurer's Inn",
  description: "Secure manager access for Adventurer's Inn.",
};

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en">
      <body suppressHydrationWarning>{children}</body>
    </html>
  );
}
