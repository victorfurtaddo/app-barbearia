import { ProfessionalForm } from "@/components/dashboard/forms";
import { Card } from "@/components/ui/card";

export default function ProfessionalsPage() {
  return (
    <div className="space-y-4">
      <ProfessionalForm />
      <Card>
        <h2 className="mb-3 text-base font-semibold">Profissionais</h2>
        <div className="space-y-2 text-sm">
          <div className="flex justify-between rounded-md bg-muted p-3"><span>Pedro</span><span>Ativo</span></div>
          <div className="flex justify-between rounded-md bg-muted p-3"><span>Ana</span><span>Ativo</span></div>
        </div>
      </Card>
    </div>
  );
}

