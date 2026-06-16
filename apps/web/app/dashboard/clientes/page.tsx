import { Card } from "@/components/ui/card";

export default function CustomersPage() {
  return (
    <Card>
      <h2 className="mb-3 text-base font-semibold">Clientes</h2>
      <div className="space-y-2 text-sm">
        <div className="rounded-md bg-muted p-3">Joao Cliente - 5511999999999</div>
        <div className="rounded-md bg-muted p-3">Marcos Silva - 5511888888888</div>
      </div>
    </Card>
  );
}

