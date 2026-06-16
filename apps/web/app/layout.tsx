import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Barber SaaS",
  description: "Agenda automatizada por IA para negocios de servicos"
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="pt-BR">
      <body>{children}</body>
    </html>
  );
}

