"use client"
import { Geist, Geist_Mono } from "next/font/google";
import "./globals.css";
import { AuthProvider } from "@/lib/context/authContext";
import { ProjectsProvider } from "@/lib/context/projectContext";
import { SimpleSidebar } from "@/components/app-sidebar"
import { Toaster } from "@/components/ui/sonner"
import { usePathname } from "next/navigation";
import { EnvironmentsProvider } from "@/lib/context/environmentContext";

const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

const sidebarNotAvailableRoutes = ["/login", "/signup", "/onboarding"]

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  const pathName = usePathname()
  const showSidebar = !sidebarNotAvailableRoutes.includes(pathName)

  return (
    <html lang="en">
      <head>
        <link href="https://fonts.googleapis.com/css2?family=JetBrains+Mono:ital,wght@0,100..800;1,100..800&display=swap" rel="stylesheet" />
      </head>
      <body
        className={`${geistSans.variable} ${geistMono.variable} antialiased dark`}
      >
        <AuthProvider>
          <ProjectsProvider>
            <EnvironmentsProvider>
              <div className="flex h-screen w-full max-h-screen overflow-hidden">
                {showSidebar && <SimpleSidebar />}
                <main className="flex-1 h-screen overflow-auto bg-background">
                  {children}
                </main>
              </div>
              <Toaster />
            </EnvironmentsProvider>
          </ProjectsProvider>
        </AuthProvider>
      </body>
    </html>
  );
}
