import Link from "next/link";
import { Bot, CalendarDays, LayoutDashboard, Scissors, Settings, Users, UserRound } from "lucide-react";

const links = [
  { href: "/dashboard", label: "Resumo", icon: LayoutDashboard },
  { href: "/dashboard/agenda", label: "Agenda", icon: CalendarDays },
  { href: "/dashboard/profissionais", label: "Profissionais", icon: UserRound },
  { href: "/dashboard/servicos", label: "Servicos", icon: Scissors },
  { href: "/dashboard/clientes", label: "Clientes", icon: Users },
  { href: "/dashboard/bot", label: "Bot", icon: Bot },
  { href: "/dashboard/configuracoes", label: "Configuracoes", icon: Settings }
];

export function Sidebar() {
  return (
    <aside className="hidden w-64 border-r border-border bg-white md:block">
      <div className="border-b border-border px-5 py-4">
        <div className="text-base font-bold">Barber SaaS</div>
        <div className="text-xs text-slate-500">Barbearia Demo</div>
      </div>
      <nav className="flex flex-col gap-1 p-3">
        {links.map((link) => {
          const Icon = link.icon;
          return (
            <Link key={link.href} href={link.href} className="flex h-10 items-center gap-3 rounded-md px-3 text-sm text-slate-700 hover:bg-muted">
              <Icon size={18} />
              {link.label}
            </Link>
          );
        })}
      </nav>
    </aside>
  );
}

