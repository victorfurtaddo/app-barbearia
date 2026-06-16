import { MessageCircle, PlugZap } from "lucide-react";
import { Card } from "@/components/ui/card";
import { Button } from "@/components/ui/button";

export default function BotPage() {
  return (
    <div className="grid gap-4 lg:grid-cols-2">
      <Card>
        <div className="mb-3 flex items-center gap-2">
          <MessageCircle size={18} className="text-primary" />
          <h2 className="text-base font-semibold">Atendimento IA</h2>
        </div>
        <textarea className="min-h-40 w-full rounded-md border border-border p-3 text-sm" defaultValue="Oi! Sou o assistente da Barbearia Demo. Posso te ajudar a agendar, cancelar ou remarcar um horario." />
        <Button className="mt-3">Salvar texto inicial</Button>
      </Card>
      <Card>
        <div className="mb-3 flex items-center gap-2">
          <PlugZap size={18} className="text-primary" />
          <h2 className="text-base font-semibold">WhatsApp</h2>
        </div>
        <div className="rounded-md bg-muted p-3 text-sm">WAHA mockado conectado na instancia barbearia-demo</div>
        <Button className="mt-3">Revalidar conexao</Button>
      </Card>
    </div>
  );
}

