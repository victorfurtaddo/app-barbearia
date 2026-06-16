import { Bell, Search } from "lucide-react";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";

export function Header({ title }: { title: string }) {
  return (
    <header className="flex min-h-16 flex-col gap-3 border-b border-border bg-white px-4 py-3 md:flex-row md:items-center md:justify-between">
      <div>
        <h1 className="text-xl font-semibold">{title}</h1>
        <p className="text-sm text-slate-500">Agenda, atendimento e operacao em um so painel.</p>
      </div>
      <div className="flex items-center gap-2">
        <div className="relative w-full md:w-72">
          <Search className="pointer-events-none absolute left-3 top-2.5 text-slate-400" size={16} />
          <Input className="pl-9" placeholder="Buscar cliente ou horario" />
        </div>
        <Button className="h-10 w-10 px-0" title="Notificacoes">
          <Bell size={18} />
        </Button>
      </div>
    </header>
  );
}

