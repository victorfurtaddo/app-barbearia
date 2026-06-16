import { CalendarCheck, MessageCircle, Scissors, TrendingUp } from "lucide-react";
import { Card, CardTitle } from "@/components/ui/card";

const data = [
  { label: "Agendamentos hoje", value: "18", icon: CalendarCheck },
  { label: "Conversas IA", value: "42", icon: MessageCircle },
  { label: "Servicos ativos", value: "7", icon: Scissors },
  { label: "Ocupacao", value: "76%", icon: TrendingUp }
];

export function SummaryCards() {
  return (
    <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
      {data.map((item) => {
        const Icon = item.icon;
        return (
          <Card key={item.label}>
            <div className="flex items-center justify-between">
              <CardTitle>{item.label}</CardTitle>
              <Icon size={18} className="text-primary" />
            </div>
            <div className="mt-3 text-2xl font-bold">{item.value}</div>
          </Card>
        );
      })}
    </div>
  );
}

