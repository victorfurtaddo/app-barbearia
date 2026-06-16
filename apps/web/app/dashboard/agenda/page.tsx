import { DayAgenda } from "@/components/dashboard/day-agenda";
import { AppointmentsTable } from "@/components/dashboard/appointments-table";

export default function AgendaPage() {
  return (
    <div className="space-y-4">
      <DayAgenda />
      <AppointmentsTable />
    </div>
  );
}

