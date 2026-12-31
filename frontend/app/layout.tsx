import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Task Management App",
  description: "Aplikasi manajemen task sederhana",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="id" className="h-full">
      <body className="min-h-full bg-slate-50 text-slate-900 antialiased">
        {children}
      </body>
    </html>
  );
}
