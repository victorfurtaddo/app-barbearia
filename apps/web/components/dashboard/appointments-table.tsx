import { Card } from "@/components/ui/card";

const appointments = [
  { time: "09:00", customer: "Joao Cliente", service: "Corte", professional: "Pedro", status: "Confirmado" },
  { time: "10:30", customer: "Marcos Silva", service: "Corte + Barba", professional: "Pedro", status: "Pendente" },
  { time: "14:00", customer: "Rafael Lima", service: "Barba", professional: "Ana", status: "Confirmado" }
];

export function AppointmentsTable() {
  return (
    <Card className="overflow-hidden p-0">
      <div className="border-b border-border px-4 py-3 font-semibold">Proximos agendamentos</div>
      <div className="overflow-x-auto">
        <table className="w-full min-w-[680px] text-left text-sm">
          <thead className="bg-muted text-slate-600">
            <tr>
              <th className="px-4 py-3">Horario</th>
              <th className="px-4 py-3">Cliente</th>
              <th className="px-4 py-3">Servico</th>
              <th className="px-4 py-3">Profissional</th>
              <th className="px-4 py-3">Status</th>
            </tr>
          </thead>
          <tbody>
            {appointments.map((item) => (
              <tr key={`${item.time}-${item.customer}`} className="border-t border-border">
                <td className="px-4 py-3 font-medium">{item.time}</td>
                <td className="px-4 py-3">{item.customer}</td>
                <td className="px-4 py-3">{item.service}</td>
                <td className="px-4 py-3">{item.professional}</td>
                <td className="px-4 py-3">{item.status}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </Card>
  );
}

