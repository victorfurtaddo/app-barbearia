import { Card } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";

export default function SettingsPage() {
  return (
    <Card>
      <h2 className="mb-4 text-base font-semibold">Configuracoes da empresa</h2>
      <div className="grid gap-3 md:grid-cols-2">
        <Input defaultValue="Barbearia Demo" />
        <Input defaultValue="America/Sao_Paulo" />
        <Input defaultValue="5511999990000" />
        <Button>Salvar configuracoes</Button>
      </div>
    </Card>
  );
}

