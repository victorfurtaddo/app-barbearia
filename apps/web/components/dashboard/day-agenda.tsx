import { Card } from "@/components/ui/card";

const slots = ["09:00", "09:30", "10:00", "10:30", "11:00", "14:00", "14:30", "15:00", "15:30", "16:00"];

export function DayAgenda() {
  return (
    <Card>
      <h2 className="mb-4 text-base font-semibold">Agenda diaria</h2>
      <div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-5">
        {slots.map((slot, index) => (
          <div key={slot} className="rounded-md border border-border bg-white p-3">
            <div className="text-sm font-semibold">{slot}</div>
            <div className="text-xs text-slate-500">{index % 3 === 0 ? "Ocupado" : "Livre"}</div>
          </div>
        ))}
      </div>
    </Card>
  );
}

