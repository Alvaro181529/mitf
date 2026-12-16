import type { Metadata } from "next";
import { Geist, Geist_Mono } from "next/font/google";
import "./globals.css";
import { AppProvider } from "@/context/AppContext";
import { AuthProvider } from "@/context/AuthContext";
import { DashboardShell } from "@/components/DashboardShell";

const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

export const metadata: Metadata = {
  title: "MITFV2 - GE CT99 Telemetry & ATREC",
  description: "Monitoreo Biomédico GE CT99 y Bitácora de Mantenimiento ATREC",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html
      lang="es"
      suppressHydrationWarning
      className={`${geistSans.variable} ${geistMono.variable} h-full antialiased`}
    >
      <body className="min-h-full flex flex-col bg-[#090d16]" suppressHydrationWarning>
        <AuthProvider>
          <AppProvider>
            <DashboardShell>{children}</DashboardShell>
          </AppProvider>
        </AuthProvider>
      </body>
    </html>
  );
}
