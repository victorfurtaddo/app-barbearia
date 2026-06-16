import { AppointmentsTable } from "@/components/dashboard/appointments-table";
import { SummaryCards } from "@/components/dashboard/summary-cards";

export default function DashboardPage() {
  return (
    <div className="space-y-4">
      <SummaryCards />
      <AppointmentsTable />
    </div>
  );
}

