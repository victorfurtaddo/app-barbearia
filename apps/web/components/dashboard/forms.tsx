import { Button } from "@/components/ui/button";
import { Card } from "@/components/ui/card";
import { Input } from "@/components/ui/input";

export function ProfessionalForm() {
  return (
    <Card>
      <h2 className="mb-4 text-base font-semibold">Novo profissional</h2>
      <div className="grid gap-3 md:grid-cols-2">
        <Input placeholder="Nome" />
        <Input placeholder="Telefone" />
        <Input placeholder="E-mail" />
        <Button>Salvar profissional</Button>
      </div>
    </Card>
  );
}

export function ServiceForm() {
  return (
    <Card>
      <h2 className="mb-4 text-base font-semibold">Novo servico</h2>
      <div className="grid gap-3 md:grid-cols-2">
        <Input placeholder="Nome" />
        <Input placeholder="Duracao em minutos" type="number" />
        <Input placeholder="Preco em centavos" type="number" />
        <Button>Salvar servico</Button>
      </div>
    </Card>
  );
}

