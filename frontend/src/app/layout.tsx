import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "AI Camera Assistant",
  description: "Get optimal camera settings for any scene",
  icons: {
    icon: "/logo.png",
  },
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en">
      <body className="bg-gray-950 text-gray-100 min-h-screen antialiased">
        {children}
      </body>
    </html>
  );
}
