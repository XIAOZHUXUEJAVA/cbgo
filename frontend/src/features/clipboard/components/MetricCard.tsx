import type { LucideIcon } from "lucide-react";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";

type MetricCardProps = {
  title: string;
  value: string;
  description: string;
  icon: LucideIcon;
  trend: string;
};

export function MetricCard({ title, value, description, icon: Icon, trend }: MetricCardProps) {
  return (
    <Card className="gap-3 py-4 shadow-none">
      <CardHeader className="flex-row items-center justify-between gap-2 px-4 pb-0">
        <CardTitle className="text-sm font-medium text-muted-foreground">{title}</CardTitle>
        <Icon className="size-4 text-muted-foreground" />
      </CardHeader>
      <CardContent className="px-4">
        <div className="text-2xl font-bold tracking-tight">{value}</div>
        <div className="mt-1 flex items-center gap-1.5 text-xs text-muted-foreground">
          {trend && <span className="font-medium text-foreground">{trend}</span>}
          <span>{description}</span>
        </div>
      </CardContent>
    </Card>
  );
}
