import { ServiceForm } from "@/components/dashboard/forms";
import { Card } from "@/components/ui/card";

export default function ServicesPage() {
  return (
    <div className="space-y-4">
      <ServiceForm />
      <Card>
        <h2 className="mb-3 text-base font-semibold">Servicos</h2>
        <div className="grid gap-2 md:grid-cols-3">
          {["Corte de cabelo", "Barba", "Corte + Barba"].map((service) => (
            <div key={service} className="rounded-md border border-border p-3 text-sm">{service}</div>
          ))}
        </div>
      </Card>
    </div>
  );
}

