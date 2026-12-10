import type { Metadata } from "next";
import { AuthedShell } from "@/components/Shell";
import { Providers } from "@/components/Providers";
import { AuthProvider } from "@/lib/auth";
import "./globals.css";

export const metadata: Metadata = {
  title: "PhD Masters Registry",
  description: "Faculty, scholar, and research-centre registry",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>
        <Providers>
          <AuthProvider>
            <AuthedShell>{children}</AuthedShell>
          </AuthProvider>
        </Providers>
      </body>
    </html>
  );
}
