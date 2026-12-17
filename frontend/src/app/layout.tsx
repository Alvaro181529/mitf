import type { Metadata, Viewport } from "next";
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
  title: "MITFV2 - Telemetría Biomédica & Field Service SIGNA",
  description: "PWA de Gestión de Campo, Órdenes de Trabajo, Evidencias y Telemetría CT/MRI SIGNA",
  manifest: "/manifest.json",
  icons: {
    icon: "/icon-mitf.svg",
    apple: "/icon-mitf.svg",
  },
  appleWebApp: {
    capable: true,
    statusBarStyle: "black-translucent",
    title: "MITF Campo",
  },
};

export const viewport: Viewport = {
  themeColor: "#0891b2",
  width: "device-width",
  initialScale: 1,
  viewportFit: "cover",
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
